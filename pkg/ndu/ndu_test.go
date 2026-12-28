package ndu

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetDirSizeIncludesNestedFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"first": "abc", "nested/second": "12345", "empty": ""} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	size, err := GetDirSize(root, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if size != 8 {
		t.Fatalf("got %d bytes, want 8", size)
	}
}
