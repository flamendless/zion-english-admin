package avatars

import "testing"

func TestStudentSeed(t *testing.T) {
	if got := StudentSeed(42, " Ana "); got != "42|Ana" {
		t.Fatalf("StudentSeed(42, Ana) = %q", got)
	}
	if got := StudentSeed(0, "only name"); got != "only name" {
		t.Fatalf("StudentSeed(0, name) = %q", got)
	}
}

func TestBeamSVGStable(t *testing.T) {
	seed := StudentSeed(1, "Test Student")
	a := BeamSVG(seed, 96)
	b := BeamSVG(seed, 96)
	if a == "" || b == "" {
		t.Fatal("expected non-empty SVG")
	}
	if a != b {
		t.Fatal("same seed must produce identical SVG")
	}
}

func TestBeamSVGForAvatarSizeGating(t *testing.T) {
	seed := StudentSeed(1, "Test Student")
	if BeamSVGForAvatarSize(seed, "sm") != "" {
		t.Fatal("sm must not get beam SVG")
	}
	if BeamSVGForAvatarSize(seed, "md") != "" {
		t.Fatal("md must not get beam SVG")
	}
	if BeamSVGForAvatarSize(seed, "lg") == "" {
		t.Fatal("lg must get beam SVG")
	}
}