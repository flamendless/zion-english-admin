package frontend

import (
	"strings"
	"unicode"

	"zion-english/internal/auth"
)

type NavItemActionKind string

const (
	NavItemActionLink          NavItemActionKind = ""
	NavItemActionRecordClasses NavItemActionKind = "record-classes"
)

type NavItem struct {
	Path          string
	LinkID        string
	Title         string
	Description   string
	Icon          NavIconKind
	Action        NavItemActionKind
	FeatureCard   bool
	AdminOnlyCard bool
}

type NavBarEntryKind string

const (
	NavBarEntryLink  NavBarEntryKind = "link"
	NavBarEntryGroup NavBarEntryKind = "group"
)

type NavBarEntry struct {
	Kind  NavBarEntryKind
	Item  NavItem
	Group NavGroup
}

type NavGroup struct {
	ID                string
	Label             string
	Description       string
	Icon              NavIconKind
	FeatureCard       bool
	AdminOnlyCard     bool
	SuperuserOnlyCard bool
	Items             []NavItem
}

func NavGroupDashboardSearchHaystack(group NavGroup) string {
	var parts []string
	parts = append(parts, group.Label, group.Description)
	for _, item := range group.Items {
		parts = append(parts, item.Title, item.Description)
	}
	var b strings.Builder
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(part)
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		return unicode.ToLower(r)
	}, b.String())
}

type navItemDef struct {
	Path          string
	LinkID        string
	Title         string
	TeacherTitle  string
	Description   string
	TeacherDesc   string
	FeatureCard   bool
	AdminOnlyCard bool
	HideFromNav   bool
}

type navGroupDef struct {
	ID                string
	Label             string
	Description       string
	TeacherDesc       string
	FeatureCard       bool
	AdminOnlyCard     bool
	SuperuserOnlyCard bool
	Paths             []string
}

type navLayoutEntry struct {
	LinkPath string
	GroupID  string
}

var dashboardNavItem = NavItem{
	Path:        "/dashboard",
	LinkID:      "dashboardLink",
	Title:       "Dashboard",
	Description: "Overview and quick actions",
	Icon:        NavIconDefault,
}

var navItemDefs = []navItemDef{
	{Path: "/hub", LinkID: "hubLink", Title: "My Hub", TeacherTitle: "My Hub", Description: "Students, classes, payments, and resources in one place", TeacherDesc: "Students, classes, payments, and resources in one place", FeatureCard: true},
	{Path: "/profile", LinkID: "profileLink", Title: "My Profile", Description: "View account info and update settings"},
	{Path: "/learning-materials", LinkID: "learningMaterialsLink", Title: "Learning Library", Description: "Browse and share teaching materials and resources", FeatureCard: true},
	{Path: "/training-materials", LinkID: "trainingMaterialsLink", Title: "Training Materials", Description: "Watch admin-curated training videos and track your progress", FeatureCard: true},
	{Path: "/documents", LinkID: "documentsLink", Title: "Documents", TeacherTitle: "My Documents", Description: "Review teacher uploads and ID documents", TeacherDesc: "View your uploaded profile photos and ID documents"},
	{Path: "/leave-requests", LinkID: "leaveRequestsLink", Title: "Time-offs", Description: "Review submitted teacher time-off requests", TeacherTitle: "Time-off Requests", TeacherDesc: "Submit and track your time-off requests", FeatureCard: true},
	{Path: "/intro-videos", LinkID: "introVideosLink", Title: "Intro Videos", TeacherTitle: "My Intro Video", Description: "Review teacher introduction video submissions", TeacherDesc: "View your submitted introduction video"},
	{Path: "/guides", LinkID: "guidesLink", Title: "Guides", Description: "Step-by-step help for using the admin tool"},
	{Path: "/teachers", LinkID: "teachersLink", Title: "Teachers", Description: "View and manage teachers", AdminOnlyCard: true},
	{Path: "/students", LinkID: "studentsLink", Title: "Students", Description: "View and manage students", AdminOnlyCard: true},
	{Path: "/classes", LinkID: "classesLink", Title: "Classes", TeacherTitle: "My Classes", Description: "View and record classes", TeacherDesc: "View and record your classes", HideFromNav: true},
	{Path: "/schedule", LinkID: "scheduleLink", Title: "Class Schedule", Description: "View and plan upcoming classes", FeatureCard: true, HideFromNav: true},
	{Path: "/schedule/series", LinkID: "scheduleSeriesLink", Title: "Repeating Scheduled Classes", Description: "View and manage linked class series", FeatureCard: true, HideFromNav: true},
	{Path: "/my-students", LinkID: "myStudentsLink", Title: "My Students", Description: "View your assigned students"},
	{Path: "/reports", LinkID: "reportsLink", Title: "Reports", Description: "View teacher payroll reports by cutoff period", AdminOnlyCard: true},
	{Path: "/reports/history", LinkID: "reportsHistoryLink", Title: "Reports History", Description: "Browse cached teacher payroll report generations", AdminOnlyCard: true},
	{Path: "/analytics", LinkID: "analyticsLink", Title: "Analytics", TeacherTitle: "My Analytics", Description: "Attendance, utilization, and student retention insights", TeacherDesc: "View attendance and utilization for your classes"},
	{Path: "/my-earnings", LinkID: "myEarningsLink", Title: "My Earnings", Description: "Payroll cutoff earnings history for your conducted classes", FeatureCard: true},
	{Path: "/teachers-earnings", LinkID: "teachersEarningsLink", Title: "Teachers Earnings", Description: "View payroll cutoff earnings history for any teacher", AdminOnlyCard: true},
	{Path: "/payments", LinkID: "paymentsLink", Title: "Payments", TeacherTitle: "My Payment History", Description: "View teacher payment records and receipt status", TeacherDesc: "View your payment records and receipt status", AdminOnlyCard: true},
	{Path: "/student-relationships", LinkID: "studentRelationshipsLink", Title: "Students Relationship Diagram", Description: "Visual family groupings and linked student relationships", AdminOnlyCard: true},
	{Path: "/affiliate-ads/reports", LinkID: "affiliateAdsReportsLink", Title: "Ads/Affiliates", Description: "Affiliate link click totals and ad placement summaries", AdminOnlyCard: true},
	{Path: "/meeting-link-tracking", LinkID: "meetingLinkTrackingLink", Title: "Meeting link tracking", Description: "Zoom and Google Calendar link clicks and opens per teacher", AdminOnlyCard: true},
	{Path: "/teacher-activity", LinkID: "teacherActivityLink", Title: "Teacher activity", Description: "Teacher engagement metrics: page views and UI clicks, separate from audit logs", AdminOnlyCard: true},
	{Path: "/process", LinkID: "processLink", Title: "Process", Description: "Process CSV files from Google Drive", AdminOnlyCard: true, HideFromNav: true},
	{Path: "/parent-payment-ocr", LinkID: "parentPaymentOcrLink", Title: "Parent payment OCR", Description: "Test Tesseract scan and parsing on payment screenshots", AdminOnlyCard: true},
	{Path: "/feature-flags", LinkID: "featureFlagsLink", Title: "Feature Flags", Description: "Toggle integration connection availability", AdminOnlyCard: true},
	{Path: "/accesses", LinkID: "accessesLink", Title: "Accesses", Description: "Reference matrix for who sees each portal module in nav and dashboard", AdminOnlyCard: true},
	{Path: "/settings", LinkID: "settingsLink", Title: "Settings", Description: "View runtime configuration and server settings", AdminOnlyCard: true},
	{Path: "/sql-console", LinkID: "sqlConsoleLink", Title: "SQL Console", Description: "Run read-only SELECT queries with saved queries and history", AdminOnlyCard: true},
	{Path: "/meta", LinkID: "metaLink", Title: "Meta", Description: "Manage HTML head meta tags for site verification and integrations", AdminOnlyCard: true},
	{Path: "/affiliates", LinkID: "affiliatesLink", Title: "Affiliates", Description: "Manage Shopee affiliate product links and previews", AdminOnlyCard: true},
	{Path: "/ads", LinkID: "adsLink", Title: "Ads", Description: "Configure affiliate ad placements across portal pages", AdminOnlyCard: true},
	{Path: "/plans", LinkID: "plansLink", Title: "Plans", Description: "Grant Teacher Pro and view plan transaction history", AdminOnlyCard: true},
	{Path: "/exports", LinkID: "exportsLink", Title: "My data export", Description: "Export your classes, students, and schedule for personal use", TeacherTitle: "My data export", TeacherDesc: "Export your classes, students, and schedule for personal use", FeatureCard: true},
	{Path: "/logs", LinkID: "logsLink", Title: "Audit Logs", TeacherTitle: "My Activity", Description: "View system audit logs", TeacherDesc: "View your recent actions"},
	{Path: "/upload-logs", LinkID: "uploadLogsLink", Title: "Upload Logs", TeacherTitle: "My Upload Logs", Description: "Teacher file upload activity", TeacherDesc: "View success and failure for your file uploads", AdminOnlyCard: true},
	{Path: "/announcements", LinkID: "announcementsLink", Title: "Announcements", Description: "Create and manage system-wide banners", AdminOnlyCard: true},
	{Path: "/payroll", LinkID: "payrollLink", Title: "Payroll", Description: "Run payroll sessions and track teacher cutoff progress", AdminOnlyCard: true},
}

var navGroupDefs = []navGroupDef{
	{ID: "classes", Label: "Classes", Description: "View classes, schedules, and repeating series", TeacherDesc: "View and record classes, schedules, and repeating series", FeatureCard: true, Paths: []string{"/classes", "/schedule", "/schedule/series"}},
	{ID: "people", Label: "People", Description: "Manage teachers and students", AdminOnlyCard: true, Paths: []string{"/teachers", "/students"}},
	{ID: "resources", Label: "Resources", Description: "Guides, documents, learning materials, and training videos", TeacherDesc: "Guides, your documents, learning materials, and training videos", FeatureCard: true, Paths: []string{"/guides", "/documents", "/intro-videos", "/learning-materials", "/training-materials"}},
	{ID: "insights", Label: "Insights", Description: "Payroll reports and analytics", AdminOnlyCard: true, Paths: []string{"/reports", "/reports/history", "/analytics", "/my-earnings", "/payments", "/student-relationships"}},
	{ID: "admin", Label: "Admin", Description: "Parent payment OCR, teachers earnings, payroll, announcements, and time-offs", AdminOnlyCard: true, Paths: []string{"/parent-payment-ocr", "/teachers-earnings", "/payroll", "/announcements", "/leave-requests"}},
	{ID: "logs", Label: "Logs", Description: "Audit logs and teacher upload activity", AdminOnlyCard: true, Paths: []string{"/logs", "/upload-logs"}},
	{ID: "superuser", Label: "Superuser", Description: "Feature flags, settings, affiliates, ads, meta tags, SQL console, and related tools", SuperuserOnlyCard: true, Paths: []string{"/feature-flags", "/accesses", "/meta", "/affiliates", "/ads", "/plans", "/settings", "/sql-console", "/affiliate-ads/reports", "/meeting-link-tracking", "/teacher-activity"}},
}

var adminNavLayout = []navLayoutEntry{
	{LinkPath: "/dashboard"},
	{LinkPath: "/profile"},
	{GroupID: "resources"},
	{GroupID: "people"},
	{GroupID: "classes"},
	{GroupID: "insights"},
	{GroupID: "admin"},
	{GroupID: "logs"},
	{GroupID: "superuser"},
}

var teacherNavLayout = []navLayoutEntry{
	{LinkPath: "/dashboard"},
	{LinkPath: "/hub"},
	{LinkPath: "/profile"},
	{GroupID: "resources"},
	{LinkPath: "/my-students"},
	{GroupID: "classes"},
	{LinkPath: "/leave-requests"},
	{LinkPath: "/analytics"},
	{LinkPath: "/my-earnings"},
	{LinkPath: "/exports"},
	{LinkPath: "/payments"},
	{LinkPath: "/logs"},
	{LinkPath: "/upload-logs"},
}

var testerNavLayout = []navLayoutEntry{
	{LinkPath: "/dashboard"},
	{LinkPath: "/profile"},
	{GroupID: "classes"},
}

var groupedNavPaths = buildGroupedNavPaths()

func NavItems(role auth.Role) []NavItem {
	return navItemsForRole(role, false)
}

func NavBarItems(role auth.Role) []NavItem {
	return navItemsForRole(role, true)
}

func NavBarEntries(role auth.Role) []NavBarEntry {
	return navEntriesFromLayout(role, false)
}

func DashboardQuickActionEntries(role auth.Role) []NavBarEntry {
	return navEntriesFromLayout(role, true)
}

func navEntriesFromLayout(role auth.Role, skipDashboard bool) []NavBarEntry {
	layout := navLayoutForRole(role)
	var entries []NavBarEntry
	for _, layoutEntry := range layout {
		if layoutEntry.LinkPath != "" {
			if skipDashboard && layoutEntry.LinkPath == "/dashboard" {
				continue
			}
			item := navItemForPath(role, layoutEntry.LinkPath)
			if item == nil {
				continue
			}
			entries = append(entries, NavBarEntry{
				Kind: NavBarEntryLink,
				Item: *item,
			})
			continue
		}
		group := navGroupForRole(role, layoutEntry.GroupID)
		if group == nil || len(group.Items) < 2 {
			continue
		}
		entries = append(entries, NavBarEntry{
			Kind:  NavBarEntryGroup,
			Group: *group,
		})
	}
	return entries
}

func NavGroups(role auth.Role) []NavGroup {
	layout := navLayoutForRole(role)
	seen := make(map[string]bool)
	var groups []NavGroup
	for _, layoutEntry := range layout {
		if layoutEntry.GroupID == "" || seen[layoutEntry.GroupID] {
			continue
		}
		group := navGroupForRole(role, layoutEntry.GroupID)
		if group == nil || len(group.Items) < 2 {
			continue
		}
		seen[layoutEntry.GroupID] = true
		groups = append(groups, *group)
	}
	return groups
}

func DashboardStandaloneItems(role auth.Role) []NavItem {
	var items []NavItem
	for _, def := range navItemDefs {
		if groupedNavPaths[def.Path] {
			continue
		}
		if !IsNavAccessible(role, def.Path) {
			continue
		}
		items = append(items, navItemFromDef(role, def))
	}
	return items
}

func DashboardExtraItems(role auth.Role) []NavItem {
	var items []NavItem
	items = append(items, NavItem{
		Path:        "/changelogs",
		LinkID:      "changelogsLink",
		Title:       "Changelogs",
		Description: "See what's new in the admin tool",
		Icon:        NavIconForPath("/changelogs"),
	})
	return items
}

func navItemsForRole(role auth.Role, navbarOnly bool) []NavItem {
	var items []NavItem
	for _, def := range navItemDefs {
		if navbarOnly && def.HideFromNav {
			continue
		}
		if !IsNavAccessible(role, def.Path) {
			continue
		}
		items = append(items, navItemFromDef(role, def))
	}
	return items
}

func navLayoutForRole(role auth.Role) []navLayoutEntry {
	if auth.HasAdminAccess(role) {
		return adminNavLayout
	}
	if role == auth.RoleTester {
		return testerNavLayout
	}
	return teacherNavLayout
}

func navGroupForRole(role auth.Role, groupID string) *NavGroup {
	for _, def := range navGroupDefs {
		if def.ID != groupID {
			continue
		}
		var items []NavItem
		if def.ID == "classes" {
			items = append(items, recordClassesNavItem())
		}
		for _, path := range def.Paths {
			item := navItemForPath(role, path)
			if item == nil {
				continue
			}
			items = append(items, *item)
		}
		if len(items) == 0 {
			return nil
		}
		desc := def.Description
		if auth.IsTeacherScoped(role) && def.TeacherDesc != "" {
			desc = def.TeacherDesc
		}
		return &NavGroup{
			ID:                def.ID,
			Label:             def.Label,
			Description:       desc,
			Icon:              NavIconForGroupID(def.ID),
			FeatureCard:       def.FeatureCard,
			AdminOnlyCard:     def.AdminOnlyCard,
			SuperuserOnlyCard: def.SuperuserOnlyCard,
			Items:             items,
		}
	}
	return nil
}

func navItemForPath(role auth.Role, path string) *NavItem {
	if path == "/dashboard" {
		if !IsNavAccessible(role, "/dashboard") {
			return nil
		}
		return &dashboardNavItem
	}
	for _, def := range navItemDefs {
		if def.Path != path {
			continue
		}
		if !IsNavAccessible(role, def.Path) {
			return nil
		}
		item := navItemFromDef(role, def)
		return &item
	}
	return nil
}

func recordClassesNavItem() NavItem {
	return NavItem{
		Title:       "Record a class",
		Description: "Log a past lesson, schedule an upcoming class, or set up repeating sessions.",
		Icon:        NavIconRecordClass,
		Action:      NavItemActionRecordClasses,
	}
}

func navItemFromDef(role auth.Role, def navItemDef) NavItem {
	title := def.Title
	if auth.IsTeacherScoped(role) && def.TeacherTitle != "" {
		title = def.TeacherTitle
	}
	desc := def.Description
	if auth.IsTeacherScoped(role) && def.TeacherDesc != "" {
		desc = def.TeacherDesc
	}
	return NavItem{
		Path:          def.Path,
		LinkID:        def.LinkID,
		Title:         title,
		Description:   desc,
		Icon:          NavIconForPath(def.Path),
		FeatureCard:   def.FeatureCard,
		AdminOnlyCard: def.AdminOnlyCard,
	}
}

func buildGroupedNavPaths() map[string]bool {
	grouped := make(map[string]bool)
	for _, group := range navGroupDefs {
		for _, path := range group.Paths {
			grouped[path] = true
		}
	}
	return grouped
}

func IsNavAccessible(role auth.Role, path string) bool {
	if role == "" {
		return false
	}

	if path == "/dashboard" {
		return true
	}

	if auth.HasAdminAccess(role) {
		if path == "/my-students" || path == "/hub" {
			return false
		}
		if path == "/my-earnings" && role == auth.RoleSuperuser {
			return false
		}
		if path == "/teachers-earnings" {
			return true
		}
		if role == auth.RoleSuperuser && path == "/profile" {
			return false
		}
		if path == "/feature-flags" || path == "/accesses" || path == "/settings" || path == "/sql-console" || path == "/affiliates" || path == "/ads" || path == "/plans" || path == "/affiliate-ads/reports" || path == "/meeting-link-tracking" || path == "/teacher-activity" {
			return role == auth.RoleSuperuser
		}
		return true
	}

	if role == auth.RoleTester {
		switch path {
		case "/profile", "/classes", "/classes/record", "/schedule", "/schedule/record", "/schedule/repeat", "/schedule/series":
			return true
		default:
			return false
		}
	}

	switch path {
	case "/student-relationships", "/reports", "/reports/history":
		return false
	case "/students":
		return false
	case "/students/register":
		return true
	case "/hub", "/classes", "/classes/record", "/schedule", "/schedule/record", "/schedule/repeat", "/schedule/series", "/profile", "/logs", "/upload-logs", "/my-students", "/documents", "/intro-videos", "/leave-requests", "/analytics", "/my-earnings", "/exports", "/payments", "/guides", "/learning-materials", "/training-materials":
		return true
	default:
		return false
	}
}
