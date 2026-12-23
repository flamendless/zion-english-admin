package learningmaterials

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"zion-english/internal/storage"
	"zion-english/internal/utils"
)

const CoverAuthorSuperuser = "Zion English"

func CoverFilename(materialID int64) string {
	return strconv.FormatInt(materialID, 10) + ".svg"
}

func CoverURL(materialID int64) string {
	return utils.URL(fmt.Sprintf("/learning-materials/%d/cover", materialID))
}

func IsAppCoverURL(thumb string) bool {
	thumb = strings.TrimSpace(thumb)
	if thumb == "" {
		return false
	}
	marker := "/learning-materials/"
	idx := strings.LastIndex(thumb, marker)
	if idx < 0 {
		return false
	}
	rest := strings.TrimSuffix(thumb[idx+len(marker):], "/")
	parts := strings.Split(rest, "/")
	return len(parts) == 2 && parts[1] == "cover" && parts[0] != ""
}

func GenerateCoverSVG(title, author string) ([]byte, error) {
	script, err := findPerepletGenerateScript()
	if err != nil {
		return nil, err
	}
	scriptDir := filepath.Dir(script)
	cmd := exec.Command("node", filepath.Base(script), title, author)
	cmd.Dir = scriptDir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, fmt.Errorf("pereplet: %s: %w", msg, err)
		}
		return nil, err
	}
	if len(out) == 0 || !bytes.Contains(out, []byte("<svg")) {
		return nil, fmt.Errorf("pereplet: empty or invalid svg")
	}
	return out, nil
}

func EnsureMaterialCover(ctx context.Context, store storage.Storage, materialID int64, title, author string) (string, error) {
	svg, err := GenerateCoverSVG(strings.TrimSpace(title), strings.TrimSpace(author))
	if err != nil {
		return "", err
	}
	filename := CoverFilename(materialID)
	if err := store.Put(ctx, storage.CategoryLearningMaterialCovers, filename, bytes.NewReader(svg), "image/svg+xml"); err != nil {
		return "", err
	}
	return CoverURL(materialID), nil
}

func LoadMaterialCoverSVG(ctx context.Context, store storage.Storage, materialID int64) ([]byte, error) {
	obj, err := store.Get(ctx, storage.CategoryLearningMaterialCovers, CoverFilename(materialID))
	if err != nil {
		return nil, err
	}
	defer obj.Reader.Close()
	return io.ReadAll(obj.Reader)
}

func DeleteMaterialCover(ctx context.Context, store storage.Storage, materialID int64) error {
	return store.Delete(ctx, storage.CategoryLearningMaterialCovers, CoverFilename(materialID))
}

func findPerepletGenerateScript() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(dir, "tools", "pereplet-cover", "generate.mjs")
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("pereplet generate script not found")
}
