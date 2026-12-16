package content

import (
	"testing"

	"github.com/h2non/bimg"
)

func TestImageGravity(t *testing.T) {
	tests := []struct {
		position string
		want     bimg.Gravity
	}{
		{"", bimg.GravityCentre},
		{"center", bimg.GravityCentre},
		{"top", bimg.GravityNorth},
		{"right", bimg.GravityEast},
		{"bottom", bimg.GravitySouth},
		{"left", bimg.GravityWest},
		{"smart", bimg.GravitySmart},
	}
	for _, tt := range tests {
		got, err := imageGravity(tt.position)
		if err != nil {
			t.Fatalf("imageGravity(%q) returned error: %v", tt.position, err)
		}
		if got != tt.want {
			t.Errorf("imageGravity(%q) = %v, want %v", tt.position, got, tt.want)
		}
	}
}

func TestImageGravityRejectsUnknownPosition(t *testing.T) {
	if _, err := imageGravity("diagonal"); err == nil {
		t.Fatal("expected unsupported position to be rejected")
	}
}
