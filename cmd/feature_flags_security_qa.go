package cmd

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"zion-english/internal/auth"
	"zion-english/internal/featureflags"
	"zion-english/internal/utils"
)

func formatSecurityQACampaignLabel(campaign string) string {
	campaign = strings.TrimSpace(campaign)
	if campaign == "" {
		return ""
	}
	sec, err := strconv.ParseInt(campaign, 10, 64)
	if err != nil || sec <= 0 {
		return campaign
	}
	return utils.DateTimeSecondsPHT(time.Unix(sec, 0))
}

func handleFeatureFlagsSecurityQARequestAll(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	ctx := r.Context()
	if !featureflags.SecurityQACollectionEnabled(ctx, dbRO) {
		setErrorFlash(w, "Enable security question and answer before requesting from all teachers.")
		HttpRedirect(w, r, "/feature-flags")
		return
	}
	token := strconv.FormatInt(time.Now().Unix(), 10)
	if err := featureflags.BumpSecurityQACampaign(ctx, dbRW, token); err != nil {
		setErrorFlash(w, fmt.Sprintf("Failed to start security Q&A campaign: %v", err))
		HttpRedirect(w, r, "/feature-flags")
		return
	}
	user := auth.GetUser(ctx)
	insertAuditLogAs(ctx, user, "feature-flags", "requested security question and answer from all teachers")
	setSuccessFlash(w, "All teachers will be prompted to set or update their security question and answer.")
	HttpRedirect(w, r, "/feature-flags")
}