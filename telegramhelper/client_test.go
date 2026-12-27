package telegramhelper

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// buildTestTarball creates an in-memory gzipped tar archive containing one
// directory and one regular file, mimicking a pre-seeded TDLib session
// database archive.
func buildTestTarball(t *testing.T, dirName, fileName, fileContent string) io.Reader {
	t.Helper()

	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)

	err := tw.WriteHeader(&tar.Header{
		Name:     dirName + "/",
		Typeflag: tar.TypeDir,
		Mode:     0o755,
	})
	if err != nil {
		t.Fatalf("writing dir header: %v", err)
	}

	err = tw.WriteHeader(&tar.Header{
		Name:     filepath.ToSlash(filepath.Join(dirName, fileName)),
		Typeflag: tar.TypeReg,
		Mode:     0o644,
		Size:     int64(len(fileContent)),
	})
	if err != nil {
		t.Fatalf("writing file header: %v", err)
	}
	if _, err := tw.Write([]byte(fileContent)); err != nil {
		t.Fatalf("writing file content: %v", err)
	}

	if err := tw.Close(); err != nil {
		t.Fatalf("closing tar writer: %v", err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatalf("closing gzip writer: %v", err)
	}
	return &buf
}

// TestDownloadAndExtractTarballFromReaderPrivatePermissions verifies that a
// extracted session database lands with private permissions: directories 0700
// and files 0600, so another local user (or another container sharing the
// volume) cannot read the Telegram session.
func TestDownloadAndExtractTarballFromReaderPrivatePermissions(t *testing.T) {
	targetDir := t.TempDir()
	archive := buildTestTarball(t, "session", "session.binlog", "synthetic-session-data")

	if err := downloadAndExtractTarballFromReader(archive, targetDir); err != nil {
		t.Fatalf("downloadAndExtractTarballFromReader: %v", err)
	}

	dirPath := filepath.Join(targetDir, "session")
	dirInfo, err := os.Stat(dirPath)
	if err != nil {
		t.Fatalf("stat extracted dir: %v", err)
	}
	if !dirInfo.IsDir() {
		t.Fatalf("expected %s to be a directory", dirPath)
	}
	if got := dirInfo.Mode().Perm(); got != 0o700 {
		t.Errorf("extracted directory mode = %v, want 0700", got)
	}

	filePath := filepath.Join(dirPath, "session.binlog")
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		t.Fatalf("stat extracted file: %v", err)
	}
	if got := fileInfo.Mode().Perm(); got != 0o600 {
		t.Errorf("extracted file mode = %v, want 0600", got)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("read extracted file: %v", err)
	}
	if string(data) != "synthetic-session-data" {
		t.Errorf("extracted content = %q, want %q", data, "synthetic-session-data")
	}
}
