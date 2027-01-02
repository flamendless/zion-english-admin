package cmd

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"zion-english/frontend"
	"zion-english/internal/ads"
	"zion-english/internal/announcements"
	"zion-english/internal/auth"
	"zion-english/internal/conf"
	"zion-english/internal/constants"
	"zion-english/internal/database"
	"zion-english/internal/database/queries"
	"zion-english/internal/logs"
	"zion-english/internal/metatags"
	"zion-english/internal/models"
	"zion-english/internal/notifications"
	"zion-english/internal/onboardingenforce"
	"zion-english/internal/payroll"
	"zion-english/internal/processor"
	"zion-english/internal/securityqa"
	"zion-english/internal/sheet"
	"zion-english/internal/startup"
	"zion-english/internal/storage"
	"zion-english/internal/utils"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

var webFlags WebFlags
var dbRW database.Service
var dbRO database.Service

type WebFlags struct {
	port    string
	baseURL string
	https   bool
	address string
}

type requestLogs struct {
	messages []string
}

var cmdWeb = &cobra.Command{
	Use:   "web",
	Short: "Start web server",
	Run: func(cmd *cobra.Command, args []string) {
		cfg := conf.Conf()
		if err := storage.Init(cfg); err != nil {
			panic(fmt.Sprintf("Failed to initialize storage: %v", err))
		}
		logs.Log().Info("storage initialized",
			zap.String("backend", storage.Default().Backend()),
			zap.String("bucket", cfg.Storage.R2.Bucket),
		)

		if err := database.Init(database.DBPathFromEnv()); err != nil {
			panic(fmt.Sprintf("Failed to initialize database: %v", err))
		}
		defer database.Close()

		dbRW = database.New(database.DB_MODE_RW)
		dbRO = database.New(database.DB_MODE_RO)
		initNotifyService()
		initMeetingService()
		initCalendarService()

		basePath := "/" + strings.TrimPrefix(webFlags.baseURL, "/")
		cfg.BasePath = basePath

		publicMux := http.NewServeMux()
		publicMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, basePath, http.StatusFound)
		})
		publicMux.HandleFunc(basePath+"/auth/login", handleLogin)
		publicMux.HandleFunc(basePath+"/auth/logout", handleLogoutWithAccess)
		publicMux.HandleFunc(basePath+"/auth/forgot-password", handleForgotPassword)
		publicMux.HandleFunc(basePath+"/auth/forgot-password/verify-security", handleForgotPasswordVerifySecurity)
		publicMux.HandleFunc(basePath+"/auth/forgot-password/reset", handleResetPassword)
		publicMux.HandleFunc(basePath+"/teachers/register", handleTeacherRegister)
		publicMux.HandleFunc(basePath+"/health", handleHealth)
		publicMux.HandleFunc(basePath+"/profile/zoom/callback", handleZoomCallback)
		publicMux.HandleFunc(basePath+"/profile/google-calendar/callback", handleGoogleCalendarCallback)

		publicMux.Handle(
			basePath+"/static/",
			http.StripPrefix(basePath+"/static/", http.FileServer(http.Dir("static"))),
		)
		publicMux.HandleFunc(basePath+"/ads/partials/chrome", handleAdChromePartial)

		authMux := http.NewServeMux()
		authMux.HandleFunc(basePath+"/dashboard", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleHome))
		authMux.HandleFunc(basePath+"/students", auth.RequireRole(auth.AdminAccessRoles()...)(handleStudents))
		authMux.HandleFunc(basePath+"/students/register", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handleStudentRegister))
		authMux.HandleFunc(basePath+"/teachers", auth.RequireRole(auth.AdminAccessRoles()...)(handleTeachers))
		authMux.HandleFunc(basePath+"/teachers/approve", auth.RequireRole(auth.AdminAccessRoles()...)(handleTeacherApprove))
		authMux.HandleFunc(basePath+"/teachers/unapprove", auth.RequireRole(auth.AdminAccessRoles()...)(handleTeacherUnapprove))
		authMux.HandleFunc(basePath+"/teachers/delete", auth.RequireRole(auth.AdminAccessRoles()...)(handleTeacherDelete))
		authMux.HandleFunc(basePath+"/students/", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handleStudentsPath))
		authMux.HandleFunc(basePath+"/teachers/", auth.RequireRole(auth.AdminAccessRoles()...)(handleTeachersPath))
		authMux.HandleFunc(basePath+"/classes/partials/rows", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleClassRecordsPartial))
		authMux.HandleFunc(basePath+"/classes/partials/date-preset", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleClassesDatePresetPartial))
		authMux.HandleFunc(basePath+"/classes/overdue/persistent", auth.RequireRole(auth.RoleTeacher, auth.RoleTester)(handlePersistentOverdueClassesPartial))
		authMux.HandleFunc(basePath+"/classes/", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleClassesPath))
		authMux.HandleFunc(basePath+"/classes/record", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleClassRecord))
		authMux.HandleFunc(basePath+"/classes", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleClasses))
		authMux.HandleFunc(basePath+"/schedule/partials/list", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleScheduleListPartial))
		authMux.HandleFunc(basePath+"/schedule/partials/day-timeline", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleScheduleDayTimelinePartial))
		authMux.HandleFunc(basePath+"/schedule/record", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleScheduleRecord))
		authMux.HandleFunc(basePath+"/schedule/repeat/preview", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleScheduleRepeatPreview))
		authMux.HandleFunc(basePath+"/schedule/repeat", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleScheduleRepeat))
		authMux.HandleFunc(basePath+"/schedule/series", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleScheduleSeries))
		authMux.HandleFunc(basePath+"/schedule/", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleSchedulePath))
		authMux.HandleFunc(basePath+"/schedule", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleSchedule))
		authMux.HandleFunc(basePath+"/api/meeting-link-events", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handlePostMeetingLinkEvent))
		authMux.HandleFunc(basePath+"/api/teacher-activity-events", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handlePostTeacherActivityEvents))
		authMux.HandleFunc(basePath+"/meeting-link-tracking", auth.RequireRole(auth.RoleSuperuser)(handleMeetingLinkTracking))
		authMux.HandleFunc(basePath+"/teacher-activity", auth.RequireRole(auth.RoleSuperuser)(handleTeacherActivity))
		authMux.HandleFunc(basePath+"/my-students", auth.RequireRole(auth.RoleTeacher)(handleMyStudents))
		authMux.HandleFunc(basePath+"/hub/partials/", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handleHubPartials))
		authMux.HandleFunc(basePath+"/hub", auth.RequireRole(auth.RoleTeacher)(handleHubSelf))
		authMux.HandleFunc(basePath+"/logs", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handleSystemLogs))
		authMux.HandleFunc(basePath+"/upload-logs", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handleUploadLogs))
		authMux.HandleFunc(basePath+"/changelogs", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleChangelogs))
		authMux.HandleFunc(basePath+"/feature-flags", auth.RequireRole(auth.RoleSuperuser)(handleFeatureFlags))
		authMux.HandleFunc(basePath+"/accesses", auth.RequireRole(auth.RoleSuperuser)(handleAccesses))
		authMux.HandleFunc(basePath+"/settings/reveal", auth.RequireRole(auth.RoleSuperuser)(handleSettingsReveal))
		authMux.HandleFunc(basePath+"/settings", auth.RequireRole(auth.RoleSuperuser)(handleSettings))
		authMux.HandleFunc(basePath+"/sql-console/history", auth.RequireRole(auth.RoleSuperuser)(handleSQLConsoleHistoryPartial))
		authMux.HandleFunc(basePath+"/sql-console/saved", auth.RequireRole(auth.RoleSuperuser)(handleSQLConsoleSaved))
		authMux.HandleFunc(basePath+"/sql-console/run", auth.RequireRole(auth.RoleSuperuser)(handleSQLConsoleRun))
		authMux.HandleFunc(basePath+"/sql-console", auth.RequireRole(auth.RoleSuperuser)(handleSQLConsole))
		authMux.HandleFunc(basePath+"/guides/", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handleGuidesPath))
		authMux.HandleFunc(basePath+"/guides", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handleGuides))
		authMux.HandleFunc(basePath+"/process-logs", auth.RequireRole(auth.AdminAccessRoles()...)(handleLogs))
		authMux.HandleFunc(basePath+"/process", auth.RequireRole(auth.AdminAccessRoles()...)(handleProcessPage))
		authMux.HandleFunc(basePath+"/reports/history/partials/date-preset", auth.RequireRole(auth.AdminAccessRoles()...)(handleReportsHistoryDatePresetPartial))
		authMux.HandleFunc(basePath+"/reports/history/partials/rows", auth.RequireRole(auth.AdminAccessRoles()...)(handleReportsHistoryPartial))
		authMux.HandleFunc(basePath+"/reports/history", auth.RequireRole(auth.AdminAccessRoles()...)(handleReportsHistory))
		authMux.HandleFunc(basePath+"/reports/partials/all-teachers", auth.RequireRole(auth.AdminAccessRoles()...)(handleReportsAllTeachers))
		authMux.HandleFunc(basePath+"/reports/partials/date-preset", auth.RequireRole(auth.AdminAccessRoles()...)(handleReportsDatePresetPartial))
		authMux.HandleFunc(basePath+"/reports/partials/summary-date-preset", auth.RequireRole(auth.AdminAccessRoles()...)(handleReportsSummaryDatePresetPartial))
		authMux.HandleFunc(basePath+"/reports/partials/rows", auth.RequireRole(auth.AdminAccessRoles()...)(handleReportsPartial))
		authMux.HandleFunc(basePath+"/reports/summary/view", auth.RequireRole(auth.AdminAccessRoles()...)(handleReportSummaryView))
		authMux.HandleFunc(basePath+"/reports/summary", auth.RequireRole(auth.AdminAccessRoles()...)(handleReportSummary))
		authMux.HandleFunc(basePath+"/reports/payroll-wizard/parent-payments/ocr", auth.RequireRole(auth.AdminAccessRoles()...)(handlePayrollWizardParentPaymentsOCR))
		authMux.HandleFunc(basePath+"/parent-payment-ocr/scan", auth.RequireRole(auth.AdminAccessRoles()...)(handleParentPaymentOCRToolScan))
		authMux.HandleFunc(basePath+"/parent-payment-ocr", auth.RequireRole(auth.AdminAccessRoles()...)(handleParentPaymentOCRTool))
		authMux.HandleFunc(basePath+"/reports/", auth.RequireRole(auth.AdminAccessRoles()...)(handleReportsPath))
		authMux.HandleFunc(basePath+"/reports", auth.RequireRole(auth.AdminAccessRoles()...)(handleReports))
		authMux.HandleFunc(basePath+"/payments/partials/date-preset", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handlePaymentsDatePresetPartial))
		authMux.HandleFunc(basePath+"/payments/partials/rows", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handlePaymentsPartial))
		authMux.HandleFunc(basePath+"/payments/", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handlePaymentsPath))
		authMux.HandleFunc(basePath+"/payments", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handlePayments))
		authMux.HandleFunc(basePath+"/analytics/partials/date-preset", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handleAnalyticsDatePresetPartial))
		authMux.HandleFunc(basePath+"/analytics", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handleAnalytics))
		authMux.HandleFunc(basePath+"/api/analytics", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handleGetAnalytics))
		authMux.HandleFunc(basePath+"/my-earnings", auth.RequireRole(auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleMyEarnings))
		authMux.HandleFunc(basePath+"/teachers-earnings/partials/rows", auth.RequireRole(auth.AdminAccessRoles()...)(handleTeachersEarningsPartial))
		authMux.HandleFunc(basePath+"/teachers-earnings", auth.RequireRole(auth.AdminAccessRoles()...)(handleTeachersEarnings))
		authMux.HandleFunc(basePath+"/student-relationships/partials/student-search", auth.RequireRole(auth.AdminAccessRoles()...)(handleStudentRelationshipStudentSearch))
		authMux.HandleFunc(basePath+"/student-relationships", auth.RequireRole(auth.AdminAccessRoles()...)(handleStudentRelationships))
		authMux.HandleFunc(basePath+"/api/student-relationships/graph", auth.RequireRole(auth.AdminAccessRoles()...)(handleGetStudentRelationshipGraph))
		authMux.HandleFunc(basePath+"/download/processed", auth.RequireRole(auth.AdminAccessRoles()...)(handleDownload))
		authMux.HandleFunc(basePath+"/profile", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleProfile))
		authMux.HandleFunc(basePath+"/profile/mobile", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleProfileMobile))
		authMux.HandleFunc(basePath+"/profile/names", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleProfileNames))
		authMux.HandleFunc(basePath+"/profile/password", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleProfilePassword))
		authMux.HandleFunc(basePath+"/profile/security-qa", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleProfileSecurityQA))
		authMux.HandleFunc(basePath+"/profile/avatar", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleProfileAvatar))
		authMux.HandleFunc(basePath+"/profile/picture", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleProfilePicture))
		authMux.HandleFunc(basePath+"/profile/document", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleProfileDocument))
		authMux.HandleFunc(basePath+"/profile/resume", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleProfileResume))
		authMux.HandleFunc(basePath+"/profile/intro-video", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleProfileIntroVideo))
		authMux.HandleFunc(basePath+"/profile/zoom/connect", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleZoomConnect))
		authMux.HandleFunc(basePath+"/profile/zoom/disconnect", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleZoomDisconnect))
		authMux.HandleFunc(basePath+"/profile/google-calendar/connect", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleGoogleCalendarConnect))
		authMux.HandleFunc(basePath+"/profile/google-calendar/disconnect", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleGoogleCalendarDisconnect))
		authMux.HandleFunc(basePath+"/profile/notifications", auth.RequireRole(auth.RoleTeacher, auth.RoleAdmin, auth.RoleTester)(handleProfileNotificationPreferences))
		documentsRole := auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)
		authMux.HandleFunc(basePath+"/documents/partials/rows", documentsRole(handleDocumentsPartial))
		authMux.HandleFunc(basePath+"/documents", documentsRole(handleDocuments))
		authMux.HandleFunc(basePath+"/documents/", documentsRole(handleDocumentsPath))
		introVideosRole := auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)
		authMux.HandleFunc(basePath+"/intro-videos/partials/rows", introVideosRole(handleIntroVideosPartial))
		authMux.HandleFunc(basePath+"/intro-videos", introVideosRole(handleIntroVideos))
		authMux.HandleFunc(basePath+"/intro-videos/", introVideosRole(handleIntroVideosPath))
		authMux.HandleFunc(basePath+"/admin-role-requests", auth.RequireRole(auth.RoleSuperuser)(handleTeacherAdminRoleRequests))
		authMux.HandleFunc(basePath+"/admin-role-requests/", auth.RequireRole(auth.RoleSuperuser)(handleTeacherAdminRoleRequestsPath))
		leaveRequestsRole := auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)
		authMux.HandleFunc(basePath+"/leave-requests", leaveRequestsRole(handleLeaveRequests))
		authMux.HandleFunc(basePath+"/leave-requests/", leaveRequestsRole(handleLeaveRequestsPath))
		authMux.HandleFunc(basePath+"/onboarding/persistent", auth.RequireRole(auth.RoleTeacher)(handlePersistentOnboardingPartial))
		authMux.HandleFunc(basePath+"/security-qa", auth.RequireRole(auth.RoleTeacher)(handleSecurityQASubmit))
		authMux.HandleFunc(basePath+"/feature-flags/security-qa/request-all", auth.RequireRole(auth.RoleSuperuser)(handleFeatureFlagsSecurityQARequestAll))
		authMux.HandleFunc(basePath+"/background-jobs/persistent", auth.RequireRole(auth.RoleTeacher)(handlePersistentBackgroundJobsPartial))
		authMux.HandleFunc(basePath+"/role", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleGetRole))
		authMux.HandleFunc(basePath+"/header-avatar", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleHeaderAvatar))
		authMux.HandleFunc(basePath+"/refresh", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleRefreshPage))
		authMux.HandleFunc(basePath+"/api/teachers", auth.RequireRole(auth.AdminAccessRoles()...)(handleGetTeachers))
		authMux.HandleFunc(basePath+"/api/teachers/search", auth.RequireRole(auth.AdminAccessRoles()...)(handleSearchTeachers))
		authMux.HandleFunc(basePath+"/api/teacher-row", auth.RequireRole(auth.AdminAccessRoles()...)(handleGetTeacherRow))
		authMux.HandleFunc(basePath+"/api/students", auth.RequireRole(auth.AdminAccessRoles()...)(handleGetStudents))
		authMux.HandleFunc(basePath+"/api/students/search", auth.RequireRole(auth.AdminAccessRoles()...)(handleSearchStudents))
		authMux.HandleFunc(basePath+"/partials/nationality-flag", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)(handleNationalityFlagPartial))
		// RoleTester can search learning materials when linking resources during class record/schedule flows.
		authMux.HandleFunc(basePath+"/api/learning-materials/search", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleSearchLearningMaterials))
		authMux.HandleFunc(basePath+"/api/me/students", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleGetMyStudents))
		authMux.HandleFunc(basePath+"/api/scheduled-classes", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleGetScheduledClasses))
		authMux.HandleFunc(basePath+"/api/teacher-picture", auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)(handleTeacherPicture))
		authMux.HandleFunc(basePath+"/announcements", auth.RequireRole(auth.AdminAccessRoles()...)(handleAnnouncements))
		authMux.HandleFunc(basePath+"/announcements/register", auth.RequireRole(auth.AdminAccessRoles()...)(handleAnnouncementRegister))
		authMux.HandleFunc(basePath+"/announcements/", auth.RequireRole(auth.AdminAccessRoles()...)(handleAnnouncementsPath))
		payrollAdmin := auth.RequireRole(auth.AdminAccessRoles()...)
		authMux.HandleFunc(basePath+"/payroll/partials/date-preset", payrollAdmin(handlePayrollDatePresetPartial))
		authMux.HandleFunc(basePath+"/payroll/start", payrollAdmin(handlePayrollStart))
		authMux.HandleFunc(basePath+"/payroll/daily-logs/confirm", auth.RequireRole(auth.RoleTeacher, auth.RoleTester)(handlePayrollDailyLogsConfirm))
		authMux.HandleFunc(basePath+"/payroll/daily-logs/defer", auth.RequireRole(auth.RoleTeacher, auth.RoleTester)(handlePayrollDailyLogsDefer))
		authMux.HandleFunc(basePath+"/payroll/sessions/", payrollAdmin(handlePayrollPath))
		authMux.HandleFunc(basePath+"/payroll", payrollAdmin(handlePayroll))
		authMux.HandleFunc(basePath+"/meta", auth.RequireRole(auth.AdminAccessRoles()...)(handleMeta))
		authMux.HandleFunc(basePath+"/meta/", auth.RequireRole(auth.AdminAccessRoles()...)(handleMetaPath))
		affiliatesRole := auth.RequireRole(auth.RoleSuperuser)
		affiliateLinkRole := auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)
		authMux.HandleFunc(basePath+"/affiliate-link/", affiliateLinkRole(handleAffiliateLink))
		authMux.HandleFunc(basePath+"/affiliate-creative/image", affiliateLinkRole(handleAffiliateCreativeImageByKey))
		authMux.HandleFunc(basePath+"/affiliate-creative/", affiliateLinkRole(handleAffiliateCreativeImageByID))
		authMux.HandleFunc(basePath+"/affiliates/import/save", affiliatesRole(handleAffiliateImportSave))
		authMux.HandleFunc(basePath+"/affiliates/upload", affiliatesRole(handleAffiliateUpload))
		authMux.HandleFunc(basePath+"/affiliates/upload/impact", affiliatesRole(handleAffiliateImpactUpload))
		authMux.HandleFunc(basePath+"/affiliates", affiliatesRole(handleAffiliates))
		authMux.HandleFunc(basePath+"/affiliates/", affiliatesRole(handleAffiliatesPath))
		adsRole := auth.RequireRole(auth.RoleSuperuser)
		authMux.HandleFunc(basePath+"/ads/partials/affiliate-search", adsRole(handleAdAffiliateSearch))
		authMux.HandleFunc(basePath+"/ads/partials/affiliate-product-ids", adsRole(handleAdAffiliateProductIDs))
		authMux.HandleFunc(basePath+"/ads", adsRole(handleAds))
		authMux.HandleFunc(basePath+"/ads/", adsRole(handleAdsPath))
		plansRole := auth.RequireRole(auth.RoleSuperuser)
		authMux.HandleFunc(basePath+"/plans/grant", plansRole(handlePlansGrant))
		authMux.HandleFunc(basePath+"/plans/revoke", plansRole(handlePlansRevoke))
		authMux.HandleFunc(basePath+"/plans/teacher/", plansRole(handlePlansTeacherPath))
		authMux.HandleFunc(basePath+"/plans", plansRole(handlePlans))
		authMux.HandleFunc(basePath+"/exports/classes", auth.RequireRole(auth.RoleTeacher)(handleExportClasses))
		authMux.HandleFunc(basePath+"/exports/students", auth.RequireRole(auth.RoleTeacher)(handleExportStudents))
		authMux.HandleFunc(basePath+"/exports/schedule", auth.RequireRole(auth.RoleTeacher)(handleExportSchedule))
		authMux.HandleFunc(basePath+"/exports", auth.RequireRole(auth.RoleTeacher)(handleExports))
		authMux.HandleFunc(basePath+"/affiliate-ads/reports", affiliatesRole(handleAffiliateAdsReports))
		lmRole := auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)
		authMux.HandleFunc(basePath+"/learning-materials/create", lmRole(handleLearningMaterialCreate))
		authMux.HandleFunc(basePath+"/learning-materials/", lmRole(handleLearningMaterialsPath))
		authMux.HandleFunc(basePath+"/learning-materials", lmRole(handleLearningMaterials))
		tmRole := auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher)
		tmAdminRole := auth.RequireRole(auth.AdminAccessRoles()...)
		authMux.HandleFunc(basePath+"/training-materials/progress", tmAdminRole(handleTrainingMaterialsProgressReport))
		authMux.HandleFunc(basePath+"/training-materials/preview", tmAdminRole(handleTrainingMaterialURLPreview))
		authMux.HandleFunc(basePath+"/training-materials/create", tmAdminRole(handleTrainingMaterialCreate))
		authMux.HandleFunc(basePath+"/training-materials/", tmRole(handleTrainingMaterialsPath))
		authMux.HandleFunc(basePath+"/training-materials", tmRole(handleTrainingMaterials))
		notificationsRole := auth.RequireRole(auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester)
		authMux.HandleFunc(basePath+"/notifications", notificationsRole(handleNotifications))
		authMux.HandleFunc(basePath+"/notifications/panel", notificationsRole(handleNotificationsPanel))
		authMux.HandleFunc(basePath+"/notifications/unread-count", notificationsRole(handleNotificationsUnreadCount))
		authMux.HandleFunc(basePath+"/notifications/read-all", notificationsRole(handleNotificationsReadAll))
		authMux.HandleFunc(basePath+"/notifications/", notificationsRole(handleNotificationsPath))

		authHandler := auth.Middleware(cfg, dbRO.GetQueries(), auth.CSRFMiddleware(cfg, securityqa.Middleware(dbRO, onboardingenforce.Middleware(dbRO, onboardingConnector, payroll.Middleware(dbRO.GetQueries(), announcements.Middleware(dbRO.GetQueries(), authMux))))))

		rootMux := http.NewServeMux()

		// public routes
		rootMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, basePath, http.StatusFound)
		})
		rootMux.HandleFunc(basePath, handleLanding)
		rootMux.HandleFunc(basePath+"/privacy", handlePrivacy)
		rootMux.HandleFunc(basePath+"/terms", handleTerms)
		rootMux.HandleFunc(basePath+"/support", handleSupport)
		rootMux.HandleFunc(basePath+"/docs/connect-zoom", handleDocsConnectZoom)
		rootMux.HandleFunc(basePath+"/docs/connect-google-calendar", handleDocsConnectGoogleCalendar)
		rootMux.HandleFunc(basePath+"/docs/guides", handleDocsGuides)
		rootMux.HandleFunc(basePath+"/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != basePath+"/" {
				http.NotFound(w, r)
				return
			}
			http.Redirect(w, r, basePath, http.StatusMovedPermanently)
		})
		rootMux.Handle(basePath+"/auth/", publicMux)
		rootMux.Handle(basePath+"/static/", publicMux)
		rootMux.Handle(basePath+"/teachers/register", publicMux)
		rootMux.Handle(basePath+"/health", publicMux)
		rootMux.Handle(basePath+"/profile/zoom/callback", publicMux)
		rootMux.Handle(basePath+"/profile/google-calendar/callback", publicMux)
		rootMux.Handle(basePath+"/ads/partials/chrome", publicMux)

		// protected routes
		rootMux.Handle(basePath+"/dashboard", authHandler)
		rootMux.Handle(basePath+"/logs", authHandler)
		rootMux.Handle(basePath+"/upload-logs", authHandler)
		rootMux.Handle(basePath+"/changelogs", authHandler)
		rootMux.Handle(basePath+"/feature-flags", authHandler)
		rootMux.Handle(basePath+"/accesses", authHandler)
		rootMux.Handle(basePath+"/settings/reveal", authHandler)
		rootMux.Handle(basePath+"/settings", authHandler)
		rootMux.Handle(basePath+"/sql-console/history", authHandler)
		rootMux.Handle(basePath+"/sql-console/saved", authHandler)
		rootMux.Handle(basePath+"/sql-console/run", authHandler)
		rootMux.Handle(basePath+"/sql-console", authHandler)
		rootMux.Handle(basePath+"/guides", authHandler)
		rootMux.Handle(basePath+"/guides/", authHandler)
		rootMux.Handle(basePath+"/process-logs", authHandler)
		rootMux.Handle(basePath+"/process", authHandler)
		rootMux.Handle(basePath+"/parent-payment-ocr/scan", authHandler)
		rootMux.Handle(basePath+"/parent-payment-ocr", authHandler)
		rootMux.Handle(basePath+"/reports/history/partials/", authHandler)
		rootMux.Handle(basePath+"/reports/history", authHandler)
		rootMux.Handle(basePath+"/reports/partials/", authHandler)
		rootMux.Handle(basePath+"/reports", authHandler)
		rootMux.Handle(basePath+"/reports/", authHandler)
		rootMux.Handle(basePath+"/payments/partials/", authHandler)
		rootMux.Handle(basePath+"/payments", authHandler)
		rootMux.Handle(basePath+"/payments/", authHandler)
		rootMux.Handle(basePath+"/analytics/partials/", authHandler)
		rootMux.Handle(basePath+"/analytics", authHandler)
		rootMux.Handle(basePath+"/api/analytics", authHandler)
		rootMux.Handle(basePath+"/api/meeting-link-events", authHandler)
		rootMux.Handle(basePath+"/api/teacher-activity-events", authHandler)
		rootMux.Handle(basePath+"/meeting-link-tracking", authHandler)
		rootMux.Handle(basePath+"/teacher-activity", authHandler)
		rootMux.Handle(basePath+"/my-earnings", authHandler)
		rootMux.Handle(basePath+"/teachers-earnings/partials/", authHandler)
		rootMux.Handle(basePath+"/teachers-earnings", authHandler)
		rootMux.Handle(basePath+"/student-relationships/partials/", authHandler)
		rootMux.Handle(basePath+"/student-relationships", authHandler)
		rootMux.Handle(basePath+"/api/student-relationships/graph", authHandler)
		rootMux.Handle(basePath+"/download/processed", authHandler)
		rootMux.Handle(basePath+"/role", authHandler)
		rootMux.Handle(basePath+"/header-avatar", authHandler)
		rootMux.Handle(basePath+"/refresh", authHandler)
		rootMux.Handle(basePath+"/students", authHandler)
		rootMux.Handle(basePath+"/partials/nationality-flag", authHandler)
		rootMux.Handle(basePath+"/students/", authHandler)
		rootMux.Handle(basePath+"/teachers", authHandler)
		rootMux.Handle(basePath+"/teachers/", authHandler)
		rootMux.Handle(basePath+"/teachers/approve", authHandler)
		rootMux.Handle(basePath+"/teachers/unapprove", authHandler)
		rootMux.Handle(basePath+"/classes/partials/", authHandler)
		rootMux.Handle(basePath+"/classes/overdue/persistent", authHandler)
		rootMux.Handle(basePath+"/classes", authHandler)
		rootMux.Handle(basePath+"/classes/", authHandler)
		rootMux.Handle(basePath+"/schedule/partials/", authHandler)
		rootMux.Handle(basePath+"/schedule", authHandler)
		rootMux.Handle(basePath+"/schedule/", authHandler)
		rootMux.Handle(basePath+"/my-students", authHandler)
		rootMux.Handle(basePath+"/hub/partials/", authHandler)
		rootMux.Handle(basePath+"/hub", authHandler)
		rootMux.Handle(basePath+"/onboarding/persistent", authHandler)
		rootMux.Handle(basePath+"/security-qa", authHandler)
		rootMux.Handle(basePath+"/feature-flags/security-qa/request-all", authHandler)
		rootMux.Handle(basePath+"/background-jobs/persistent", authHandler)
		rootMux.Handle(basePath+"/profile", authHandler)
		rootMux.Handle(basePath+"/profile/", authHandler)
		rootMux.Handle(basePath+"/documents", authHandler)
		rootMux.Handle(basePath+"/documents/", authHandler)
		rootMux.Handle(basePath+"/intro-videos", authHandler)
		rootMux.Handle(basePath+"/intro-videos/", authHandler)
		rootMux.Handle(basePath+"/admin-role-requests", authHandler)
		rootMux.Handle(basePath+"/admin-role-requests/", authHandler)
		rootMux.Handle(basePath+"/leave-requests", authHandler)
		rootMux.Handle(basePath+"/leave-requests/", authHandler)
		rootMux.Handle(basePath+"/api/teachers", authHandler)
		rootMux.Handle(basePath+"/api/teachers/search", authHandler)
		rootMux.Handle(basePath+"/api/teacher-row", authHandler)
		rootMux.Handle(basePath+"/api/students", authHandler)
		rootMux.Handle(basePath+"/api/students/", authHandler)
		rootMux.Handle(basePath+"/api/learning-materials/search", authHandler)
		rootMux.Handle(basePath+"/api/scheduled-classes", authHandler)
		rootMux.Handle(basePath+"/api/teacher-picture", authHandler)
		rootMux.Handle(basePath+"/api/me/students", authHandler)
		rootMux.Handle(basePath+"/announcements", authHandler)
		rootMux.Handle(basePath+"/announcements/", authHandler)
		rootMux.Handle(basePath+"/payroll", authHandler)
		rootMux.Handle(basePath+"/payroll/", authHandler)
		rootMux.Handle(basePath+"/meta", authHandler)
		rootMux.Handle(basePath+"/meta/", authHandler)
		rootMux.Handle(basePath+"/affiliate-link/", authHandler)
		rootMux.Handle(basePath+"/affiliate-creative/image", authHandler)
		rootMux.Handle(basePath+"/affiliate-creative/", authHandler)
		rootMux.Handle(basePath+"/affiliates", authHandler)
		rootMux.Handle(basePath+"/affiliates/", authHandler)
		rootMux.Handle(basePath+"/ads", authHandler)
		rootMux.Handle(basePath+"/ads/", authHandler)
		rootMux.Handle(basePath+"/plans", authHandler)
		rootMux.Handle(basePath+"/plans/", authHandler)
		rootMux.Handle(basePath+"/exports", authHandler)
		rootMux.Handle(basePath+"/exports/", authHandler)
		rootMux.Handle(basePath+"/affiliate-ads/reports", authHandler)
		rootMux.Handle(basePath+"/learning-materials", authHandler)
		rootMux.Handle(basePath+"/learning-materials/", authHandler)
		rootMux.Handle(basePath+"/training-materials", authHandler)
		rootMux.Handle(basePath+"/training-materials/", authHandler)
		rootMux.Handle(basePath+"/notifications", authHandler)
		rootMux.Handle(basePath+"/notifications/", authHandler)

		handler := logRequests(securityHeaders(ads.RotationCookieMigrationMiddleware(metatags.Middleware(dbRO.GetQueries(), ads.Middleware(dbRO, rootMux)))))

		port := webFlags.port
		if !cmd.Flags().Changed("port") {
			port = strconv.Itoa(cfg.Port)
		}
		if !strings.HasPrefix(port, ":") {
			port = ":" + port
		}

		startupOpts := startup.Options{
			Cfg:        cfg,
			ListenPort: port,
			BasePath:   basePath,
			HTTPS:      webFlags.https,
			TLSAddress: webFlags.address,
			Integrations: startup.IntegrationStatus{
				ZoomConfigured:           meetingSvc != nil && meetingSvc.IsZoomConfigured(),
				GoogleCalendarConfigured: calendarSvc != nil && calendarSvc.IsConfigured(),
				MeetingService:           cfg.Meeting.Service,
			},
		}
		serverStartupOpts = startupOpts
		startup.LogStartup(startupOpts)
		startup.LogListening(startupOpts)

		var err error
		if webFlags.https {
			if webFlags.address == "" {
				panic("--address flag is required when --https is enabled")
			}
			certFile := fmt.Sprintf("/etc/letsencrypt/live/%s/fullchain.pem", webFlags.address)
			keyFile := fmt.Sprintf("/etc/letsencrypt/live/%s/privkey.pem", webFlags.address)
			err = http.ListenAndServeTLS(port, certFile, keyFile, handler)
		} else {
			err = http.ListenAndServe(port, handler)
		}

		if err != nil {
			panic(err)
		}
	},
}

func init() {
	f := cmdWeb.Flags
	f().StringVarP(&webFlags.port, "port", "p", "8080", "Port to run web server on")
	f().StringVarP(&webFlags.baseURL, "url", "b", "zion-english-admin", "Base URL")
	f().BoolVar(&webFlags.https, "https", false, "Enable HTTPS")
	f().StringVar(&webFlags.address, "address", "", "Domain address for Let's Encrypt certificates (e.g., flamendless.xyz)")
	rootCmd.AddCommand(cmdWeb)
}

func requireFloat64(n string) (float64, error) {
	if n == "" {
		return 0, ErrMissingNumericValue
	}
	v, err := strconv.ParseFloat(n, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number: %s", n)
	}
	return v, nil
}

func formIsTrialClass(r *http.Request) bool {
	return r.FormValue("is_trial_class") == "on"
}

func trialClassToInt64(v bool) int64 {
	if v {
		return 1
	}
	return 0
}

func parseStudentParentRateFields(rateValue, currency string) (sql.NullFloat64, sql.NullString, error) {
	rateValue = strings.TrimSpace(rateValue)
	currency = strings.TrimSpace(currency)
	if rateValue == "" && currency == "" {
		return sql.NullFloat64{}, sql.NullString{}, nil
	}
	if rateValue == "" {
		return sql.NullFloat64{}, sql.NullString{}, ErrParentRateRequiredWhenCurrencySet
	}
	if currency == "" {
		return sql.NullFloat64{}, sql.NullString{}, ErrParentCurrencyRequiredWhenRateSet
	}
	if !constants.ValidCurrency(currency) {
		return sql.NullFloat64{}, sql.NullString{}, ErrInvalidParentCurrency
	}
	rate, err := requireFloat64(rateValue)
	if err != nil {
		return sql.NullFloat64{}, sql.NullString{}, ErrInvalidParentRate
	}
	if rate < 0 {
		return sql.NullFloat64{}, sql.NullString{}, ErrParentRateCannotBeNegative
	}
	return sql.NullFloat64{Float64: rate, Valid: true}, sql.NullString{String: currency, Valid: true}, nil
}

func studentParentRateView(rate sql.NullFloat64, currency sql.NullString) (float64, string, bool) {
	if !rate.Valid || !currency.Valid {
		return 0, "", false
	}
	return rate.Float64, currency.String, true
}

func parseRateDurationMinutes(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return int64(constants.DefaultRateDurationMinutes), nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || !constants.ValidRateDurationMinutes(int(n)) {
		return 0, ErrInvalidRateDurationMinutes
	}
	return n, nil
}

func parseOptionalStudentIdentifier(raw string, invalidErr error) (sql.NullString, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return sql.NullString{}, nil
	}
	if len(s) > 16 {
		return sql.NullString{}, invalidErr
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return sql.NullString{}, invalidErr
		}
	}
	return sql.NullString{String: s, Valid: true}, nil
}

func requireInt64(n string) (int64, error) {
	if n == "" {
		return 0, ErrMissingIntegerValue
	}
	v, err := strconv.ParseInt(n, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid integer: %s", n)
	}
	return v, nil
}

func loginRateLimitEnabled() bool {
	return !strings.Contains(database.DBPathFromEnv(), "e2e")
}

func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		if ip, _, ok := strings.Cut(forwarded, ","); ok {
			return strings.TrimSpace(ip)
		}
		return strings.TrimSpace(forwarded)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func getOrCreateUserAgentID(ctx context.Context, db database.Service, userAgentStr string) int64 {
	if userAgentStr == "" {
		return 0
	}

	uaInfo := utils.ParseUserAgent(userAgentStr)
	if uaInfo.Browser == "" {
		return 0
	}

	id, err := db.GetQueries().UpsertUserAgent(ctx, queries.UpsertUserAgentParams{
		UserAgent:      userAgentStr,
		Browser:        uaInfo.Browser,
		BrowserVersion: uaInfo.BrowserVersion,
		Os:             uaInfo.OS,
		Device:         uaInfo.Device,
	})
	if err != nil {
		return 0
	}
	return id
}

func setListRefreshTriggers(w http.ResponseWriter, events ...string) {
	if len(events) == 0 {
		return
	}
	if len(events) == 1 {
		w.Header().Set(headerHXTrigger, events[0])
		return
	}
	parts := make([]string, 0, len(events))
	for _, event := range events {
		parts = append(parts, fmt.Sprintf(`"%s":null`, event))
	}
	w.Header().Set(headerHXTrigger, "{"+strings.Join(parts, ",")+"}")
}

func respondFormMutation(w http.ResponseWriter, message, redirectPath string, refreshEvents ...string) error {
	setSuccessFlash(w, message)
	setListRefreshTriggers(w, refreshEvents...)
	if redirectPath != "" {
		setHXRedirect(w, redirectPath)
	}
	_, err := fmt.Fprint(w, message+"\n")
	return err
}

func HttpError(w http.ResponseWriter, msg string, code int) {
	setFlashCookie(w, cookieErrorFlash, msg, true)
	http.Error(w, msg, code)
}

type statusResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusResponseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := &statusResponseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(wrapped, r)

		fields := []zap.Field{
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", wrapped.status),
			zap.Duration("duration", time.Since(start)),
			zap.String("remote", clientIP(r)),
		}
		if query := r.URL.RawQuery; query != "" {
			fields = append(fields, zap.String("query", query))
		}

		logs.Log().Info("request", fields...)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy(r))
		next.ServeHTTP(w, r)
	})
}

func contentSecurityPolicy(r *http.Request) string {
	if isTrainingMaterialWatchRequest(r) {
		return strings.Join([]string{
			"default-src 'self'",
			"script-src 'self' 'unsafe-inline' https://www.youtube.com",
			"style-src 'self' 'unsafe-inline'",
			"img-src 'self' data: https://i.ytimg.com https://img.youtube.com",
			"frame-src 'self' https://www.youtube.com https://www.youtube-nocookie.com",
			"connect-src 'self'",
		}, "; ")
	}
	return strings.Join([]string{
		"default-src 'self'",
		"script-src 'self' 'unsafe-inline'",
		"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com",
		"font-src 'self' https://fonts.gstatic.com data:",
		"img-src 'self' data: https://down-ph.img.susercontent.com https://cf.shopee.ph https://a.impactradius-go.com",
		"media-src 'self' blob:",
	}, "; ")
}

func isTrainingMaterialWatchRequest(r *http.Request) bool {
	path := strings.TrimSuffix(r.URL.Path, "/")
	return strings.Contains(path, "/training-materials/") && strings.HasSuffix(path, "/watch")
}

func HttpRedirect(w http.ResponseWriter, r *http.Request, url string) {
	target := utils.URL(url)
	if r.Header.Get(headerHXRequest) == "true" {
		w.Header().Set(headerHXRedirect, target)
		w.WriteHeader(http.StatusFound)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (l *requestLogs) add(msg string) {
	entry := fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), msg)
	l.messages = append(l.messages, entry)
	logs.Log().Info(msg)
}

func handleRefreshPage(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("HX-Refresh", "true")
	w.WriteHeader(http.StatusOK)
}

func handleProcessPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		if err := frontend.Process().Render(r.Context(), w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if r.Method == http.MethodPost {
		handleProcess(w, r)
		return
	}
	HttpError(w, MsgMethodNotAllowed, http.StatusMethodNotAllowed)
}

func handleProcess(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	ctx := r.Context()
	rl := &requestLogs{}
	var req models.ProcessRequest
	var outputPath string

	if err := r.ParseForm(); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	req.TeacherID = r.FormValue("teacherID")
	req.DriveURL = r.FormValue("driveUrl")
	req.Name = r.FormValue("name")
	req.Template = r.FormValue("templateSelect")
	req.StartDate = r.FormValue("startDate")
	req.EndDate = r.FormValue("endDate")
	req.NameCol = r.FormValue("nameCol")
	req.DurationCol = r.FormValue("durationCol")
	req.RateCol = r.FormValue("rateCol")
	req.StatusCol = r.FormValue("statusCol")
	req.ExcludedRows = r.FormValue("excludedRows")

	if err := validateProcessRequest(&req); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	rl.add("Processing request for: " + req.Name)

	inputPath := filepath.Join("tmp", fmt.Sprintf("%s_input.csv", req.Name))
	if err := sheet.DownloadDriveSheet(req.DriveURL, inputPath); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	rl.add("Downloaded file to: " + inputPath)

	parsedStartDate, err := processor.ParseDateString(req.StartDate)
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	targetStartDate := *parsedStartDate

	parsedEndDate, err := processor.ParseDateString(req.EndDate)
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	targetEndDate := *parsedEndDate

	colIndices := processor.ColumnIndices{
		Name:      processor.ColumnLetterToIndex(req.NameCol),
		Duration:  processor.ColumnLetterToIndex(req.DurationCol),
		Rate:      processor.ColumnLetterToIndex(req.RateCol),
		Status:    processor.ColumnLetterToIndex(req.StatusCol),
		StartTime: -1,
		EndTime:   -1,
		Link:      -1,
	}

	excludedRows := make(map[int]bool)
	if req.ExcludedRows != "" {
		parts := strings.Split(req.ExcludedRows, ",")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part != "" {
				if rowNum, err := strconv.Atoi(part); err == nil && rowNum > 0 {
					excludedRows[rowNum] = true
				}
			}
		}
	}

	records, err := processor.ProcessCSVFile(inputPath, targetStartDate, targetEndDate, colIndices, excludedRows)
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	rl.add(fmt.Sprintf("Processed %d records", len(records)))

	if len(records) == 0 {
		rl.add("No record found...")
		sendErrorLog(w, "no record found")
		return
	}

	safename := utils.SanitizeFilename(req.Name)
	filename := fmt.Sprintf("%s_output_%s.xlsx", safename, utils.RandomString(8))
	outputPath = filepath.Join("tmp", filename)
	if err := processor.SaveRecords(records, outputPath, colIndices, req.Name); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	rl.add("Saved output to: " + outputPath)

	var total float64
	var minRow, maxRow int
	if len(records) > 0 {
		minRow = records[0].OriginalRowIndex
		maxRow = records[0].OriginalRowIndex
	}
	for _, rec := range records {
		total += rec.Rate
		if rec.OriginalRowIndex < minRow {
			minRow = rec.OriginalRowIndex
		}
		if rec.OriginalRowIndex > maxRow {
			maxRow = rec.OriginalRowIndex
		}
	}

	var rowRange string
	if len(records) > 0 {
		if minRow == maxRow {
			rowRange = fmt.Sprintf("Row: %d", minRow)
		} else {
			rowRange = fmt.Sprintf("Rows: %d-%d", minRow, maxRow)
		}
	}

	responseRecords := make([]models.RecordRow, len(records))
	for i, rec := range records {
		responseRecords[i] = models.RecordRow{
			Name:     rec.Name,
			Date:     rec.Date,
			Duration: rec.DurationInMinutes,
			Rate:     rec.Rate,
			Status:   rec.Status,
		}
		if rec.StartTime != nil {
			responseRecords[i].StartTime = rec.StartTime.Format("15:04")
		}
		if rec.EndTime != nil {
			responseRecords[i].EndTime = rec.EndTime.Format("15:04")
		}
		responseRecords[i].Link = rec.GoogleLink
	}

	logToDB(dbRW, &req, r.UserAgent(), outputPath, "")

	teacherID, err := requireInt64(req.TeacherID)
	if err != nil {
		sendErrorLog(w, "invalid teacher ID")
		return
	}

	processMsg := fmt.Sprintf(
		"processed sheet for teacher '%s': %d records (%s to %s), %s",
		req.Name, len(records), req.StartDate, req.EndDate, filename,
	)
	if err := dbRW.GetQueries().UpdateTeacherTemplate(ctx, queries.UpdateTeacherTemplateParams{
		ID:       teacherID,
		Template: sql.NullString{String: req.Template, Valid: true},
	}); err != nil {
		logs.Log().Error("update teacher template", zap.Error(err))
	} else {
		processMsg += fmt.Sprintf(", template updated to '%s'", req.Template)
	}
	insertAuditLogAs(ctx, auth.GetUser(ctx), "process", processMsg)

	processRecords := make([]frontend.ProcessRecord, len(responseRecords))
	for i, rec := range responseRecords {
		processRecords[i] = frontend.ProcessRecord{
			Name:     rec.Name,
			Date:     rec.Date,
			Duration: rec.Duration,
			Rate:     rec.Rate,
			Status:   rec.Status,
		}
	}

	if err := frontend.ProcessResponse(
		filename,
		req.DriveURL,
		rowRange,
		total,
		processRecords,
		rl.messages,
	).Render(ctx, w); err != nil {
		logs.Log().Error("failed to render process response", zap.Error(err))
		sendErrorLog(w, err.Error())
	}
}

func handleDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendErrorLog(w, MsgMethodNotAllowed)
		return
	}

	filename := r.URL.Query().Get("filename")
	if filename == "" {
		sendErrorLog(w, "missing filename")
		return
	}

	base := reportOutputBasename(filename)
	if base == "" {
		sendErrorLog(w, "invalid path")
		return
	}

	auditReportDownload(r.Context(), base)

	if serveReportDownload(w, r, base) {
		return
	}

	const baseDir = "tmp"
	fullPath := filepath.Join(baseDir, base)
	if !strings.HasPrefix(fullPath, filepath.Clean(baseDir)+string(os.PathSeparator)) {
		sendErrorLog(w, "invalid path")
		return
	}

	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		sendErrorLog(w, "file not found")
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", base))
	http.ServeFile(w, r, fullPath)
}

func validateProcessRequest(req *models.ProcessRequest) error {
	if err := utils.ValidateDriveSpreadsheetURL(req.DriveURL); err != nil {
		if errors.Is(err, utils.ErrInvalidDriveSpreadsheetURL) {
			return ErrInvalidGoogleSpreadsheetURL
		}
		return ErrGoogleSpreadsheetURLRequired
	}

	// Validate name
	matched, _ := regexp.MatchString(`^[a-zA-Z.\s-]+$`, req.Name)
	if !matched {
		return ErrNameInvalidCharacters
	}

	// Validate dates
	if req.StartDate == "" {
		return ErrStartDateRequired
	}
	if req.EndDate == "" {
		return ErrEndDateRequired
	}

	parsedStartDate, err := processor.ParseDateString(req.StartDate)
	if err != nil {
		return ErrInvalidStartDateFormat
	}

	parsedEndDate, err := processor.ParseDateString(req.EndDate)
	if err != nil {
		return ErrInvalidEndDateFormat
	}

	if !parsedEndDate.After(*parsedStartDate) {
		return ErrEndDateBeforeStart
	}

	return nil
}

func logToDB(dbService database.Service, req *models.ProcessRequest, userAgent, outputPath, errMsg string) {
	if req == nil {
		return
	}

	procLog := &database.ProcessingLog{
		GoogleDriveUrl: req.DriveURL,
		Name:           req.Name,
		Template:       sql.NullString{String: req.Template, Valid: req.Template != ""},
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		ExcludedRows:   sql.NullString{String: req.ExcludedRows, Valid: req.ExcludedRows != ""},
		Useragent:      sql.NullString{String: userAgent, Valid: userAgent != ""},
		OutputPath:     sql.NullString{String: outputPath, Valid: outputPath != ""},
		Errors:         sql.NullString{String: errMsg, Valid: errMsg != ""},
	}

	if err := database.InsertProcessingLog(dbService, procLog); err != nil {
		logs.Log().Error("Failed to insert processing log", zap.Error(err))
	}
}

func formatStudentRelationships(rels []queries.GetAllStudentRelationshipsRow) string {
	if len(rels) == 0 {
		return ""
	}
	parts := make([]string, len(rels))
	for i, r := range rels {
		relatedName := studentDisplayName(r.RelatedStudentName, r.RelatedStudentNumber, sql.NullString{})
		if r.Relationship.Valid && r.Relationship.String != "" {
			parts[i] = fmt.Sprintf("%s → %s", r.Relationship.String, relatedName)
		} else {
			parts[i] = relatedName
		}
	}
	return strings.Join(parts, "; ")
}

func handleStudentRegister(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user := auth.GetUser(ctx)
	role := auth.GetRole(ctx)
	isSuperuser := auth.HasAdminAccess(role)

	if r.Method == http.MethodGet {
		nationalities, err := loadNationalityOptions(ctx)
		if err != nil {
			HttpError(w, "Failed to load nationalities", http.StatusInternalServerError)
			return
		}
		writeHTML(w)
		frontend.RegisterStudent(frontend.RegisterStudentData{
			IsSuperuser:     isSuperuser,
			CanEditTestSeed: role == auth.RoleSuperuser,
			Nationalities:   nationalities,
		}).Render(ctx, w)
		return
	}

	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	if role == auth.RoleTeacher && user.ID == 0 {
		HttpError(w, MsgUnauthorized, http.StatusUnauthorized)
		return
	}

	rl := &requestLogs{}

	if err := r.ParseForm(); err != nil {
		sendErrorLog(w, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	ratePerClass, err := requireFloat64(r.FormValue("ratePerClass"))
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	rateDurationMinutes, err := parseRateDurationMinutes(r.FormValue("rateDurationMinutes"))
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	var teacherIDs []int64
	if isSuperuser {
		teacherIDs, err = parseAssignedTeacherIDs(ctx, dbRO.GetQueries(), r.Form["teachers"])
		if err != nil {
			sendErrorLog(w, err.Error())
			return
		}
	} else {
		teacherIDs, err = parseAssignedTeacherIDs(ctx, dbRO.GetQueries(), []string{strconv.FormatInt(user.ID, 10)})
		if err != nil {
			sendErrorLog(w, err.Error())
			return
		}
	}

	relatedStudentID := int64(0)
	if isSuperuser {
		if relatedStudentValue := r.FormValue("relatedStudentId"); relatedStudentValue != "" {
			relatedStudentID, err = strconv.ParseInt(relatedStudentValue, 10, 64)
			if err != nil {
				sendErrorLog(w, "invalid related student")
				return
			}
		}
	}

	req := models.StudentRegisterRequest{
		Name:                r.FormValue("name"),
		Currency:            r.FormValue("currency"),
		RatePerClass:        ratePerClass,
		RateDurationMinutes: rateDurationMinutes,
		Status:              r.FormValue("status"),
		ParentName:          r.FormValue("parentName"),
	}
	if isSuperuser {
		req.Contact = r.FormValue("contact")
		req.StudentNumber = r.FormValue("studentNumber")
		req.ParentNumber = r.FormValue("parentNumber")
		req.AssignedColor = r.FormValue("assignedColor")
		req.InactiveReason = r.FormValue("inactiveReason")
		req.Relationship = r.FormValue("relationship")
		req.RelatedStudentID = relatedStudentID
	} else {
		req.AssignedColor = constants.DefaultAssignedColor
	}

	if err := validateStudentRequest(&req); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	var parentRate sql.NullFloat64
	var parentCurrency sql.NullString
	if isSuperuser {
		parentRate, parentCurrency, err = parseStudentParentRateFields(r.FormValue("parentRate"), r.FormValue("parentCurrency"))
		if err != nil {
			sendErrorLog(w, err.Error())
			return
		}
	}

	studentNumber, parentNumber, err := studentIdentifierFieldsFromForm(req.StudentNumber, req.ParentNumber)
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	legalName, err := parseStudentLegalName(r.FormValue("legalName"))
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	nationalityID, err := parseStudentNationalityID(r.Context(), r.FormValue("nationalityId"))
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	rl.add(fmt.Sprintf("Registering student: %s", req.Name))

	if req.AssignedColor == "" {
		req.AssignedColor = constants.DefaultTeacherAssignedColor
	}

	if req.RelatedStudentID > 0 {
		_, err := dbRO.GetQueries().GetStudentByID(r.Context(), req.RelatedStudentID)
		if err != nil {
			sendErrorLog(w, "related student not found")
			return
		}
	}

	tx, err := dbRW.GetDB().BeginTx(r.Context(), nil)
	if err != nil {
		sendErrorLog(w, MsgFailedToStartTransaction)
		return
	}
	defer tx.Rollback()

	qtx := dbRW.GetQueries().WithTx(tx)

	isTestSeed := int64(0)
	if role == auth.RoleSuperuser {
		isTestSeed = parseIsTestSeedForm(r.FormValue("isTestSeed"))
	}
	studentID, err := qtx.InsertStudent(r.Context(), queries.InsertStudentParams{
		Name:                req.Name,
		StudentNumber:       studentNumber,
		ParentNumber:        parentNumber,
		Currency:            req.Currency,
		Contact:             sql.NullString{String: req.Contact, Valid: req.Contact != ""},
		RatePerClass:        req.RatePerClass,
		RateDurationMinutes: req.RateDurationMinutes,
		ParentName:          sql.NullString{String: req.ParentName, Valid: req.ParentName != ""},
		ParentRate:          parentRate,
		ParentCurrency:      parentCurrency,
		AssignedColor:       req.AssignedColor,
		Status:              req.Status,
		InactiveReason:      sql.NullString{String: req.InactiveReason, Valid: req.InactiveReason != ""},
		DeletedReason:       sql.NullString{},
		IsTestSeed:          isTestSeed,
		LegalName:           legalName,
		NationalityID:       nationalityID,
	})
	if err != nil {
		sendErrorLog(w, "Failed to register student")
		return
	}

	for _, tid := range teacherIDs {
		err = qtx.InsertTeacherStudentM2M(r.Context(), queries.InsertTeacherStudentM2MParams{
			TeacherID: tid,
			StudentID: studentID,
		})
		if err != nil {
			sendErrorLog(w, "Failed to assign teacher")
			return
		}
	}

	if req.RelatedStudentID > 0 {
		if req.RelatedStudentID == studentID {
			sendErrorLog(w, "a student cannot be related to themselves")
			return
		}

		err = qtx.InsertStudentRelationship(r.Context(), queries.InsertStudentRelationshipParams{
			StudentID:        studentID,
			RelatedStudentID: req.RelatedStudentID,
			Relationship:     sql.NullString{String: req.Relationship, Valid: req.Relationship != ""},
		})
		if err != nil {
			sendErrorLog(w, "Failed to save student relationship")
			return
		}
		rl.add(fmt.Sprintf("Linked to related student ID: %d", req.RelatedStudentID))
	}

	if err := tx.Commit(); err != nil {
		sendErrorLog(w, "Failed to register student")
		return
	}
	for _, tid := range teacherIDs {
		rl.add(fmt.Sprintf("Assigned student to teacher ID: %d", tid))
	}

	rl.add(fmt.Sprintf("Successfully registered student: %s", req.Name))

	insertAuditLogAs(r.Context(), auth.GetUser(r.Context()), "students", fmt.Sprintf("registered student '%s' (%s)", req.Name, auditTeacherRefsList(r.Context(), teacherIDs)))
	notifyTeachers(r.Context(), teacherIDs, teacherNamesMap(r.Context(), teacherIDs), auth.GetUser(r.Context()), notifications.KindStudentRegistered,
		fmt.Sprintf("New student '%s' was assigned to you", req.Name))

	if err := respondFormMutation(w, fmt.Sprintf("Student '%s' registered successfully", req.Name), "/students"); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	for _, log := range rl.messages {
		if _, err := fmt.Fprint(w, log+"\n"); err != nil {
			sendErrorLog(w, err.Error())
			return
		}
	}
}

func validateStudentRequest(req *models.StudentRegisterRequest) error {
	if req.Name == "" {
		return ErrNameRequired
	}

	if !constants.ValidCurrency(req.Currency) {
		return ErrInvalidCurrency
	}

	if req.RatePerClass < 0 {
		return ErrRatePerClassCannotBeNegative
	}
	if !constants.ValidRateDurationMinutes(int(req.RateDurationMinutes)) {
		return ErrInvalidRateDurationMinutes
	}

	if req.AssignedColor == "" {
		return ErrAssignedColorRequired
	}

	if !constants.ValidStudentStatus(req.Status) {
		return ErrInvalidStudentStatus
	}

	req.InactiveReason = strings.TrimSpace(req.InactiveReason)
	if req.Status == "inactive" && req.InactiveReason == "" {
		return ErrInactiveReasonRequired
	}
	if req.Status == "active" {
		req.InactiveReason = ""
	}

	return nil
}

func handleGetTeacherRow(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	rowKey := strconv.FormatInt(time.Now().UnixNano(), 10)
	if err := frontend.TeacherAssignRow("", "", rowKey, true).Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleTeacherRegister(w http.ResponseWriter, r *http.Request) {
	user, loggedIn := auth.UserFromRequest(r, conf.Conf())
	var role auth.Role
	if loggedIn && auth.SessionUserValid(r.Context(), dbRO.GetQueries(), user) {
		role = user.Role
		if role == auth.RoleTeacher {
			HttpError(w, MsgAccessDenied, http.StatusForbidden)
			return
		}
	}

	isSuperuser := auth.HasAdminAccess(role)

	if r.Method == http.MethodGet {
		if err := frontend.RegisterTeacher(isSuperuser, role).Render(r.Context(), w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	if !isSuperuser {
		ip := clientIP(r)
		if !auth.RegistrationAllowed(ip) {
			sendErrorLog(w, "Registration limit reached for this network. Please try again later or contact an administrator.")
			return
		}
	}

	rl := &requestLogs{}

	if err := r.ParseForm(); err != nil {
		sendErrorLog(w, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	req, err := parseTeacherForm(r, true)
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	if req.JoiningDate == "" {
		req.JoiningDate = time.Now().Format("2006-01-02")
	}

	if err := validateTeacherRegisterRequest(&req); err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	if err := validateTeacherSecurityQA(&req, !isSuperuser || !securityQAFieldsEmpty(&req)); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	rl.add(fmt.Sprintf("Registering teacher: %s", req.Name))

	mobileCount, err := dbRW.GetQueries().GetTeacherCountByMobile(r.Context(), req.MobileNumber)
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	if mobileCount > 0 {
		existing, lookupErr := dbRW.GetQueries().GetTeacherByMobile(r.Context(), req.MobileNumber)
		if lookupErr == nil && existing.Status == string(constants.TeacherStatusPending) {
			sendErrorLog(w, "An account with this mobile number is awaiting approval")
			return
		}
		sendErrorLog(w, "A teacher with this mobile number already exists")
		return
	}

	emailCount, err := dbRW.GetQueries().GetTeacherCountByEmail(r.Context(), req.Email)
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	if emailCount > 0 {
		existing, lookupErr := dbRW.GetQueries().GetTeacherByEmail(r.Context(), req.Email)
		if lookupErr == nil && existing.Status == string(constants.TeacherStatusPending) {
			sendErrorLog(w, "An account with this email is awaiting approval")
			return
		}
		sendErrorLog(w, "A teacher with this email already exists")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		sendErrorLog(w, "Failed to hash password")
		return
	}

	if req.AssignedColor == "" {
		req.AssignedColor = constants.DefaultTeacherAssignedColor
	}

	teacherStatus := string(constants.TeacherStatusPending)
	if isSuperuser {
		teacherStatus = string(constants.TeacherStatusApproved)
	}

	err = dbRW.GetQueries().InsertTeacher(r.Context(), queries.InsertTeacherParams{
		FirstName:           req.FirstName,
		MiddleName:          req.MiddleName,
		LastName:            req.LastName,
		Birthdate:           req.Birthdate,
		Address:             req.Address,
		JoiningDate:         req.JoiningDate,
		MobileNumber:        req.MobileNumber,
		Email:               req.Email,
		Certifications:      sql.NullString{String: req.Certifications, Valid: req.Certifications != ""},
		AssignedColor:       req.AssignedColor,
		RatePerClass:        req.RatePerClass,
		RateDurationMinutes: req.RateDurationMinutes,
		Currency:            req.Currency,
		DriveUrl:            req.DriveUrl,
		Sex:                 sql.NullString{String: req.Sex, Valid: req.Sex != ""},
		Password:            string(hashedPassword),
		Status:              teacherStatus,
	})
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	insertedTeacher, err := dbRW.GetQueries().GetTeacherByEmail(r.Context(), req.Email)
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	if err := dbRW.GetQueries().InsertTeacherRole(r.Context(), queries.InsertTeacherRoleParams{
		TeacherID: insertedTeacher.ID,
		Role:      string(constants.TeacherRoleTeacher),
	}); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	if isSuperuser && securityQAFieldsEmpty(&req) {
		// optional on admin register
	} else {
		campaign := securityqa.CampaignTokenForPersist(r.Context(), dbRW)
		if err := securityqa.Persist(r.Context(), dbRW, insertedTeacher.ID, req.SecurityQuestion, req.SecurityAnswer, req.ConfirmSecurityAnswer, campaign); err != nil {
			sendErrorLog(w, err.Error())
			return
		}
	}

	if !isSuperuser {
		auth.RecordRegistration(clientIP(r))
	}

	rl.add(fmt.Sprintf("Successfully registered teacher: %s", req.Name))

	auditActor := auth.GetUser(r.Context())
	if auditActor.Name == "" {
		if loggedIn {
			auditActor = user
		} else {
			auditActor = auth.User{Name: req.Name}
		}
	}
	insertAuditLogAs(r.Context(), auditActor, "teachers", fmt.Sprintf("registered teacher '%s' (status %s)", req.Name, teacherStatus))
	if !isSuperuser {
		notifySuperuser(r.Context(), auditActor, notifications.KindTeacherRegistered,
			fmt.Sprintf("New teacher '%s' registered (status %s)", req.Name, teacherStatus), "")
	}

	if isSuperuser {
		if err := respondFormMutation(w, fmt.Sprintf("Teacher '%s' registered successfully", req.Name), "/teachers"); err != nil {
			sendErrorLog(w, err.Error())
			return
		}
		for _, log := range rl.messages {
			if _, err := fmt.Fprint(w, log+"\n"); err != nil {
				sendErrorLog(w, err.Error())
				return
			}
		}
		return
	}

	setSuccessFlash(w, "Registration successful. Please wait for admin approval before logging in.")
	HttpRedirect(w, r, "/auth/login")
}

func parseTeacherForm(r *http.Request, includePassword bool) (models.TeacherRegisterRequest, error) {
	ratePerClass, err := requireFloat64(r.FormValue("ratePerClass"))
	if err != nil {
		return models.TeacherRegisterRequest{}, err
	}
	rateDurationMinutes, err := parseRateDurationMinutes(r.FormValue("rateDurationMinutes"))
	if err != nil {
		return models.TeacherRegisterRequest{}, err
	}
	req := models.TeacherRegisterRequest{
		FirstName:           strings.TrimSpace(r.FormValue("firstName")),
		MiddleName:          strings.TrimSpace(r.FormValue("middleName")),
		LastName:            strings.TrimSpace(r.FormValue("lastName")),
		Birthdate:           r.FormValue("birthdate"),
		Address:             strings.TrimSpace(r.FormValue("address")),
		JoiningDate:         r.FormValue("joiningDate"),
		MobileNumber:        strings.TrimSpace(r.FormValue("mobileNumber")),
		Email:               utils.NormalizeEmail(r.FormValue("email")),
		Certifications:      r.FormValue("certifications"),
		AssignedColor:       r.FormValue("assignedColor"),
		RatePerClass:        ratePerClass,
		RateDurationMinutes: rateDurationMinutes,
		Currency:            r.FormValue("currency"),
		DriveUrl:            r.FormValue("driveUrl"),
		Sex:                 r.FormValue("sex"),
	}
	if includePassword {
		req.Password = r.FormValue("password")
		req.RetypePassword = r.FormValue("retypePassword")
	}
	req.SecurityQuestion = r.FormValue("securityQuestion")
	req.SecurityAnswer = r.FormValue("securityAnswer")
	req.ConfirmSecurityAnswer = r.FormValue("confirmSecurityAnswer")
	req.Name = utils.ComposePersonName(req.FirstName, req.MiddleName, req.LastName)
	return req, nil
}

func validateTeacherFields(req *models.TeacherRegisterRequest) error {
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.MiddleName = strings.TrimSpace(req.MiddleName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Name = utils.ComposePersonName(req.FirstName, req.MiddleName, req.LastName)

	if utils.IsBlank(req.FirstName) {
		return ErrFirstNameRequired
	}
	if utils.IsBlank(req.LastName) {
		return ErrLastNameRequired
	}
	if req.Name == "" {
		return ErrNameRequired
	}

	if req.Birthdate == "" {
		return ErrBirthdateRequired
	}

	if utils.IsBlank(req.Address) {
		return ErrAddressRequired
	}

	if utils.IsBlank(req.MobileNumber) {
		return ErrMobileNumberRequired
	}
	if !utils.ValidMobileNumber(req.MobileNumber) {
		return ErrInvalidMobileNumber
	}

	if req.Email == "" {
		return ErrEmailRequired
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		return ErrInvalidEmailAddress
	}

	if !constants.ValidCurrency(req.Currency) {
		return ErrInvalidCurrency
	}

	if req.RatePerClass < 0 {
		return ErrRatePerClassCannotBeNegative
	}
	if !constants.ValidRateDurationMinutes(int(req.RateDurationMinutes)) {
		return ErrInvalidRateDurationMinutes
	}

	if err := utils.ValidateDriveSpreadsheetURL(req.DriveUrl); err != nil {
		return err
	}

	if !constants.ValidSex(req.Sex) {
		return ErrInvalidSex
	}

	return nil
}

func validateTeacherRegisterRequest(req *models.TeacherRegisterRequest) error {
	if err := validateTeacherFields(req); err != nil {
		return err
	}

	if req.Password == "" {
		return ErrPasswordRequired
	}

	if !constants.ValidPassword(req.Password) {
		return ErrInvalidPassword
	}

	if req.Password != req.RetypePassword {
		return ErrPasswordsDoNotMatch
	}

	return nil
}

func handleTeacherApprove(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	if err := r.ParseForm(); err != nil {
		sendErrorLog(w, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	teacherID, err := requireInt64(r.FormValue("id"))
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	ctx := r.Context()
	existing, err := dbRO.GetQueries().GetTeacherFullByID(ctx, teacherID)
	if err != nil {
		sendErrorLog(w, MsgTeacherNotFound)
		return
	}
	if existing.Deleted != 0 {
		sendErrorLog(w, "Teacher is already deleted")
		return
	}
	if existing.Status != string(constants.TeacherStatusPending) {
		sendErrorLog(w, "Only pending teachers can be approved")
		return
	}

	if err := dbRW.GetQueries().ApproveTeacher(ctx, teacherID); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	insertAuditLogAs(ctx, auth.GetUser(ctx), "teachers", fmt.Sprintf("approved teacher '%s' (id %d)", utils.ComposePersonName(existing.FirstName, existing.MiddleName, existing.LastName), teacherID))
	notifyTeacher(ctx, teacherID, utils.ComposePersonName(existing.FirstName, existing.MiddleName, existing.LastName), auth.GetUser(ctx), notifications.KindTeacherApproved,
		"Your teacher account has been approved", "")
	setSuccessFlash(w, "Teacher approved successfully.")
	HttpRedirect(w, r, "/teachers")
}

func handleTeacherUnapprove(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	if err := r.ParseForm(); err != nil {
		sendErrorLog(w, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	teacherID, err := requireInt64(r.FormValue("id"))
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	ctx := r.Context()
	existing, err := dbRO.GetQueries().GetTeacherFullByID(ctx, teacherID)
	if err != nil {
		sendErrorLog(w, MsgTeacherNotFound)
		return
	}
	if existing.Deleted != 0 {
		sendErrorLog(w, "Teacher is already deleted")
		return
	}
	if existing.Status != string(constants.TeacherStatusApproved) {
		sendErrorLog(w, "Only approved teachers can be unapproved")
		return
	}

	if err := dbRW.GetQueries().UnapproveTeacher(ctx, teacherID); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	insertAuditLogAs(ctx, auth.GetUser(ctx), "teachers", fmt.Sprintf("unapproved teacher '%s' (id %d)", utils.ComposePersonName(existing.FirstName, existing.MiddleName, existing.LastName), teacherID))
	setSuccessFlash(w, "Teacher set to pending.")
	HttpRedirect(w, r, "/teachers")
}

func handleTeacherDelete(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	if err := r.ParseForm(); err != nil {
		sendErrorLog(w, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	teacherID, err := requireInt64(r.FormValue("id"))
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	ctx := r.Context()
	existing, err := dbRO.GetQueries().GetTeacherFullByID(ctx, teacherID)
	if err != nil {
		sendErrorLog(w, MsgTeacherNotFound)
		return
	}
	if existing.Deleted != 0 {
		sendErrorLog(w, "Teacher is already deleted")
		return
	}
	if existing.Status != string(constants.TeacherStatusPending) {
		sendErrorLog(w, "Only pending teachers can be deleted")
		return
	}

	if err := dbRW.GetQueries().SoftDeleteTeacher(ctx, teacherID); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	insertAuditLogAs(ctx, auth.GetUser(ctx), "teachers", fmt.Sprintf("deleted teacher '%s' (id %d)", utils.ComposePersonName(existing.FirstName, existing.MiddleName, existing.LastName), teacherID))
	setSuccessFlash(w, "Teacher deleted successfully.")
	HttpRedirect(w, r, "/teachers")
}

func sendErrorLog(w http.ResponseWriter, message string) {
	logs.Log().Error(message)
	w.WriteHeader(http.StatusBadRequest)
	if _, err := fmt.Fprint(w, message+"\n"); err != nil {
		logs.Log().Error("error response", zap.String("message", message), zap.Error(err))
		return
	}
}

func handleGetTeachers(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	teachers, err := dbRO.GetQueries().GetApprovedTeachers(r.Context())
	if err != nil {
		HttpError(w, MsgFailedToFetchTeachers, http.StatusInternalServerError)
		return
	}

	var teacherResponses []models.TeacherAPIResponse
	for _, t := range teachers {
		template := ""
		if t.Template.Valid {
			template = t.Template.String
		}
		duration := t.RateDurationMinutes
		if duration <= 0 {
			duration = int64(constants.DefaultRateDurationMinutes)
		}
		teacherResponses = append(teacherResponses, models.TeacherAPIResponse{
			ID:                  t.ID,
			Name:                utils.ComposePersonName(t.FirstName, t.MiddleName, t.LastName),
			DriveUrl:            t.DriveUrl,
			RatePerClass:        t.RatePerClass,
			RateDurationMinutes: duration,
			Template:            template,
		})
	}
	if err := frontend.TeacherOptions(teacherResponses, r.URL.Query().Get("selected")).Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

type approvedTeacherSearchRow struct {
	ID           int64
	FirstName    string
	MiddleName   string
	LastName     string
	DriveUrl     string
	RatePerClass float64
	Template     sql.NullString
}

func searchApprovedTeachersByName(ctx context.Context, q string) ([]approvedTeacherSearchRow, error) {
	searchQ := sql.NullString{String: q, Valid: true}
	rows, err := dbRO.GetQueries().SearchApprovedTeachersByName(ctx, queries.SearchApprovedTeachersByNameParams{
		Column1: searchQ,
		Column2: searchQ,
		Column3: searchQ,
	})
	if err != nil {
		return nil, err
	}
	if len(rows) > 0 {
		return mapApprovedTeacherSearchRows(rows), nil
	}

	parts := strings.Fields(q)
	if len(parts) < 2 {
		return nil, nil
	}

	firstQ := sql.NullString{String: parts[0], Valid: true}
	lastQ := sql.NullString{String: parts[len(parts)-1], Valid: true}
	fallback, err := dbRO.GetQueries().SearchApprovedTeachersByFirstAndLast(ctx, queries.SearchApprovedTeachersByFirstAndLastParams{
		Column1: firstQ,
		Column2: lastQ,
	})
	if err != nil {
		return nil, err
	}
	return mapApprovedTeacherFirstLastRows(fallback), nil
}

func mapApprovedTeacherSearchRows(rows []queries.SearchApprovedTeachersByNameRow) []approvedTeacherSearchRow {
	out := make([]approvedTeacherSearchRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, approvedTeacherSearchRow{
			ID:           row.ID,
			FirstName:    row.FirstName,
			MiddleName:   row.MiddleName,
			LastName:     row.LastName,
			DriveUrl:     row.DriveUrl,
			RatePerClass: row.RatePerClass,
			Template:     row.Template,
		})
	}
	return out
}

func mapApprovedTeacherFirstLastRows(rows []queries.SearchApprovedTeachersByFirstAndLastRow) []approvedTeacherSearchRow {
	out := make([]approvedTeacherSearchRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, approvedTeacherSearchRow{
			ID:           row.ID,
			FirstName:    row.FirstName,
			MiddleName:   row.MiddleName,
			LastName:     row.LastName,
			DriveUrl:     row.DriveUrl,
			RatePerClass: row.RatePerClass,
			Template:     row.Template,
		})
	}
	return out
}

func handleSearchTeachers(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("teacherQ"))
	if q == "" {
		q = strings.TrimSpace(r.URL.Query().Get("q"))
	}
	hiddenID := strings.TrimSpace(r.URL.Query().Get("hiddenId"))
	inputID := strings.TrimSpace(r.URL.Query().Get("inputId"))
	resultsID := strings.TrimSpace(r.URL.Query().Get("resultsId"))

	writeHTML(w)
	if q == "" {
		frontend.TeacherSearchResults(nil, hiddenID, inputID, resultsID).Render(r.Context(), w)
		return
	}

	teachers, err := searchApprovedTeachersByName(r.Context(), q)
	if err != nil {
		HttpError(w, MsgFailedToSearchTeachers, http.StatusInternalServerError)
		return
	}

	var teacherResponses []models.TeacherAPIResponse
	for _, t := range teachers {
		template := ""
		if t.Template.Valid {
			template = t.Template.String
		}
		teacherResponses = append(teacherResponses, models.TeacherAPIResponse{
			ID:                  t.ID,
			Name:                utils.ComposePersonName(t.FirstName, t.MiddleName, t.LastName),
			DriveUrl:            t.DriveUrl,
			RatePerClass:        t.RatePerClass,
			RateDurationMinutes: int64(constants.DefaultRateDurationMinutes),
			Template:            template,
		})
	}

	if err := frontend.TeacherSearchResults(teacherResponses, hiddenID, inputID, resultsID).Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleLanding(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	if err := frontend.Landing().Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Handle Login]"
	if user, loggedIn := auth.UserFromRequest(r, conf.Conf()); loggedIn {
		if auth.SessionUserValid(r.Context(), dbRO.GetQueries(), user) {
			HttpRedirect(w, r, "/dashboard")
			return
		}
		auth.ClearSession(w)
	}

	if r.Method == http.MethodGet {
		successMsg := readFlashCookie(w, r, cookieSuccessFlash)
		if err := frontend.Login(successMsg).Render(r.Context(), w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	ip := clientIP(r)
	if loginRateLimitEnabled() && !auth.LoginAllowed(ip) {
		fmt.Fprint(w, MsgTooManyLoginAttempts)
		return
	}

	if err := r.ParseForm(); err != nil {
		logs.Log().Error(logtag, zap.Error(err))
		http.Error(w, "Invalid form submission", http.StatusBadRequest)
		return
	}

	email := utils.NormalizeEmail(r.FormValue("email"))
	password := r.FormValue("password")
	if email == "" || password == "" {
		auth.RecordLoginFailure(ip)
		fmt.Fprint(w, MsgInvalidEmailOrPassword)
		return
	}

	user, err := auth.Login(w, r, conf.Conf(), dbRO.GetQueries(), email, password)
	if err != nil {
		auth.RecordLoginFailure(ip)
		if errors.Is(err, auth.ErrTeacherPendingApproval) {
			fmt.Fprint(w, err.Error())
			return
		}
		fmt.Fprint(w, MsgInvalidEmailOrPassword)
		return
	}
	auth.ResetLoginFailures(ip)

	switch user.Role {
	case auth.RoleSuperuser, auth.RoleAdmin, auth.RoleTeacher, auth.RoleTester:
		insertAuditLogAs(r.Context(), user, "auth", fmt.Sprintf("logged in (%s)", user.Email))
	}

	if ua := r.UserAgent(); ua != "" && (auth.IsTeacherScoped(user.Role) || user.Role == auth.RoleAdmin) && user.ID != 0 {
		useragentID := getOrCreateUserAgentID(r.Context(), dbRW, ua)
		if _, err := dbRW.GetQueries().CreateAccess(r.Context(), queries.CreateAccessParams{
			TeacherID:   user.ID,
			UseragentID: useragentID,
		}); err != nil {
			logs.Log().Warn(logtag, zap.Error(err))
		}
	}

	HttpRedirect(w, r, "/dashboard")
}

const passwordResetTokenTTL = 30 * time.Minute

func insertPasswordResetEvent(ctx context.Context, email, ip, status, event string, teacherID sql.NullInt64, token sql.NullString, expires sql.NullString) error {
	return dbRW.GetQueries().InsertPasswordResetEvent(ctx, queries.InsertPasswordResetEventParams{
		Email:      email,
		IpAddress:  ip,
		TeacherID:  teacherID,
		ResetToken: token,
		Status:     status,
		Event:      event,
		ExpiresAt:  expires,
	})
}

func passwordResetTokenValid(ctx context.Context, token string) (queries.TblPasswordResetEvent, error) {
	tokenNull := sql.NullString{String: token, Valid: token != ""}
	if token == "" {
		return queries.TblPasswordResetEvent{}, ErrMissingToken
	}

	completed, err := dbRO.GetQueries().HasCompletedPasswordResetForToken(ctx, tokenNull)
	if err != nil {
		return queries.TblPasswordResetEvent{}, err
	}
	if completed > 0 {
		return queries.TblPasswordResetEvent{}, ErrTokenAlreadyUsed
	}

	row, err := dbRO.GetQueries().GetPasswordResetByToken(ctx, tokenNull)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return queries.TblPasswordResetEvent{}, ErrInvalidToken
		}
		return queries.TblPasswordResetEvent{}, err
	}

	if !row.ExpiresAt.Valid {
		return queries.TblPasswordResetEvent{}, ErrTokenExpired
	}
	expires, err := time.Parse("2006-01-02 15:04:05", row.ExpiresAt.String)
	if err != nil {
		return queries.TblPasswordResetEvent{}, ErrTokenExpired
	}
	if time.Now().After(expires) {
		_ = insertPasswordResetEvent(ctx, row.Email, row.IpAddress, "failed", "token_expired", row.TeacherID, tokenNull, row.ExpiresAt)
		return queries.TblPasswordResetEvent{}, ErrTokenExpired
	}

	return row, nil
}

func handleForgotPassword(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Handle Forgot Password]"
	ctx := r.Context()

	if user, loggedIn := auth.UserFromRequest(r, conf.Conf()); loggedIn {
		if auth.SessionUserValid(ctx, dbRO.GetQueries(), user) {
			HttpRedirect(w, r, "/dashboard")
			return
		}
		auth.ClearSession(w)
	}

	if r.Method == http.MethodGet {
		successMsg := readFlashCookie(w, r, cookieSuccessFlash)
		if err := frontend.ForgotPassword(successMsg).Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	ip := clientIP(r)
	if err := r.ParseForm(); err != nil {
		logs.Log().Error(logtag, zap.Error(err))
		http.Error(w, "Invalid form submission", http.StatusBadRequest)
		return
	}

	email := utils.NormalizeEmail(r.FormValue("email"))
	if email == "" {
		if err := frontend.ForgotPasswordError("Email is required").Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if _, err := mail.ParseAddress(email); err != nil {
		if err := frontend.ForgotPasswordError("Invalid email address").Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if !auth.ResetRequestAllowed(ip) {
		if err := insertPasswordResetEvent(ctx, email, ip, "blocked", "ip_rate_limited", sql.NullInt64{}, sql.NullString{}, sql.NullString{}); err != nil {
			logs.Log().Error(logtag, zap.Error(err))
		}
		if err := frontend.ForgotPasswordError("Too many attempts. Please try again in 30 minutes.").Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	auth.RecordResetRequest(ip)

	if err := insertPasswordResetEvent(ctx, email, ip, "requested", "request_submitted", sql.NullInt64{}, sql.NullString{}, sql.NullString{}); err != nil {
		logs.Log().Error(logtag, zap.Error(err))
	}

	teacher, err := dbRO.GetQueries().GetTeacherByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			if err := insertPasswordResetEvent(ctx, email, ip, "requested", "email_not_found", sql.NullInt64{}, sql.NullString{}, sql.NullString{}); err != nil {
				logs.Log().Error(logtag, zap.Error(err))
			}
			if err := frontend.ForgotPasswordSuccess().Render(ctx, w); err != nil {
				HttpError(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
		logs.Log().Error(logtag, zap.Error(err))
		HttpError(w, MsgSomethingWrong, http.StatusInternalServerError)
		return
	}

	if teacher.Status != "approved" {
		if err := insertPasswordResetEvent(ctx, email, ip, "requested", "teacher_pending", sql.NullInt64{Int64: teacher.ID, Valid: true}, sql.NullString{}, sql.NullString{}); err != nil {
			logs.Log().Error(logtag, zap.Error(err))
		}
		if err := frontend.ForgotPasswordSuccess().Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	sq, err := dbRO.GetQueries().GetTeacherSecurityQAByEmail(ctx, email)
	if err != nil {
		logs.Log().Error(logtag, zap.Error(err))
		HttpError(w, MsgSomethingWrong, http.StatusInternalServerError)
		return
	}

	if !securityqa.Configured(sq.SecurityQuestion, sq.SecurityAnswerHash) {
		if err := insertPasswordResetEvent(ctx, email, ip, "requested", "security_qa_not_configured", sql.NullInt64{Int64: teacher.ID, Valid: true}, sql.NullString{}, sql.NullString{}); err != nil {
			logs.Log().Error(logtag, zap.Error(err))
		}
		if err := frontend.ForgotPasswordError(msgForgotPasswordNoSecurityQA).Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if err := frontend.ForgotPasswordSecurityChallenge(email, sq.SecurityQuestion).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleResetPassword(w http.ResponseWriter, r *http.Request) {
	const logtag = "[Handle Reset Password]"
	ctx := r.Context()

	if user, loggedIn := auth.UserFromRequest(r, conf.Conf()); loggedIn {
		if auth.SessionUserValid(ctx, dbRO.GetQueries(), user) {
			HttpRedirect(w, r, "/dashboard")
			return
		}
		auth.ClearSession(w)
	}

	if r.Method == http.MethodGet {
		token := r.URL.Query().Get("token")
		row, err := passwordResetTokenValid(ctx, token)
		if err != nil {
			setSuccessFlash(w, "Password reset sent")
			http.Redirect(w, r, utils.URL("/auth/forgot-password"), http.StatusFound)
			return
		}
		if row.TeacherID.Valid {
			ok, checkErr := teacherSecurityQAConfigured(ctx, row.TeacherID.Int64)
			if checkErr != nil || !ok {
				setErrorFlash(w, msgForgotPasswordNoSecurityQA)
				HttpRedirect(w, r, "/auth/forgot-password")
				return
			}
		}
		if err := frontend.ResetPassword(row.Email, token).Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	if err := r.ParseForm(); err != nil {
		logs.Log().Error(logtag, zap.Error(err))
		http.Error(w, "Invalid form submission", http.StatusBadRequest)
		return
	}

	token := r.FormValue("token")
	email := utils.NormalizeEmail(r.FormValue("email"))
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirmPassword")

	row, err := passwordResetTokenValid(ctx, token)
	if err != nil {
		fmt.Fprint(w, MsgInvalidOrExpiredResetLink)
		return
	}
	if row.Email != email {
		fmt.Fprint(w, MsgInvalidOrExpiredResetLink)
		return
	}
	if !row.TeacherID.Valid {
		fmt.Fprint(w, MsgInvalidOrExpiredResetLink)
		return
	}

	ok, checkErr := teacherSecurityQAConfigured(ctx, row.TeacherID.Int64)
	if checkErr != nil || !ok {
		fmt.Fprint(w, msgForgotPasswordNoSecurityQA)
		return
	}

	if password == "" {
		fmt.Fprint(w, "Password is required")
		return
	}
	if !constants.ValidPassword(password) {
		fmt.Fprint(w, "Password must be 8-32 characters with uppercase, lowercase, number, and symbol (!@#$%^&*?)")
		return
	}
	if password != confirmPassword {
		fmt.Fprint(w, "Passwords do not match")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		logs.Log().Error(logtag, zap.Error(err))
		fmt.Fprint(w, MsgSomethingWrong)
		return
	}

	if err := dbRW.GetQueries().UpdateTeacherPassword(ctx, queries.UpdateTeacherPasswordParams{
		Password: string(hashedPassword),
		ID:       row.TeacherID.Int64,
	}); err != nil {
		logs.Log().Error(logtag, zap.Error(err))
		fmt.Fprint(w, MsgSomethingWrong)
		return
	}

	tokenNull := sql.NullString{String: token, Valid: true}
	if err := insertPasswordResetEvent(ctx, email, row.IpAddress, "completed", "password_updated", row.TeacherID, tokenNull, row.ExpiresAt); err != nil {
		logs.Log().Error(logtag, zap.Error(err))
	}

	resetActor := auth.User{ID: row.TeacherID.Int64}
	if teacher, err := dbRO.GetQueries().GetTeacherFullByID(ctx, row.TeacherID.Int64); err == nil {
		resetActor.Name = utils.ComposePersonName(teacher.FirstName, teacher.MiddleName, teacher.LastName)
	}
	insertAuditLogAs(ctx, resetActor, "auth", fmt.Sprintf("completed password reset for '%s'", email))

	setSuccessFlash(w, "Password reset successfully. Please log in.")
	HttpRedirect(w, r, "/auth/login")
}

func handleGetRole(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	ctx := r.Context()
	greetings := "Welcome!"
	role := auth.GetRole(ctx)
	switch role {
	case auth.RoleSuperuser:
		greetings = "Welcome, superuser!"
	case auth.RoleAdmin:
		user := auth.GetUser(ctx)
		greetings = fmt.Sprintf("Welcome, admin %s!", user.Name)
	case auth.RoleTeacher:
		user := auth.GetUser(ctx)
		greetings = fmt.Sprintf("Welcome, teacher %s!", user.Name)
	case auth.RoleTester:
		user := auth.GetUser(ctx)
		greetings = fmt.Sprintf("Welcome, tester %s!", user.Name)
	}

	if _, err := fmt.Fprint(w, greetings); err != nil {
		logs.Log().Error("handle get role", zap.Error(err))
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleSearchStudents(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	q := firstQueryParam(r, "studentQ", "q")
	writeHTML(w)
	if q == "" {
		frontend.StudentSearchResults(nil).Render(r.Context(), w)
		return
	}

	students, err := dbRO.GetQueries().SearchStudentsByName(r.Context(), studentSearchParams(q))
	if err != nil {
		HttpError(w, MsgFailedToSearchStudents, http.StatusInternalServerError)
		return
	}

	var studentResponses []models.StudentAPIResponse
	for _, s := range students {
		studentResponses = append(studentResponses, models.StudentAPIResponse{
			ID:           s.ID,
			Name:         studentDisplayName(s.Name, s.StudentNumber, sql.NullString{}),
			Currency:     s.Currency,
			RatePerClass: s.RatePerClass,
		})
	}

	if err := frontend.StudentSearchResults(studentResponses).Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleGetStudents(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	ctx := r.Context()
	teacherIDStr := r.URL.Query().Get("teacher")
	if teacherIDStr == "" {
		teacherIDStr = r.URL.Query().Get("teacherId")
	}

	var studentResponses []models.StudentAPIResponse
	if teacherIDStr != "" {
		teacherID, parseErr := strconv.ParseInt(teacherIDStr, 10, 64)
		if parseErr != nil || teacherID <= 0 {
			HttpError(w, "Invalid teacher ID", http.StatusBadRequest)
			return
		}
		role := auth.GetRole(ctx)
		if role == auth.RoleTeacher {
			user := auth.GetUser(ctx)
			if teacherID != user.ID {
				HttpError(w, MsgForbidden, http.StatusForbidden)
				return
			}
		}
		students, err := dbRO.GetQueries().GetStudentsByTeacherID(ctx, teacherID)
		if err != nil {
			HttpError(w, MsgFailedToFetchStudents, http.StatusInternalServerError)
			return
		}
		for _, s := range students {
			studentResponses = append(studentResponses, models.StudentAPIResponse{
				ID:           s.ID,
				Name:         studentDisplayName(s.Name, s.StudentNumber, sql.NullString{}),
				Currency:     s.Currency,
				RatePerClass: s.RatePerClass,
			})
		}
	} else {
		students, err := dbRO.GetQueries().GetActiveStudents(ctx)
		if err != nil {
			HttpError(w, MsgFailedToFetchStudents, http.StatusInternalServerError)
			return
		}
		for _, s := range students {
			studentResponses = append(studentResponses, models.StudentAPIResponse{
				ID:           s.ID,
				Name:         studentDisplayName(s.Name, s.StudentNumber, sql.NullString{}),
				Currency:     s.Currency,
				RatePerClass: s.RatePerClass,
			})
		}
	}

	writeHTML(w)

	selectedID := r.URL.Query().Get("selected")
	studentResponses = appendSelectedStudentIfMissing(ctx, studentResponses, selectedID)

	if err := frontend.StudentOptions(studentResponses, selectedID).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func handleGetMyStudents(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	user := auth.GetUser(r.Context())
	if user.ID == 0 {
		HttpError(w, MsgUnauthorized, http.StatusUnauthorized)
		return
	}

	students, err := dbRO.GetQueries().GetStudentsByTeacherID(r.Context(), user.ID)
	if err != nil {
		HttpError(w, MsgFailedToFetchStudents, http.StatusInternalServerError)
		return
	}

	var studentResponses []models.StudentAPIResponse
	for _, s := range students {
		studentResponses = append(studentResponses, models.StudentAPIResponse{
			ID:           s.ID,
			Name:         studentDisplayName(s.Name, s.StudentNumber, sql.NullString{}),
			Currency:     s.Currency,
			RatePerClass: s.RatePerClass,
		})
	}

	selectedID := r.URL.Query().Get("selected")
	studentResponses = appendSelectedStudentIfMissing(r.Context(), studentResponses, selectedID)

	if err := frontend.StudentOptions(studentResponses, selectedID).Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
