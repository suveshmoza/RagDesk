package document

import "testing"

func TestAllowedUpload(t *testing.T) {
	cases := []struct {
		name, file, ct string
		ok             bool
	}{
		{"md", "a.md", "text/markdown", true},
		{"txt", "a.txt", "text/plain", true},
		{"octet md", "notes.markdown", "application/octet-stream", true},
		{"pdf", "a.pdf", "application/pdf", false},
		{"html", "a.html", "text/html", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := allowedUpload(tc.file, tc.ct); got != tc.ok {
				t.Fatalf("got %v want %v", got, tc.ok)
			}
		})
	}
}
