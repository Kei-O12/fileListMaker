package filelist

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListEntriesSortsCaseInsensitive(t *testing.T) {
	root := t.TempDir()
	mustWriteDir(t, filepath.Join(root, "Zoo"))
	mustWriteFile(t, filepath.Join(root, "alpha.txt"))
	mustWriteFile(t, filepath.Join(root, "Bravo.txt"))

	got, err := ListEntries(root)
	if err != nil {
		t.Fatalf("ListEntries returned error: %v", err)
	}

	names := []string{got[0].Name, got[1].Name, got[2].Name}
	want := []string{"alpha.txt", "Bravo.txt", "Zoo"}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("unexpected order: got=%v want=%v", names, want)
		}
	}
}

func TestBuildContentMarkdown(t *testing.T) {
	content, err := BuildContent([]Entry{
		{Name: "folder"},
		{Name: "file.txt"},
	}, FormatMD)
	if err != nil {
		t.Fatalf("BuildContent returned error: %v", err)
	}

	want := "- folder\r\n- file.txt"
	if content != want {
		t.Fatalf("unexpected markdown content: %q", content)
	}
}

func TestBuildContentCSV(t *testing.T) {
	content, err := BuildContent([]Entry{
		{Name: "a.txt"},
		{Name: "b,c.txt"},
	}, FormatCSV)
	if err != nil {
		t.Fatalf("BuildContent returned error: %v", err)
	}

	want := "a.txt\r\n\"b,c.txt\""
	if content != want {
		t.Fatalf("unexpected csv content: %q", content)
	}
}

func TestPreviewOutputDetectsExistingFile(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "input")
	output := filepath.Join(root, "output")
	mustWriteDir(t, input)
	mustWriteDir(t, output)
	mustWriteFile(t, filepath.Join(output, "list.csv"))

	preview, err := PreviewOutput(ExportRequest{
		InputDir:  input,
		OutputDir: output,
		Format:    FormatCSV,
	})
	if err != nil {
		t.Fatalf("PreviewOutput returned error: %v", err)
	}
	if !preview.Exists {
		t.Fatalf("expected existing file to be detected")
	}
}

func mustWriteDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("failed to create dir %s: %v", path, err)
	}
}

func mustWriteFile(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("failed to create file %s: %v", path, err)
	}
}
