package onboarding

import (
	"testing"

	"zion-english/internal/constants"
)

func TestBuildSummaryComplete(t *testing.T) {
	items := Build(Input{
		TeacherStatus:             constants.TeacherStatusApproved,
		AvatarStatus:              string(constants.TeacherDocumentStatusApproved),
		DocsStatus:                string(constants.TeacherDocumentStatusApproved),
		ResumeStatus:              string(constants.TeacherDocumentStatusApproved),
		IntroVideoRequired:        true,
		IntroVideoStatus:          string(constants.TeacherIntroVideoStatusApproved),
		TrainingRequiredCompleted: 2,
		TrainingRequiredTotal:     2,
		ZoomShow:                  true,
		ZoomConnected:             true,
		GoogleShow:                false,
	})

	completed, total := Summary(items)
	if completed != 7 || total != 7 {
		t.Fatalf("Summary() = %d/%d, want 7/7", completed, total)
	}
	if !IsComplete(items) {
		t.Fatal("expected checklist to be complete")
	}
}

func TestTrainingItemInProgress(t *testing.T) {
	item := trainingItem(1, 3)
	if item.Status != ItemStatusInProgress {
		t.Fatalf("expected in_progress, got %s", item.Status)
	}
	if item.Detail != "Completed 1 of 3" {
		t.Fatalf("unexpected detail: %s", item.Detail)
	}
}

func TestDocumentsRejected(t *testing.T) {
	item := documentsItem(string(constants.TeacherDocumentStatusRejected))
	if item.Status != ItemStatusRejected {
		t.Fatalf("expected rejected, got %s", item.Status)
	}
	if item.ActionPath != "/profile?tab=files" {
		t.Fatalf("ActionPath = %q, want /profile?tab=files", item.ActionPath)
	}
}

func TestDocumentsNotStartedActionPath(t *testing.T) {
	item := documentsItem("")
	if item.ActionPath != "/profile?tab=files" {
		t.Fatalf("ActionPath = %q, want /profile?tab=files", item.ActionPath)
	}
}

func TestBuildOmitsTrainingWhenNoRequiredPublished(t *testing.T) {
	items := Build(Input{
		TeacherStatus:             constants.TeacherStatusApproved,
		AvatarStatus:              string(constants.TeacherDocumentStatusApproved),
		DocsStatus:                string(constants.TeacherDocumentStatusApproved),
		TrainingRequiredTotal:     0,
		TrainingRequiredCompleted: 0,
	})

	for _, item := range items {
		if item.ID == ItemIDTraining {
			t.Fatal("expected training item to be omitted when no required published materials")
		}
	}
}

func TestIncompleteItems(t *testing.T) {
	items := Build(Input{
		TeacherStatus:      constants.TeacherStatusApproved,
		AvatarStatus:       "",
		DocsStatus:         string(constants.TeacherDocumentStatusApproved),
		ResumeStatus:       string(constants.TeacherDocumentStatusApproved),
		IntroVideoRequired: false,
	})

	incomplete := IncompleteItems(items)
	if len(incomplete) != 1 {
		t.Fatalf("IncompleteItems() len = %d, want 1", len(incomplete))
	}
	if incomplete[0].ID != ItemIDProfilePhoto {
		t.Fatalf("expected profile photo item, got %s", incomplete[0].ID)
	}
}

func TestBuildOmitsIntroVideoWhenNotRequired(t *testing.T) {
	items := Build(Input{
		TeacherStatus:      constants.TeacherStatusApproved,
		AvatarStatus:       string(constants.TeacherDocumentStatusApproved),
		DocsStatus:         string(constants.TeacherDocumentStatusApproved),
		IntroVideoRequired: false,
	})

	for _, item := range items {
		if item.ID == ItemIDIntroVideo {
			t.Fatal("expected intro video item to be omitted when not required")
		}
	}
}

func TestEnforceCompleteAllDone(t *testing.T) {
	in := Input{
		AvatarStatus:    string(constants.TeacherDocumentStatusApproved),
		DocsStatus:      string(constants.TeacherDocumentStatusApproved),
		ZoomShow:        true,
		ZoomConnected:   true,
		GoogleConnected: false,
	}
	if !EnforceComplete(in) {
		t.Fatal("expected enforce complete")
	}
}

func TestEnforceIncompleteDocsPending(t *testing.T) {
	in := Input{
		AvatarStatus: string(constants.TeacherDocumentStatusApproved),
		DocsStatus:   string(constants.TeacherDocumentStatusSubmitted),
	}
	incomplete := EnforceIncompleteItems(in)
	if len(incomplete) != 1 || incomplete[0].ID != ItemIDDocuments {
		t.Fatalf("expected documents incomplete, got %#v", incomplete)
	}
}

func TestEnforceIntegrationWaivedWhenHidden(t *testing.T) {
	in := Input{
		AvatarStatus:    string(constants.TeacherDocumentStatusApproved),
		DocsStatus:      string(constants.TeacherDocumentStatusApproved),
		ZoomShow:        false,
		GoogleShow:      false,
		ZoomConnected:   false,
		GoogleConnected: false,
	}
	if !EnforceComplete(in) {
		t.Fatal("expected integration waived when neither integration shown")
	}
}

func TestEnforceIntegrationZoomOnly(t *testing.T) {
	in := Input{
		AvatarStatus:  string(constants.TeacherDocumentStatusApproved),
		DocsStatus:    string(constants.TeacherDocumentStatusApproved),
		ZoomShow:      true,
		ZoomConnected: true,
	}
	if !EnforceComplete(in) {
		t.Fatal("expected complete when zoom connected")
	}
}
