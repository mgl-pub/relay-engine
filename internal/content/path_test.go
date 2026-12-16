package content

import ("testing"; "net/url")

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

func TestQueryIntRejectsInvalidAndRepeatedValues(t *testing.T) {
	for _, raw := range []string{"w=abc", "w=", "w=100&w=200"} {
		values, err := url.ParseQuery(raw)
		if err != nil { t.Fatal(err) }
		if _, err := queryInt(values, "w"); err == nil {
			t.Errorf("query %q should be rejected", raw)
		}
	}
	values, _ := url.ParseQuery("w=640")
	got, err := queryInt(values, "w")
	if err != nil || got != 640 { t.Fatalf("queryInt = %d, %v; want 640, nil", got, err) }
}
