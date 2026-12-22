package cmd

import (
	"net/http"
	"strings"
	"zion-english/frontend"
	"zion-english/internal/conf"
	"zion-english/internal/constants"
	"zion-english/internal/logs"

	"go.uber.org/zap"
)

func handleGuides(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	data := frontend.GuidesData{
		Guides: []frontend.GuideEntry{
			{
				Slug:        constants.GuideSlugGettingStarted,
				Title:       "Getting Started",
				Description: "Learn the basics: profile, students, classes, schedule, and editing records.",
				Access:      "teacher",
			},
			{
				Slug:        constants.GuideSlugConnectZoom,
				Title:       "Connect Zoom",
				Description: "Link your Zoom account so scheduled classes get a meeting room automatically.",
				Access:      "teacher",
			},
			{
				Slug:        constants.GuideSlugConnectGoogleCalendar,
				Title:       "Connect Google Calendar",
				Description: "Link Google Calendar so scheduled classes are added to your Zion English calendar automatically.",
				Access:      "teacher",
			},
			{
				Slug:        constants.GuideSlugResumeCV,
				Title:       "Resume / CV",
				Description: "Upload and update your resume from My Profile.",
				Access:      "teacher",
			},
			{
				Slug:        constants.GuideSlugIntroVideos,
				Title:       "Intro Videos",
				Description: "Submit a Google Drive or YouTube intro link and track review status.",
				Access:      "teacher",
			},
			{
				Slug:        constants.GuideSlugPayments,
				Title:       "Payments",
				Description: "Confirm received payroll payments and browse payment history.",
				Access:      "teacher",
			},
			{
				Slug:        constants.GuideSlugLeaveRequests,
				Title:       "Time-off requests",
				Description: "Submit time-off through the wizard and track approval status.",
				Access:      "teacher",
			},
			{
				Slug:        constants.GuideSlugSecurityQA,
				Title:       "Security question and answer",
				Description: "Set recovery Q&A, respond to admin campaigns, and use forgot password.",
				Access:      "teacher",
			},
			{
				Slug:        constants.GuideSlugFAQ,
				Title:       "FAQ",
				Description: "Answers about scheduled vs recorded classes, absences, earnings, and more.",
				Access:      "teacher",
			},
			{
				Slug:        constants.GuideSlugReportsAndGeneration,
				Title:       "Reports & Generation",
				Description: "Review teacher payroll summaries, preview class records, and export XLSX reports.",
				Access:      "superuser",
			},
			{
				Slug:        constants.GuideSlugPayrollWizard,
				Title:       "Payroll wizard",
				Description: "Start payroll sessions, track teacher daily logs, audit, and salary confirmation.",
				Access:      "superuser",
			},
			{
				Slug:        constants.GuideSlugAds,
				Title:       "Ads",
				Description: "Configure affiliate ad placements, rotation, and draft or published status.",
				Access:      "superuser",
			},
			{
				Slug:        constants.GuideSlugAffiliates,
				Title:       "Affiliates",
				Description: "Import Shopee product CSVs, manage the catalog, and track affiliate link clicks.",
				Access:      "superuser",
			},
			{
				Slug:        constants.GuideSlugSQLConsole,
				Title:       "SQL Console",
				Description: "Run read-only SELECT queries, save bookmarks, and review query history.",
				Access:      "superuser",
			},
		},
	}

	if err := frontend.Guides(data).Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render guides page", zap.Error(err))
	}
}

func handleGuidesPath(w http.ResponseWriter, r *http.Request) {
	slug, ok := extractGuideSlug(r)
	if !ok {
		HttpError(w, MsgNotFound, http.StatusNotFound)
		return
	}

	switch constants.GuideSlug(slug) {
	case constants.GuideSlugGettingStarted:
		handleGuideGettingStarted(w, r)
	case constants.GuideSlugConnectZoom:
		handleGuideConnectZoom(w, r)
	case constants.GuideSlugConnectGoogleCalendar:
		handleGuideConnectGoogleCalendar(w, r)
	case constants.GuideSlugResumeCV:
		handleGuideResumeCV(w, r)
	case constants.GuideSlugIntroVideos:
		handleGuideIntroVideos(w, r)
	case constants.GuideSlugPayments:
		handleGuidePayments(w, r)
	case constants.GuideSlugLeaveRequests:
		handleGuideLeaveRequests(w, r)
	case constants.GuideSlugSecurityQA:
		handleGuideSecurityQA(w, r)
	case constants.GuideSlugFAQ:
		handleGuideFAQ(w, r)
	case constants.GuideSlugReportsAndGeneration:
		handleGuideReportsGeneration(w, r)
	case constants.GuideSlugPayrollWizard:
		handleGuidePayrollWizard(w, r)
	case constants.GuideSlugAds:
		handleGuideAds(w, r)
	case constants.GuideSlugAffiliates:
		handleGuideAffiliates(w, r)
	case constants.GuideSlugSQLConsole:
		handleGuideSQLConsole(w, r)
	case constants.GuideSlugInstallTesseract:
		handleGuideInstallTesseract(w, r)
	default:
		HttpError(w, MsgNotFound, http.StatusNotFound)
	}
}

func handleGuideGettingStarted(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideGettingStarted().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render getting started guide", zap.Error(err))
	}
}

func handleGuideConnectZoom(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideConnectZoom().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render connect zoom guide", zap.Error(err))
	}
}

func handleGuideConnectGoogleCalendar(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideConnectGoogleCalendar().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render connect google calendar guide", zap.Error(err))
	}
}

func handleGuideResumeCV(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideResumeCV().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render resume cv guide", zap.Error(err))
	}
}

func handleGuideIntroVideos(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideIntroVideos().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render intro videos guide", zap.Error(err))
	}
}

func handleGuidePayments(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuidePayments().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render payments guide", zap.Error(err))
	}
}

func handleGuideLeaveRequests(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideLeaveRequests().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render leave requests guide", zap.Error(err))
	}
}

func handleGuideSecurityQA(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideSecurityQA().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render security Q&A guide", zap.Error(err))
	}
}

func handleGuideReportsGeneration(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideReportsGeneration().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render reports and generation guide", zap.Error(err))
	}
}

func handleGuidePayrollWizard(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuidePayrollWizard().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render payroll wizard guide", zap.Error(err))
	}
}

func handleGuideInstallTesseract(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideInstallTesseract().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render install tesseract guide", zap.Error(err))
	}
}

func handleGuideAds(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideAds().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render ads guide", zap.Error(err))
	}
}

func handleGuideAffiliates(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideAffiliates().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render affiliates guide", zap.Error(err))
	}
}

func handleGuideSQLConsole(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideSQLConsole().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render sql console guide", zap.Error(err))
	}
}

func handleGuideFAQ(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if err := frontend.GuideFAQ().Render(r.Context(), w); err != nil {
		logs.Log().Error("failed to render faq guide", zap.Error(err))
	}
}

func extractGuideSlug(r *http.Request) (string, bool) {
	cfg := conf.Conf()
	prefix := strings.TrimSuffix(cfg.BasePath, "/") + "/guides/"
	if !strings.HasPrefix(r.URL.Path, prefix) {
		return "", false
	}
	slug := strings.Trim(strings.TrimPrefix(r.URL.Path, prefix), "/")
	if slug == "" || strings.Contains(slug, "/") {
		return "", false
	}
	return slug, true
}
