package service

import (
	"testing"
)

// jc21/nginx-proxy-manager:2 guards the old parser, which removed every copy of the tag and returned
// "jc1/nginx-proxy-manager"
func TestSplitImage(t *testing.T) {
	tests := []struct {
		image, app, version string
	}{
		{"nginx:1.27", "nginx", "1.27"},
		{"jc21/nginx-proxy-manager:2", "jc21/nginx-proxy-manager", "2"},
		{"localhost:5000/app:1.0", "localhost:5000/app", "1.0"},
		{"localhost:5000/app", "localhost:5000/app", ""},
		{"nginx", "nginx", ""},
	}

	for _, tt := range tests {
		t.Run(tt.image, func(t *testing.T) {
			if app, version := splitImage(tt.image); app != tt.app || version != tt.version {
				t.Errorf("splitImage(%q) = %q, %q, want %q, %q", tt.image, app, version, tt.app, tt.version)
			}
		})
	}
}
