package cmd

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"zion-english/internal/conf"
	"zion-english/internal/utils"
)

// parseOptionalTeacherFilterID parses teacherId for optional admin list filters.
// Empty string and "0" mean all teachers. Malformed or negative values are invalid.
func parseOptionalTeacherFilterID(raw string) (int64, error) {
	tid := strings.TrimSpace(raw)
	if tid == "" || tid == "0" {
		return 0, nil
	}
	parsed, err := strconv.ParseInt(tid, 10, 64)
	if err != nil || parsed < 0 {
		return 0, ErrInvalidTeacherID
	}
	return parsed, nil
}

func formatOptionalTeacherFilterID(teacherID int64) string {
	if teacherID <= 0 {
		return ""
	}
	return strconv.FormatInt(teacherID, 10)
}

func extractPathID(r *http.Request, segment, suffix string) (int64, bool) {
	cfg := conf.Conf()
	prefix := strings.TrimSuffix(cfg.BasePath, "/") + "/" + segment + "/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		return 0, false
	}
	rest := strings.TrimPrefix(r.URL.Path, prefix)
	if suffix != "" {
		if !strings.HasSuffix(rest, suffix) {
			return 0, false
		}
		rest = strings.TrimSuffix(rest, suffix)
	}
	rest = strings.Trim(rest, "/")
	if rest == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(rest, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func listQueryParams(r *http.Request) map[string]string {
	return map[string]string{
		"q":                       r.URL.Query().Get("q"),
		"status":                  r.URL.Query().Get("status"),
		"docsStatus":              r.URL.Query().Get("docsStatus"),
		"resumeStatus":            r.URL.Query().Get("resumeStatus"),
		"connectionZoom":          r.URL.Query().Get("connectionZoom"),
		"connectionGoogle":        r.URL.Query().Get("connectionGoogle"),
		"connectionFilter":        r.URL.Query().Get("connectionFilter"),
		"profilePictureFilter":    r.URL.Query().Get("profilePictureFilter"),
		"teacherId":               r.URL.Query().Get("teacherId"),
		"email":                   r.URL.Query().Get("email"),
		"module":                  r.URL.Query().Get("module"),
		"startDate":               r.URL.Query().Get("startDate"),
		"endDate":                 r.URL.Query().Get("endDate"),
		"parentFilter":            r.URL.Query().Get("parentFilter"),
		"teacherAssignmentFilter": r.URL.Query().Get("teacherAssignmentFilter"),
		"testSeedFilter":          r.URL.Query().Get("testSeedFilter"),
		"provider":                r.URL.Query().Get("provider"),
		"sortBy":                  r.URL.Query().Get("sortBy"),
		"sortOrder":               r.URL.Query().Get("sortOrder"),
	}
}

func HttpRedirectToListPage(w http.ResponseWriter, r *http.Request, listPath string) {
	target := listPath
	if r.Header.Get(headerHXRequest) == "true" {
		if current := r.Header.Get("HX-Current-URL"); current != "" {
			if u, err := url.Parse(current); err == nil && u.Path == utils.URL(listPath) && u.RawQuery != "" {
				target = listPath + "?" + u.RawQuery
			}
		}
	}
	HttpRedirect(w, r, target)
}
