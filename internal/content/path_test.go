package content

import "testing"

func TestValidateResourcePath(t *testing.T) {
	for _, path := range []string{"", "images/a.jpg", "nested/file name.jpg"} {
		if err := validateResourcePath(path); err != nil {
			t.Errorf("valid path %q rejected: %v", path, err)
		}
	}
	for _, path := range []string{"../secret", "nested/../../secret", "%2e%2e/secret", "nested%2fsecret", "nested\\secret", "bad\x00name"} {
		if err := validateResourcePath(path); err == nil {
			t.Errorf("unsafe path %q was accepted", path)
		}
	}
}
