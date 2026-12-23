package avatars

import (
	"fmt"
	"strings"

	boringavatars "github.com/jesi-rgb/boring-avatars-go"
)

// StudentBeamColors matches ipeople BORING_AVATAR_COLORS.
var StudentBeamColors = []string{
	"#415eff",
	"#9700d3",
	"#1e293b",
	"#334155",
	"#e2e8f0",
}

func StudentSeed(studentID int64, name string) string {
	trimmed := strings.TrimSpace(name)
	if studentID <= 0 {
		return trimmed
	}
	return fmt.Sprintf("%d|%s", studentID, trimmed)
}

func avatarSizePx(size string) int {
	switch size {
	case "sm":
		return 32
	case "md":
		return 48
	case "nav":
		return 72
	case "lg":
		return 96
	case "xl":
		return 128
	default:
		return 48
	}
}

func beamSizeWarrantsSVG(size string) bool {
	switch size {
	case "nav", "lg", "xl":
		return true
	default:
		return false
	}
}

func BeamSVG(seed string, sizePx int) string {
	seed = strings.TrimSpace(seed)
	if seed == "" || sizePx <= 0 {
		return ""
	}
	return boringavatars.Render(boringavatars.Options{
		Name:    seed,
		Variant: boringavatars.Beam,
		Size:    sizePx,
		Square:  false,
		Colors:  StudentBeamColors,
	})
}

func BeamSVGForAvatarSize(seed, size string) string {
	if !beamSizeWarrantsSVG(size) {
		return ""
	}
	return BeamSVG(seed, avatarSizePx(size))
}