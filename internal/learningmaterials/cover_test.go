package learningmaterials

import (
	"bytes"
	"os/exec"
	"testing"
)

func TestGenerateCoverSVG(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not available")
	}
	if _, err := findPerepletGenerateScript(); err != nil {
		t.Skip("pereplet generate script not available")
	}
	svg, err := GenerateCoverSVG("Alphabet", "Zion English")
	if err != nil {
		t.Fatal(err)
	}
	if len(svg) == 0 {
		t.Fatal("expected non-empty svg")
	}
	if !bytes.Contains(svg, []byte("<svg")) {
		t.Fatalf("expected svg marker in output")
	}
}

func TestIsAppCoverURL(t *testing.T) {
	tests := []struct {
		url  string
		want bool
	}{
		{"/zion-english-admin/learning-materials/12/cover", true},
		{"https://example.com/learning-materials/5/cover", true},
		{"https://cdn.example.com/hero.png", false},
		{"", false},
	}
	for _, tc := range tests {
		if got := IsAppCoverURL(tc.url); got != tc.want {
			t.Fatalf("IsAppCoverURL(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}
