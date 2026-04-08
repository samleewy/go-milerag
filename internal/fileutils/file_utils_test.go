package fileutils

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestListFolderNameInDir(t *testing.T) {
	tmp, err := os.MkdirTemp("", "test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmp)

	os.Mkdir(filepath.Join(tmp, "foo"), 0755)
	os.Mkdir(filepath.Join(tmp, "bar"), 0755)
	os.WriteFile(filepath.Join(tmp, "should-not-list-file.txt"), []byte("test"), 0755)

	got, err := ListFolderNameInDir(tmp)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"bar", "foo"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
