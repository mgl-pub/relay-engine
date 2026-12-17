# Media Processing Capability Assessment

Status: architecture assessment only. No video, audio, PDF, or Office processing is enabled by this document.

## Decision

Keep the current Relay Engine request path synchronous and optimized for file delivery and image transformations. Do not add FFmpeg, LibreOffice, or PDF parsers to the main HTTP process. Media conversion has materially different CPU, memory, timeout, and isolation requirements.

When media processing is implemented, introduce a separate worker boundary:

```text
Client -> Nginx -> Relay Engine API
                     |-- File Map / Auth / delivery
                     |-- submit bounded processing job
                     v
                 Job queue
                     v
              Isolated worker pool
                 |-- FFmpeg worker
                 |-- PDF worker
                 |-- Office worker
                     v
              output to configured HTTP/local backend
```

The first version should be opt-in per File Map and per operation. It should never execute arbitrary user-supplied command lines or accept arbitrary remote URLs as worker inputs.

## Video

**Candidate engine:** FFmpeg.

Potential scope:
- Probe metadata (duration, codecs, dimensions, frame rate).
- Generate poster frames and bounded preview clips.
- Transcode to a small, explicit set of codecs and containers.
- Later evaluate HLS/DASH packaging as an asynchronous job.

Risks and controls:
- Enforce input byte size, duration, dimensions, frame rate, stream count, output size, and wall-clock limits.
- Invoke FFmpeg with a fixed argument builder; never concatenate shell strings.
- Run as an unprivileged user with a read-only root filesystem, restricted mounts, no network by default, CPU/memory/PID limits, and process timeouts.
- Treat demuxers, subtitle streams, attachments, and nested playlists as untrusted input.
- Do not enable arbitrary protocol handlers or remote playlist fetching.
- Keep codecs and output profiles allowlisted.

Recommendation: start with metadata probing and poster extraction. Defer transcoding and streaming packaging until a durable asynchronous job lifecycle exists.

## Audio

**Candidate engine:** FFmpeg, with optional dedicated tools only when a clear quality requirement exists.

Potential scope:
- Metadata probing.
- Format conversion among a limited set such as MP3, AAC/M4A, Opus, and WAV.
- Loudness normalization using a documented target profile.
- Short waveform/preview generation.

Risks and controls:
- Bound duration, sample rate, channel count, bitrate, and output size.
- Apply the same isolated-worker model as video.
- Do not imply speech recognition, transcription, or voice synthesis are included in media conversion.

Recommendation: implement audio after the worker and job model, initially with metadata and simple format conversion.

## PDF

**Candidate tools:** Poppler utilities or MuPDF for rendering and metadata; qpdf for structural checks and safe transformations.

Potential scope:
- Page count and metadata inspection.
- Render selected pages to raster previews.
- Generate thumbnails.
- Later consider page extraction/rotation/merge as explicit operations.

Risks and controls:
- PDFs can contain JavaScript, embedded files, external references, forms, and malformed object graphs.
- Do not execute embedded scripts or follow external references.
- Enforce page count, pixel budget, resolution, file size, and processing time.
- Use a sandboxed worker and keep parser/rendering dependencies patched.

Recommendation: start with metadata and page previews. Treat PDF editing as a separate feature with stricter validation.

## Office documents

**Candidate engine:** LibreOffice headless for conversion to PDF, with format-specific metadata extraction where needed.

Potential scope:
- DOCX/XLSX/PPTX metadata and page/sheet/slide counts.
- Safe conversion to PDF for previews.
- Thumbnail generation from the converted PDF.

Risks and controls:
- Office files are ZIP containers and may include macros, external links, embedded objects, and decompression bombs.
- Reject macro-enabled formats by default; never execute macros.
- Disable network access and external resource loading.
- Use temporary isolated profiles and per-job filesystem quotas.
- Enforce archive entry count, expanded size, conversion time, and output limits.
- Consider antivirus scanning as a deployment integration, not a substitute for sandboxing.

Recommendation: begin with DOCX/XLSX/PPTX preview conversion only, in an isolated worker. Do not support legacy binary Office formats in the first iteration.

## Shared platform requirements before implementation

1. Durable asynchronous jobs with queued/running/succeeded/failed/cancelled states.
2. Idempotency keys, bounded retries, job expiration, and explicit concurrency limits.
3. Separate worker images and dependency update cadence.
4. Per-job temporary directories, non-root execution, resource quotas, and no network by default.
5. Input/output format allowlists and strict size/duration/page limits.
6. Clear API semantics for status, result retrieval, cancellation, and retention.
7. Observability for queue depth, duration, failure categories, and resource usage.
8. No requirement for S3: workers can write results to configured local directories or HTTP backends through a controlled adapter.

## Suggested implementation order

1. Build the job contract and isolated worker runner without media-specific operations.
2. Add PDF metadata and preview rendering.
3. Add Office-to-PDF preview conversion.
4. Add audio metadata and format conversion.
5. Add video metadata and poster extraction.
6. Only then evaluate expensive video transcoding and HLS/DASH.

The main Relay Engine process should remain a low-latency delivery and policy layer; heavyweight processing belongs in bounded workers.
