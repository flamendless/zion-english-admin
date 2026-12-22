package cmd

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

const maxReceivePaymentsBatchImages = 20

const maxReceivePaymentsBatchFormBytes = maxDocumentBytes * maxReceivePaymentsBatchImages

type parentPaymentFileScanResult struct {
	Filename string
	Scan     parentPaymentScanResult
	Skipped  bool
	SkipMsg  string
}

func parseParentPaymentImageUploads(ctx context.Context, r *http.Request, maxFormBytes int64) ([]parentPaymentFileScanResult, error) {
	if err := r.ParseMultipartForm(maxFormBytes); err != nil {
		return nil, fmt.Errorf("multipart parse: %w", err)
	}
	if r.MultipartForm == nil {
		return nil, fmt.Errorf("no upload")
	}
	headers := r.MultipartForm.File["image"]
	if len(headers) == 0 {
		return nil, fmt.Errorf("no image")
	}
	if len(headers) > maxReceivePaymentsBatchImages {
		return nil, fmt.Errorf("too many images (max %d)", maxReceivePaymentsBatchImages)
	}
	out := make([]parentPaymentFileScanResult, 0, len(headers))
	for _, header := range headers {
		out = append(out, scanParentPaymentUploadFile(ctx, header))
	}
	return out, nil
}

func scanParentPaymentUploadFile(ctx context.Context, header *multipart.FileHeader) parentPaymentFileScanResult {
	name := header.Filename
	file, err := header.Open()
	if err != nil {
		return parentPaymentFileScanResult{
			Filename: name,
			Skipped:  true,
			SkipMsg:  "could not read file",
		}
	}
	defer file.Close()
	imageBytes, err := io.ReadAll(file)
	if err != nil {
		return parentPaymentFileScanResult{
			Filename: name,
			Skipped:  true,
			SkipMsg:  "could not read file",
		}
	}
	reader := bytes.NewReader(imageBytes)
	ext, err := validateDocumentUpload(reader, header.Filename, int64(len(imageBytes)))
	if err != nil {
		return parentPaymentFileScanResult{
			Filename: name,
			Skipped:  true,
			SkipMsg:  userFacingUploadError(err),
		}
	}
	scan := scanParentPaymentImage(ctx, imageBytes, ext)
	return parentPaymentFileScanResult{
		Filename: name,
		Scan:     scan,
	}
}

func mergeParentPaymentScanResults(fileResults []parentPaymentFileScanResult) parentPaymentScanResult {
	if len(fileResults) == 0 {
		return parentPaymentScanResult{
			OCRFailed: true,
			OCRMsg:    "Please choose an image to upload",
		}
	}
	var merged parentPaymentScanResult
	var rawParts []string
	var ocrFailNotes []string
	var skippedNotes []string
	processed := 0
	for _, fr := range fileResults {
		if fr.Skipped {
			skippedNotes = append(skippedNotes, fmt.Sprintf("%s: %s", fr.Filename, fr.SkipMsg))
			continue
		}
		processed++
		scan := fr.Scan
		if scan.RawText != "" {
			label := strings.TrimSpace(fr.Filename)
			if label == "" {
				label = fmt.Sprintf("image %d", processed)
			}
			rawParts = append(rawParts, label+"\n"+scan.RawText)
		}
		merged.Entries = append(merged.Entries, scan.Entries...)
		if scan.OCRFailed {
			msg := scan.OCRMsg
			if msg == "" {
				msg = "OCR failed"
			}
			ocrFailNotes = append(ocrFailNotes, fmt.Sprintf("%s: %s", fr.Filename, msg))
		}
	}
	if processed == 0 {
		msg := "No images could be processed"
		if len(skippedNotes) > 0 {
			msg = strings.Join(skippedNotes, "; ")
		}
		return parentPaymentScanResult{
			OCRFailed: true,
			OCRMsg:    msg,
		}
	}
	merged.RawText = strings.Join(rawParts, "\n\n")
	var warnParts []string
	if len(skippedNotes) > 0 {
		warnParts = append(warnParts, strings.Join(skippedNotes, "; "))
	}
	if len(ocrFailNotes) > 0 {
		warnParts = append(warnParts, strings.Join(ocrFailNotes, "; "))
	}
	if len(ocrFailNotes) == processed {
		merged.OCRFailed = true
		merged.OCRMsg = strings.Join(ocrFailNotes, "; ")
	} else if len(warnParts) > 0 {
		merged.OCRFailed = false
		merged.OCRMsg = strings.Join(warnParts, "; ")
	}
	return merged
}

func receivePaymentsScanFromRequest(ctx context.Context, r *http.Request) (parentPaymentScanResult, error) {
	fileResults, err := parseParentPaymentImageUploads(ctx, r, maxReceivePaymentsBatchFormBytes)
	if err != nil {
		msg := "Upload failed or file is too large"
		if strings.Contains(err.Error(), "no image") {
			msg = "Please choose an image to upload"
		} else if strings.Contains(err.Error(), "too many images") {
			msg = err.Error()
		}
		return parentPaymentScanResult{
			OCRFailed: true,
			OCRMsg:    msg,
		}, nil
	}
	return mergeParentPaymentScanResults(fileResults), nil
}
