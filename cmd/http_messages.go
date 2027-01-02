package cmd

const (
	MsgMethodNotAllowed               = "Method not allowed"
	MsgNotFound                       = "Not found"
	MsgForbidden                      = "Forbidden"
	MsgAccessDenied                   = "Access denied"
	MsgUnauthorized                   = "Unauthorized"
	MsgTeacherNotFound                = "Teacher not found"
	MsgTeacherSecurityQANotConfigured = "Teacher has no security question and answer to reset"
	MsgStudentNotFound                = "Student not found"
	MsgSomethingWrong                 = "Something went wrong"

	MsgInvalidEmailOrPassword    = "Invalid email or password"
	MsgInvalidOrExpiredResetLink = "Invalid or expired reset link. Please request a new password reset."
	MsgTooManyLoginAttempts      = "Too many login attempts. Please try again later."

	MsgFailedToLoadTeacherRoles    = "Failed to load teacher roles"
	MsgAdminRoleGrantPending       = "Teacher updated. Admin role is pending superuser approval."
	MsgFailedToFetchStudents       = "Failed to fetch students"
	MsgFailedToLoadAnalytics       = "Failed to load analytics"
	MsgAnalyticsRangeRequiresPro   = "[ENTITLEMENTS] date range outside the current month requires Teacher Pro"
	MsgEntitlementsUpgradeRequired = "[ENTITLEMENTS] Teacher Pro is required for this feature"
	MsgFailedToStartTransaction    = "Failed to start transaction"
	MsgFailedToFetchTeachers       = "Failed to fetch teachers"
	MsgFailedToSearchTeachers      = "Failed to search teachers"
	MsgFailedToSearchStudents      = "Failed to search students"

	MsgReportNoRecords      = "No records found"
	MsgFinalReportNoRecords = "No records found for the final report period."
)
