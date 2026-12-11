//go:build cgo

package automation

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func recoveryArchive(t *testing.T) Archive {
	t.Helper()
	var data bytes.Buffer
	writer := zip.NewWriter(&data)
	for name, text := range map[string]string{
		ManifestFile:     `{"id":"recover-local","name":"Recovery","version":"1","minimumAPILevel":4,"platforms":{"ios":{"minimumVersion":"17"}}}`,
		"src/ios/app.js": "// replacement interface",
	} {
		file, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = file.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := zip.NewReader(bytes.NewReader(data.Bytes()), int64(data.Len()))
	if err != nil {
		t.Fatal(err)
	}
	archive, err := ReadArchive(reader)
	if err != nil {
		t.Fatal(err)
	}
	return archive
}

func TestInstallRecoversMissingManifest(t *testing.T) {
	for _, withData := range []bool{false, true} {
		t.Run(map[bool]string{false: "empty-directory", true: "preserved-data"}[withData], func(t *testing.T) {
			host := New(Options{Directory: t.TempDir(), Caches: t.TempDir()})
			t.Cleanup(host.Close)
			archive := recoveryArchive(t)
			directory := filepath.Join(host.options.Directory, archive.Manifest.ID)
			if err := os.MkdirAll(filepath.Join(directory, SourceFolder), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(directory, SourceFolder, "stale.js"), []byte("old"), 0o600); err != nil {
				t.Fatal(err)
			}
			dataPath := filepath.Join(directory, DataFolder, "settings.json")
			if withData {
				if err := os.MkdirAll(filepath.Dir(dataPath), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(dataPath, []byte(`{"enabled":true}`), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := host.runner(archive.Manifest.ID); !errors.Is(err, ErrNotFound) {
				t.Fatalf("ordinary runner accepted a missing manifest: %v", err)
			}
			if err := host.install(archive); err != nil {
				t.Fatal(err)
			}
			if _, err := host.Swiplet(archive.Manifest.ID); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(filepath.Join(directory, "src/ios/app.js")); err != nil || string(data) != "// replacement interface" {
				t.Fatalf("replacement source: %q, %v", data, err)
			}
			if _, err := os.Stat(filepath.Join(directory, SourceFolder, "stale.js")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("stale source survived: %v", err)
			}
			if _, err := os.Stat(filepath.Join(directory, DataFolder)); err != nil {
				t.Fatal(err)
			}
			if withData {
				if data, err := os.ReadFile(dataPath); err != nil || string(data) != `{"enabled":true}` {
					t.Fatalf("user data changed: %q, %v", data, err)
				}
			}
		})
	}
}

func TestReadArchiveRejectsUnrelatedFiles(t *testing.T) {
	var data bytes.Buffer
	writer := zip.NewWriter(&data)
	file, err := writer.Create("document.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = file.Write([]byte("not a swiplet")); err != nil {
		t.Fatal(err)
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err := zip.NewReader(bytes.NewReader(data.Bytes()), int64(data.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ReadArchive(reader); err == nil {
		t.Fatal("an unrelated ZIP was accepted as a swiplet")
	}
}
