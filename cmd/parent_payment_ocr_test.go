package cmd

import (
	"context"
	"strings"
	"testing"

	"zion-english/internal/parentpaymentocr"
)

func TestScanParentPaymentImageWithoutTesseract(t *testing.T) {
	if parentpaymentocr.TesseractInstalled() {
		t.Skip("tesseract installed; skipping missing-binary case")
	}
	res := scanParentPaymentImage(context.Background(), []byte{0x89, 0x50, 0x4e, 0x47}, ".png")
	if !res.OCRFailed {
		t.Fatal("expected OCRFailed when tesseract is missing")
	}
	if res.OCRMsg == "" {
		t.Fatal("expected OCR error message")
	}
	if len(res.Entries) != 1 || !res.Entries[0].ScanFailed {
		t.Fatal("expected single scan-failed entry marker")
	}
}

func TestMergeParentPaymentScanResultsEmpty(t *testing.T) {
	res := mergeParentPaymentScanResults(nil)
	if !res.OCRFailed || res.OCRMsg != "Please choose an image to upload" {
		t.Fatalf("got OCRFailed=%v msg=%q", res.OCRFailed, res.OCRMsg)
	}
}

func TestMergeParentPaymentScanResultsAppendEntriesAndRaw(t *testing.T) {
	fileResults := []parentPaymentFileScanResult{
		{
			Filename: "a.png",
			Scan: parentPaymentScanResult{
				RawText: "text-a",
				Entries: []parentpaymentocr.PaymentOCREntry{{LegalName: "A"}},
			},
		},
		{
			Filename: "b.png",
			Scan: parentPaymentScanResult{
				RawText: "text-b",
				Entries: []parentpaymentocr.PaymentOCREntry{{LegalName: "B"}},
			},
		},
	}
	res := mergeParentPaymentScanResults(fileResults)
	if res.OCRFailed {
		t.Fatalf("unexpected OCRFailed: %s", res.OCRMsg)
	}
	if len(res.Entries) != 2 {
		t.Fatalf("entries len %d", len(res.Entries))
	}
	if res.RawText == "" || !containsAll(res.RawText, "text-a", "text-b", "a.png", "b.png") {
		t.Fatalf("raw text: %q", res.RawText)
	}
}

func TestMergeParentPaymentScanResultsAllOCRFailed(t *testing.T) {
	fileResults := []parentPaymentFileScanResult{
		{
			Filename: "a.png",
			Scan: parentPaymentScanResult{
				OCRFailed: true,
				OCRMsg:    "fail a",
				Entries:   []parentpaymentocr.PaymentOCREntry{{ScanFailed: true}},
			},
		},
		{
			Filename: "b.png",
			Scan: parentPaymentScanResult{
				OCRFailed: true,
				OCRMsg:    "fail b",
				Entries:   []parentpaymentocr.PaymentOCREntry{{ScanFailed: true}},
			},
		},
	}
	res := mergeParentPaymentScanResults(fileResults)
	if !res.OCRFailed {
		t.Fatal("expected OCRFailed when every image OCR failed")
	}
	if !containsAll(res.OCRMsg, "a.png", "b.png") {
		t.Fatalf("msg: %q", res.OCRMsg)
	}
}

func TestMergeParentPaymentScanResultsPartialFailure(t *testing.T) {
	fileResults := []parentPaymentFileScanResult{
		{
			Filename: "good.png",
			Scan: parentPaymentScanResult{
				RawText: "ok",
				Entries: []parentpaymentocr.PaymentOCREntry{{LegalName: "OK"}},
			},
		},
		{
			Filename: "bad.png",
			Scan: parentPaymentScanResult{
				OCRFailed: true,
				OCRMsg:    "bad ocr",
				Entries:   []parentpaymentocr.PaymentOCREntry{{ScanFailed: true}},
			},
		},
	}
	res := mergeParentPaymentScanResults(fileResults)
	if res.OCRFailed {
		t.Fatalf("expected partial success, got %s", res.OCRMsg)
	}
	if res.OCRMsg == "" || !containsAll(res.OCRMsg, "bad.png") {
		t.Fatalf("expected warning msg, got %q", res.OCRMsg)
	}
	if len(res.Entries) != 2 {
		t.Fatalf("entries len %d", len(res.Entries))
	}
}

func TestMergeParentPaymentScanResultsAllSkipped(t *testing.T) {
	fileResults := []parentPaymentFileScanResult{
		{Filename: "x.png", Skipped: true, SkipMsg: "too large"},
	}
	res := mergeParentPaymentScanResults(fileResults)
	if !res.OCRFailed {
		t.Fatal("expected failure when all files skipped")
	}
	if !containsAll(res.OCRMsg, "x.png", "too large") {
		t.Fatalf("msg: %q", res.OCRMsg)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
