package content

import (
	"io"
	"fmt"
	"math"
	"crypto/sha256"
	"net/http"
	"net"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/h2non/bimg"
	"github.com/mgl-pub/relay-engine/internal/cache"
	"github.com/mgl-pub/relay-engine/internal/config"
	"github.com/mgl-pub/relay-engine/internal/filemap"
)

type Handler struct {
	snapshot *config.Snapshot
	client   *http.Client
	cache    *cache.Disk
	imageSlots chan struct{}
}

func NewHandler(s *config.Snapshot) *Handler {
	cacheDir := os.Getenv("RELAY_CACHE_DIR")
	if cacheDir == "" {
		cacheDir = "./data/cache"
	}
	diskCache, _ := cache.NewDisk(cacheDir, time.Hour)
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2: true,
		MaxIdleConns: 100,
		IdleConnTimeout: 90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: time.Second,
		DisableCompression: true,
	}
	client := &http.Client{
		Transport: transport,
		Timeout: 60 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return &Handler{snapshot: s, client: client, cache: diskCache, imageSlots: make(chan struct{}, 2)}
}

// ConfigureCache applies the service-wide cache policy without restarting handlers.
func (h *Handler) ConfigureCache(ttl time.Duration, maxBytes int64) error {
	if h.cache == nil {
		return fmt.Errorf("image cache is not initialized")
	}
	return h.cache.Configure(ttl, maxBytes)
}

func (h *Handler) cacheKey(m filemap.Model, r *http.Request, options imageParams) string {
	authHash := sha256.Sum256([]byte(cacheCredential(m, r)))
	return fmt.Sprintf("%d|%s|%s|%s|%s|%d|%d|%d|%s|%s|%d|%t|%t|%d|%d|%d|%d|%t|%t|%s|%x", m.ID, m.BackendURL, m.LocalRoot, r.URL.Path+"|"+r.Header.Get("Accept"), options.Format, options.Width, options.Height, options.Quality, options.Fit, options.Position, options.Rotate, options.Flip, options.Flop, options.CropX, options.CropY, options.CropW, options.CropH, options.Trim, m.ImageStripMetadata, strings.Join(m.ImageAllowedFormats, ","), authHash)
}

func cacheCredential(m filemap.Model, r *http.Request) string {
	switch m.TokenSource {
	case "header":
		return r.Header.Get(m.TokenHeader)
	case "cookie":
		c, err := r.Cookie(m.TokenCookie)
		if err == nil { return c.Value }
		return ""
	default:
		return r.Header.Get("Authorization")
	}
}

func authVary(m filemap.Model) string {
	switch m.TokenSource {
	case "header":
		if m.TokenHeader != "" { return m.TokenHeader }
	case "cookie":
		return "Cookie"
	}
	return "Authorization"
}

func (h *Handler) acquireImageSlot(r *http.Request) bool {
	if h.imageSlots == nil { return true }
	select { case h.imageSlots <- struct{}{}: return true; case <-r.Context().Done(): return false }
}

func (h *Handler) releaseImageSlot() {
	if h.imageSlots != nil { <-h.imageSlots }
}

func (h *Handler) writeCachedImage(w http.ResponseWriter, data []byte, m filemap.Model, options imageParams) {
	h.writeImage(w, data, "HIT", m.AuthMode != "" && m.AuthMode != "none", authVary(m), options)
}

func (h *Handler) writeImage(w http.ResponseWriter, data []byte, cacheStatus string, private bool, vary string, options imageParams) {
	mime := "application/octet-stream"
	switch bimg.ImageTypeName(bimg.DetermineImageType(data)) {
	case "jpeg": mime = "image/jpeg"
	case "png": mime = "image/png"
	case "webp": mime = "image/webp"
	case "avif": mime = "image/avif"
	}
	w.Header().Set("Content-Type", mime)
	maxAge := imageMaxAge(options, time.Now())
	if private { w.Header().Set("Cache-Control", fmt.Sprintf("private, max-age=%d", maxAge)); w.Header().Set("Vary", "Accept, "+vary) } else { w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", maxAge)); w.Header().Set("Vary", "Accept") }
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	if cacheStatus != "" { w.Header().Set("X-Relay-Cache", cacheStatus) }
	_, _ = w.Write(data)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	m, ok := h.snapshot.Match(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := authorize(m, r, r.URL.Path); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var imageOptions imageParams
	if m.ImageEnabled {
		var err error
		imageOptions, err = parseImageParams(m, r)
		if err != nil { http.NotFound(w, r); return }
	}
	rel := ""
	if r.URL.Path != strings.TrimSuffix(m.PathPrefix, "/") {
		rel = strings.TrimPrefix(r.URL.Path, m.PathPrefix)
		rel = strings.TrimPrefix(rel, "/")
	}
	if err := validateResourcePath(rel); err != nil {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	clean := path.Clean("/" + rel)
	switch m.SourceType {
	case "local":
		h.serveLocal(w, r, m, clean, imageOptions)
	case "http":
		h.serveHTTP(w, r, m, clean, imageOptions)
	default:
		http.Error(w, "invalid mapping", http.StatusInternalServerError)
	}
}

func (h *Handler) serveLocal(w http.ResponseWriter, r *http.Request, m filemap.Model, rel string, imageOptions imageParams) {
	root, err := os.OpenRoot(m.LocalRoot)
	if err != nil {
		http.Error(w, "content root unavailable", http.StatusInternalServerError)
		return
	}
	defer root.Close()

	relative := strings.TrimPrefix(rel, "/")
	if relative == "" {
		relative = "."
	}
	file, err := root.Open(filepath.FromSlash(relative))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	if m.ImageEnabled && r.Method == http.MethodGet && shouldTransform(m, imageOptions) {
		key := h.cacheKey(m, r, imageOptions)
		if h.cache != nil {
			if cached, ok := h.cache.Get(key); ok {
				h.writeCachedImage(w, cached, m, imageOptions)
				return
			}
		}
		if !h.acquireImageSlot(r) { return }
		defer h.releaseImageSlot()
		if info.Size() > 32<<20 {
			http.Error(w, "image size limit exceeded", http.StatusRequestEntityTooLarge)
			return
		}
		data, err := io.ReadAll(io.LimitReader(file, (32<<20)+1))
		if err != nil || len(data) > 32<<20 {
			http.Error(w, "image size limit exceeded", http.StatusRequestEntityTooLarge)
			return
		}
		h.transform(w, r, data, key, m, imageOptions)
		return
	}
	http.ServeContent(w, r, filepath.Base(relative), info.ModTime(), file)
}

func (h *Handler) serveHTTP(w http.ResponseWriter, r *http.Request, m filemap.Model, rel string, imageOptions imageParams) {
	cacheKey := ""
	if m.ImageEnabled && r.Method == http.MethodGet && shouldTransform(m, imageOptions) {
		cacheKey = h.cacheKey(m, r, imageOptions)
		if h.cache != nil { if cached, ok := h.cache.Get(cacheKey); ok { h.writeCachedImage(w, cached, m, imageOptions); return } }
	}
	if cacheKey != "" {
		if !h.acquireImageSlot(r) { return }
		defer h.releaseImageSlot()
	}
	base, err := url.Parse(m.BackendURL)
	if err != nil {
		http.Error(w, "invalid backend", http.StatusInternalServerError)
		return
	}
	base.Path = strings.TrimRight(base.Path, "/") + "/" + strings.TrimLeft(rel, "/")
	q := base.Query()
	for k, vs := range r.URL.Query() {
		if !m.ImageEnabled {
			for _, v := range vs {
				q.Add(k, v)
			}
		}
	}
	base.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(r.Context(), r.Method, base.String(), nil)
	if err != nil {
		http.Error(w, "invalid backend request", http.StatusInternalServerError)
		return
	}
	for _, key := range []string{"Accept", "Accept-Encoding", "Range", "If-None-Match", "If-Modified-Since", "If-Range", "If-Match", "If-Unmodified-Since"} {
		if m.ImageEnabled && key == "Accept-Encoding" { continue }
		if v := r.Header.Get(key); v != "" {
			req.Header.Set(key, v)
		}
	}
	resp, err := h.client.Do(req)
	if err != nil {
		http.Error(w, "backend unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if m.ImageEnabled && resp.StatusCode == http.StatusOK && r.Method == http.MethodGet && shouldTransform(m, imageOptions) {
		data, err := io.ReadAll(io.LimitReader(resp.Body, (32<<20)+1))
		if err != nil || len(data) > 32<<20 {
			http.Error(w, "image size limit exceeded", http.StatusRequestEntityTooLarge)
			return
		}
		h.transform(w, r, data, cacheKey, m, imageOptions)
		return
	}
	for _, key := range []string{"Content-Type", "Content-Length", "Content-Encoding", "Content-Disposition", "Cache-Control", "ETag", "Last-Modified", "Accept-Ranges", "Content-Range"} {
		if v := resp.Header.Get(key); v != "" {
			w.Header().Set(key, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	if r.Method != http.MethodHead {
		_, _ = io.Copy(w, resp.Body)
	}
}

func queryInt(q url.Values, key string) (int, error) {
	values, exists := q[key]
	if !exists { return 0, nil }
	if len(values) != 1 || values[0] == "" { return 0, fmt.Errorf("%s must have exactly one integer value", key) }
	value, err := strconv.Atoi(values[0])
	if err != nil { return 0, fmt.Errorf("%s must be an integer", key) }
	return value, nil
}

func hasTransform(u *url.URL) bool {
	return u.Query().Has("w") || u.Query().Has("h") || u.Query().Has("format") || u.Query().Has("q") || u.Query().Has("fit") || u.Query().Has("position")
}

func shouldTransform(m filemap.Model, options imageParams) bool {
	return options.Requested || (m.ImageFormat != "" && m.ImageFormat != "original")
}

func estimateOutputSize(srcWidth, srcHeight, width, height int, fit string) (int, int) {
	if width == 0 && height == 0 { return srcWidth, srcHeight }
	if width == 0 {
		scale := float64(height) / float64(srcHeight)
		if fit == "inside" && scale > 1 { scale = 1 }
		return int(math.Ceil(float64(srcWidth)*scale)), int(math.Ceil(float64(srcHeight)*scale))
	}
	if height == 0 {
		scale := float64(width) / float64(srcWidth)
		if fit == "inside" && scale > 1 { scale = 1 }
		return int(math.Ceil(float64(srcWidth)*scale)), int(math.Ceil(float64(srcHeight)*scale))
	}
	if fit == "cover" || fit == "fill" || fit == "contain" { return width, height }
	scaleW, scaleH := float64(width)/float64(srcWidth), float64(height)/float64(srcHeight)
	scale := math.Min(scaleW, scaleH)
	if fit == "outside" { scale = math.Max(scaleW, scaleH) }
	if fit == "inside" && scale > 1 { scale = 1 }
	return int(math.Ceil(float64(srcWidth)*scale)), int(math.Ceil(float64(srcHeight)*scale))
}

func imageGravity(position string) (bimg.Gravity, error) {
	switch position {
	case "", "center":
		return bimg.GravityCentre, nil
	case "top":
		return bimg.GravityNorth, nil
	case "right":
		return bimg.GravityEast, nil
	case "bottom":
		return bimg.GravitySouth, nil
	case "left":
		return bimg.GravityWest, nil
	case "smart":
		return bimg.GravitySmart, nil
	default:
		return bimg.GravityCentre, fmt.Errorf("unsupported position")
	}
}

func (h *Handler) transform(w http.ResponseWriter, r *http.Request, data []byte, cacheKey string, m filemap.Model, imageOptions imageParams) {
	if len(data) == 0 || len(data) > 32<<20 {
		http.Error(w, "image size limit exceeded", http.StatusRequestEntityTooLarge)
		return
	}
	width, height, quality := imageOptions.Width, imageOptions.Height, imageOptions.Quality
	fit, position := imageOptions.Fit, imageOptions.Position
	if quality == 0 { quality = m.ImageQuality; if quality == 0 { quality = 82 } }
	gravity, err := imageGravity(position)
	if err != nil {
		http.Error(w, "invalid image position", http.StatusBadRequest)
		return
	}
	sourceType := bimg.DetermineImageType(data)
	sourceFormat := bimg.ImageTypeName(sourceType)
	if !isAllowedSourceFormat(sourceFormat, m.ImageAllowedFormats) {
		http.Error(w, "unsupported source image format", http.StatusUnsupportedMediaType)
		return
	}
	// Normalize EXIF orientation and explicit orientation transforms before
	// validating or applying source-coordinate crop rectangles.
	if imageOptions.Rotate != 0 || imageOptions.Flip || imageOptions.Flop {
		oriented, processErr := bimg.NewImage(data).Process(bimg.Options{
			Rotate: bimg.Angle(imageOptions.Rotate),
			Flip: imageOptions.Flip,
			Flop: imageOptions.Flop,
			StripMetadata: m.ImageStripMetadata,
		})
		if processErr != nil {
			http.Error(w, "image orientation failed", http.StatusUnprocessableEntity)
			return
		}
		data = oriented
	}
	meta, metaErr := bimg.Metadata(data)
	if metaErr != nil || meta.Size.Width <= 0 || meta.Size.Height <= 0 ||
		meta.Size.Width > 8192 || meta.Size.Height > 8192 ||
		int64(meta.Size.Width)*int64(meta.Size.Height) > 40_000_000 {
		http.Error(w, "unsupported or oversized image", http.StatusUnprocessableEntity)
		return
	}
	sourceWidth, sourceHeight := meta.Size.Width, meta.Size.Height
	if imageOptions.CropW > 0 {
		if imageOptions.CropX+imageOptions.CropW > sourceWidth || imageOptions.CropY+imageOptions.CropH > sourceHeight {
			http.Error(w, "crop rectangle exceeds source image bounds", http.StatusBadRequest)
			return
		}
		cropped, cropErr := bimg.NewImage(data).Process(bimg.Options{
			Left: imageOptions.CropX, Top: imageOptions.CropY,
			AreaWidth: imageOptions.CropW, AreaHeight: imageOptions.CropH,
			StripMetadata: m.ImageStripMetadata,
		})
		if cropErr != nil {
			http.Error(w, "image crop failed", http.StatusUnprocessableEntity)
			return
		}
		data = cropped
		sourceWidth, sourceHeight = imageOptions.CropW, imageOptions.CropH
	}
	outWidth, outHeight := estimateOutputSize(sourceWidth, sourceHeight, width, height, fit)
	if outWidth <= 0 || outHeight <= 0 || outWidth > 8192 || outHeight > 8192 ||
		int64(outWidth)*int64(outHeight) > 40_000_000 {
		http.NotFound(w, r)
		return
	}
	opts := bimg.Options{Width: width, Height: height, Quality: quality, Gravity: gravity, StripMetadata: m.ImageStripMetadata, Trim: imageOptions.Trim}
	switch fit {
	case "inside":
		// Preserve aspect ratio and never enlarge beyond the source dimensions.
	case "contain":
		opts.Embed = true
		opts.Background = bimg.Color{R: 255, G: 255, B: 255}
	case "cover":
		if width == 0 || height == 0 {
			http.Error(w, "fit=cover requires both w and h", http.StatusBadRequest)
			return
		}
		opts.Crop = true
	case "fill":
		if width == 0 || height == 0 {
			http.Error(w, "fit=fill requires both w and h", http.StatusBadRequest)
			return
		}
		opts.Force = true
	case "outside":
		opts.Enlarge = true
	default:
		http.Error(w, "unsupported image fit", http.StatusBadRequest)
		return
	}
	if position != "" && fit != "cover" {
		http.Error(w, "position is only supported with fit=cover", http.StatusBadRequest)
		return
	}
	format := imageOptions.Format
	if format == "" { format = m.ImageFormat }
	switch format {
	case "original":
		opts.Type = sourceType
	case "webp":
		opts.Type = bimg.WEBP
	case "avif":
		opts.Type = bimg.AVIF
	case "jpeg", "jpg":
		opts.Type = bimg.JPEG
	case "png":
		opts.Type = bimg.PNG
	case "", "auto":
		opts.Type = negotiateImageType(r.Header.Get("Accept"), sourceType)
	default:
		http.Error(w, "unsupported image format", http.StatusBadRequest)
		return
	}
	out, err := bimg.NewImage(data).Process(opts)
	if err != nil {
		http.Error(w, "image processing failed", http.StatusUnprocessableEntity)
		return
	}
	if h.cache != nil && cacheKey != "" { _ = h.cache.Set(cacheKey, out) }
	h.writeImage(w, out, "MISS", m.AuthMode != "" && m.AuthMode != "none", authVary(m), imageOptions)
}

func validateResourcePath(rel string) error {
	if strings.ContainsAny(rel, "\\\\%") {
		return fmt.Errorf("resource path contains an unsafe character")
	}
	for _, part := range strings.Split(rel, "/") {
		if part == "." || part == ".." {
			return fmt.Errorf("resource path contains a traversal segment")
		}
		for _, r := range part {
			if r < 0x20 || r == 0x7f {
				return fmt.Errorf("resource path contains a control character")
			}
		}
	}
	return nil
}

func isAllowedSourceFormat(format string, allowed []string) bool {
	if len(allowed) == 0 {
		allowed = filemap.DefaultImageAllowedFormats()
	}
	for _, candidate := range allowed {
		if candidate == format { return true }
	}
	return false
}
