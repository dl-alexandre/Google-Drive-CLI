package files

import (
	"bytes"
	"context"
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

func TestLargeUploadUsesResumableChunks(t *testing.T) {
	const chunkSize = 4 * 1024 * 1024
	content := bytes.Repeat([]byte("g"), 6*1024*1024)
	var chunkRanges []string
	var uploadedBytes int64
	var reconstructed bytes.Buffer
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/files") && r.Method == http.MethodPost {
			if r.URL.Query().Get("uploadType") != "resumable" {
				t.Errorf("uploadType = %q, want resumable", r.URL.Query().Get("uploadType"))
			}
			w.Header().Set("Location", serverURL(r)+"/upload/session")
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.URL.Path != "/upload/session" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		chunkRanges = append(chunkRanges, r.Header.Get("Content-Range"))
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read chunk body: %v", err)
		}
		uploadedBytes += int64(len(body))
		_, _ = reconstructed.Write(body)
		if len(chunkRanges) == 1 {
			if len(body) != chunkSize {
				t.Errorf("first chunk size = %d, want %d", len(body), chunkSize)
			}
			w.Header().Set("X-HTTP-Status-Code-Override", "308")
			w.WriteHeader(http.StatusOK)
			return
		}
		if len(chunkRanges) == 2 {
			if len(body) != len(content)-chunkSize {
				t.Errorf("final chunk size = %d, want %d", len(body), len(content)-chunkSize)
			}
			writeJSON(t, w, http.StatusOK, &drive.File{Id: "uploaded-id", Name: "large.bin"})
			return
		}
		t.Errorf("unexpected upload chunk %d", len(chunkRanges))
		http.Error(w, "unexpected extra chunk", http.StatusBadRequest)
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
	localPath := filepath.Join(t.TempDir(), "large.bin")
	if err := os.WriteFile(localPath, content, 0600); err != nil {
		t.Fatal(err)
	}
	result, err := manager.Upload(context.Background(), api.NewRequestContext("default", "", types.RequestTypeMutation), localPath, UploadOptions{Quiet: true})
	if err != nil {
		t.Fatalf("Upload() error = %v", err)
	}
	if result.ID != "uploaded-id" {
		t.Fatalf("uploaded file ID = %q, want uploaded-id", result.ID)
	}
	if len(chunkRanges) != 2 {
		t.Fatalf("chunk count = %d, want 2 (%v)", len(chunkRanges), chunkRanges)
	}
	if chunkRanges[0] != fmt.Sprintf("bytes 0-%d/*", chunkSize-1) {
		t.Errorf("first Content-Range = %q", chunkRanges[0])
	}
	if chunkRanges[1] != fmt.Sprintf("bytes %d-%d/%d", chunkSize, len(content)-1, len(content)) {
		t.Errorf("final Content-Range = %q", chunkRanges[1])
	}
	if uploadedBytes != int64(len(content)) {
		t.Errorf("total uploaded bytes = %d, want %d", uploadedBytes, len(content))
	}
	if !bytes.Equal(reconstructed.Bytes(), content) {
		t.Error("uploaded chunks did not reconstruct the source fixture")
	}
}

func serverURL(r *http.Request) string {
	return "http://" + r.Host
}
