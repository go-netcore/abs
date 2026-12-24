package configuration

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-netcore/core"
)

func TestFileSourceUsesBasePathForStatAndOpen(t *testing.T) {
	directory := t.TempDir()
	expected := "configuration content"
	if err := os.WriteFile(filepath.Join(directory, "app.json"), []byte(expected), 0o600); err != nil {
		t.Fatal(err)
	}

	source := core.New[*FileSource]()
	source.BasePath().Set(directory)
	source.Path().Set("app.json")

	info, err := source.GetFileInfo()
	if err != nil {
		t.Fatalf("GetFileInfo() error = %v", err)
	}
	defer info.File().Close()
	content, err := io.ReadAll(info.File())
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != expected {
		t.Fatalf("opened file content = %q, want %q", content, expected)
	}
}

func TestFileSourceReportsMissingFile(t *testing.T) {
	source := core.New[*FileSource]()
	source.BasePath().Set(t.TempDir())
	source.Path().Set("missing.json")
	var captured IFileLoadExceptionContext
	source.OnLoadError().Set(core.A1[IFileLoadExceptionContext](func(context IFileLoadExceptionContext) {
		captured = context
	}))

	info, err := source.GetFileInfo()
	if err == nil {
		if info != nil && info.File() != nil {
			info.File().Close()
		}
		t.Fatal("GetFileInfo() must return an error for a missing file")
	}
	if captured == nil {
		t.Fatal("load error callback was not invoked")
	}
	if !strings.HasSuffix(captured.Name(), "missing.json") {
		t.Fatalf("error path = %q, want missing.json", captured.Name())
	}
	if captured.Error() == nil {
		t.Fatal("load error context has no error")
	}
}
