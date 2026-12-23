package cmd

import (
	"database/sql"
	"regexp"
	"strconv"
	"strings"
	"zion-english/frontend"
	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
	"zion-english/internal/utils"
)

var uploadLogFilenameFromSummaryRE = regexp.MustCompile(`file '([^']*)'`)

func mapUploadLogItemFromFiltered(row queries.GetUploadLogsFilteredRow, cache map[int64]frontend.AvatarProps) frontend.UploadLogItem {
	return mapUploadLogFields(
		row.ID,
		row.Module,
		row.Outcome,
		row.Kind,
		row.Summary,
		row.Filename,
		row.FileSize,
		row.CompressPreset,
		row.CreatedBy,
		row.CreatedByName,
		row.CreatedAt,
		cache,
	)
}

func mapUploadLogItemFromTeacherFiltered(row queries.GetUploadLogsByCreatedByFilteredRow, cache map[int64]frontend.AvatarProps) frontend.UploadLogItem {
	return mapUploadLogFields(
		row.ID,
		row.Module,
		row.Outcome,
		row.Kind,
		row.Summary,
		row.Filename,
		row.FileSize,
		row.CompressPreset,
		row.CreatedBy,
		row.CreatedByName,
		row.CreatedAt,
		cache,
	)
}

func mapUploadLogFields(
	id int64,
	module string,
	outcome string,
	kind string,
	summary string,
	filename sql.NullString,
	fileSize sql.NullInt64,
	compressPreset sql.NullString,
	createdByID sql.NullInt64,
	createdBy string,
	createdAt string,
	cache map[int64]frontend.AvatarProps,
) frontend.UploadLogItem {
	kindEnum := constants.UploadLogKind(kind)
	if !constants.ValidUploadLogKind(kind) {
		kindEnum = inferUploadLogKindFromSummary(summary)
	}

	filenameDisplay := constants.DisplayNotSet
	if filename.Valid && filename.String != "" {
		filenameDisplay = filename.String
	} else {
		parsed := parseUploadLogFilenameFromSummary(summary)
		if parsed != "" {
			filenameDisplay = parsed
		}
	}

	outcomeEnum := constants.UploadLogOutcome(outcome)
	if outcomeEnum != constants.UploadLogOutcomeSucceeded && outcomeEnum != constants.UploadLogOutcomeFailed {
		outcomeEnum = constants.UploadLogOutcomeFailed
	}

	return frontend.UploadLogItem{
		ID:                 strconv.FormatInt(id, 10),
		Module:             module,
		Outcome:            outcomeEnum,
		Kind:               kindEnum,
		Summary:            summary,
		Filename:           filenameDisplay,
		FileSizeDisplay:    formatUploadLogFileSize(fileSize),
		PresetDisplay:      formatUploadLogCompressPreset(compressPreset),
		CreatedBy:          createdBy,
		CreatedByTeacherID: formatTeacherIDParam(createdByID),
		CreatedByAvatar:    avatarForLogCreator(createdByID, createdBy, cache),
		CreatedAt:          createdAt,
	}
}

func inferUploadLogKindFromSummary(summary string) constants.UploadLogKind {
	lower := strings.ToLower(summary)
	switch {
	case strings.Contains(lower, "intro video"):
		return constants.UploadLogKindIntroVideo
	case strings.Contains(lower, "profile picture"):
		return constants.UploadLogKindAvatar
	case strings.Contains(lower, "id document"), strings.Contains(lower, "resume/cv"):
		return constants.UploadLogKindDocument
	case strings.Contains(lower, "affiliate") && strings.Contains(lower, "csv"):
		return constants.UploadLogKindAffiliateCSV
	default:
		return constants.UploadLogKindOther
	}
}

func parseUploadLogFilenameFromSummary(summary string) string {
	match := uploadLogFilenameFromSummaryRE.FindStringSubmatch(summary)
	if len(match) < 2 {
		return ""
	}
	return match[1]
}

func formatUploadLogFileSize(size sql.NullInt64) string {
	if !size.Valid {
		return constants.DisplayNotSet
	}
	return utils.FormatFileSize(size.Int64)
}

func formatUploadLogCompressPreset(preset sql.NullString) string {
	if !preset.Valid || preset.String == "" {
		return constants.DisplayNotSet
	}
	if !constants.ValidIntroVideoCompressPreset(preset.String) {
		return preset.String
	}
	return constants.IntroVideoCompressPresetLabel(constants.IntroVideoCompressPreset(preset.String))
}
