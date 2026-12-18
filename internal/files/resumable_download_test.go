package files

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dl-alexandre/gdrv/internal/api"
	"github.com/dl-alexandre/gdrv/internal/logging"
	"github.com/dl-alexandre/gdrv/internal/types"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

func TestDownloadResumesPartialFileAndPreservesExistingOutput(t *testing.T) {
	content := []byte("transfer-fixture")
	hash := md5.Sum(content)
	checksum := hex.EncodeToString(hash[:])
	cut := len(content) / 2
	var mediaRequestCount int
	var resumedAt string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/drive/v3/files/file1" {
			t.Errorf("unexpected request path %q", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("alt") != "media" {
			writeJSON(t, w, http.StatusOK, &drive.File{
				Id:           "file1",
				Name:         "fixture.bin",
				MimeType:     "application/octet-stream",
				Size:         int64(len(content)),
				Md5Checksum:  checksum,
				ModifiedTime: "2026-01-02T03:04:05.000Z",
				Capabilities: &drive.FileCapabilities{CanDownload: true},
			})
			return
		}

		mediaRequestCount++
		if mediaRequestCount == 1 {
			if r.Header.Get("Range") != "" {
				t.Errorf("first media request unexpectedly had Range %q", r.Header.Get("Range"))
			}
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				t.Fatal("test server does not support hijacking")
			}
			conn, buffered, err := hijacker.Hijack()
			if err != nil {
				t.Errorf("hijack response: %v", err)
				return
			}
			_, _ = fmt.Fprintf(buffered, "HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", len(content))
			_, _ = buffered.Write(content[:cut])
			_ = buffered.Flush()
			_ = conn.Close()
			return
		}

		resumedAt = r.Header.Get("Range")
		if resumedAt != fmt.Sprintf("bytes=%d-", cut) {
			t.Errorf("resume Range = %q, want bytes=%d-", resumedAt, cut)
		}
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", cut, len(content)-1, len(content)))
		w.Header().Set("Content-Length", fmt.Sprint(len(content)-cut))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(content[cut:])
	}))
	t.Cleanup(server.Close)

	service, err := drive.NewService(context.Background(),
		option.WithEndpoint(server.URL+"/drive/v3/"),
		option.WithHTTPClient(server.Client()),
	)
	if err != nil {
		t.Fatalf("create Drive service: %v", err)
	}
	manager := NewManager(api.NewClient(service, 0, 0, logging.NewNoOpLogger()))

	dir := t.TempDir()
	outputPath := filepath.Join(dir, "fixture.bin")
	if err := os.WriteFile(outputPath, []byte("old-output"), 0600); err != nil {
		t.Fatal(err)
	}
	reqCtx := api.NewRequestContext("default", "", types.RequestTypeDownloadOrExport)
	if err := manager.Download(context.Background(), reqCtx, "file1", DownloadOptions{OutputPath: outputPath, Quiet: true}); err == nil {
		t.Fatal("first interrupted download unexpectedly succeeded")
	}
	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old-output" {
		t.Fatalf("interrupted transfer changed existing output to %q", got)
	}
	partial, err := os.ReadFile(outputPath + ".gdrv-partial")
	if err != nil {
		t.Fatalf("partial file missing: %v", err)
	}
	if !bytes.Equal(partial, content[:cut]) {
		t.Fatalf("partial bytes = %q, want %q", partial, content[:cut])
	}
	if _, err := os.Stat(outputPath + ".gdrv-partial.json"); err != nil {
		t.Fatalf("resume state missing: %v", err)
	}

	if err := manager.Download(context.Background(), reqCtx, "file1", DownloadOptions{OutputPath: outputPath, Quiet: true}); err != nil {
		t.Fatalf("resumed download: %v", err)
	}
	got, err = os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("downloaded bytes = %q, want %q", got, content)
	}
	if mediaRequestCount != 2 || resumedAt != fmt.Sprintf("bytes=%d-", cut) {
		t.Fatalf("media requests = %d, resumed range = %q", mediaRequestCount, resumedAt)
	}
	for _, path := range []string{outputPath + ".gdrv-partial", outputPath + ".gdrv-partial.json"} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("resume artifact %q remains after completion (stat err %v)", path, err)
		}
	}
}

func TestDownloadChecksumMismatchDoesNotReplaceExistingOutput(t *testing.T) {
	content := []byte("unexpected")
	expected := md5.Sum([]byte("expected"))
	checksum := hex.EncodeToString(expected[:])
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("alt") == "media" {
			_, _ = io.Copy(w, strings.NewReader(string(content)))
			return
		}
		payload, _ := json.Marshal(&drive.File{
			Id:           "file2",
			Name:         "mismatch.bin",
			MimeType:     "application/octet-stream",
			Size:         int64(len(content)),
			Md5Checksum:  checksum,
			ModifiedTime: "2026-01-02T03:04:05.000Z",
			Capabilities: &drive.FileCapabilities{CanDownload: true},
		})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(payload)
	}))
	t.Cleanup(server.Close)
	service, err := drive.NewService(context.Background(), option.WithEndpoint(server.URL+"/drive/v3/"), option.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatalf("create Drive service: %v", err)
	}
	manager := NewManager(api.NewClient(service, 0, 0, logging.NewNoOpLogger()))
	outputPath := filepath.Join(t.TempDir(), "existing.bin")
	if err := os.WriteFile(outputPath, []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	err = manager.Download(context.Background(), api.NewRequestContext("default", "", types.RequestTypeDownloadOrExport), "file2", DownloadOptions{OutputPath: outputPath, Quiet: true})
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("Download error = %v, want checksum mismatch", err)
	}
	got, readErr := os.ReadFile(outputPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(got) != "untouched" {
		t.Fatalf("checksum failure replaced output with %q", got)
	}
}
