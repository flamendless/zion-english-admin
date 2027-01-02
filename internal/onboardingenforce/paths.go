package onboardingenforce

import (
	"strings"

	"zion-english/internal/utils"
)

func normalizeAppPath(path string) string {
	base := strings.TrimSuffix(utils.BasePath(), "/")
	if base != "" && base != "/" {
		if strings.HasPrefix(path, base) {
			path = strings.TrimPrefix(path, base)
			if path == "" {
				path = "/"
			}
		}
	}
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		path = "/"
	}
	return path
}

func setupPath(path string) bool {
	path = normalizeAppPath(path)
	if path == "/profile" || strings.HasPrefix(path, "/profile/") {
		return true
	}
	if path == "/documents" || strings.HasPrefix(path, "/documents/") {
		return true
	}
	return false
}

func mutationAllowed(path string) bool {
	path = normalizeAppPath(path)
	switch path {
	case "/security-qa", "/auth/logout":
		return true
	default:
	}
	return setupPath(path)
}
