package files

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/dl-alexandre/gdrv/internal/types"
)

func TestGroupDuplicateFilesUsesChecksumAndSize(t *testing.T) {
	files := []*types.DriveFile{
		{ID: "b", Name: "b.txt", MimeType: "text/plain", Size: 12, MD5Checksum: "same"},
		{ID: "a", Name: "a.txt", MimeType: "text/plain", Size: 12, MD5Checksum: "same"},
		{ID: "different-size", Name: "different.txt", MimeType: "text/plain", Size: 13, MD5Checksum: "same"},
		{ID: "without-checksum", Name: "unknown.bin", MimeType: "application/octet-stream", Size: 12},
		{ID: "folder", Name: "folder", MimeType: "application/vnd.google-apps.folder", MD5Checksum: "same"},
		nil,
	}

	groups := GroupDuplicateFiles(files)
	if len(groups) != 1 {
		t.Fatalf("group count = %d, want 1: %+v", len(groups), groups)
	}
	if groups[0].MD5Checksum != "same" || groups[0].Size != 12 || len(groups[0].Files) != 2 {
		t.Fatalf("unexpected duplicate group: %+v", groups[0])
	}
	if groups[0].Files[0].ID != "a" || groups[0].Files[1].ID != "b" {
		t.Fatalf("files are not ordered deterministically: %+v", groups[0].Files)
	}
}

func TestFindDuplicatesPaginatesToConfiguredBound(t *testing.T) {
	requestCount := 0
	manager, _ := newTestManager(t, func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if r.Method != http.MethodGet {
			t.Errorf("duplicate scan made mutating request %s %s", r.Method, r.URL.Path)
		}
		if r.URL.Path != "/drive/v3/files" {
			t.Errorf("unexpected endpoint %q", r.URL.Path)
		}
		query, _ := url.ParseQuery(r.URL.RawQuery)
		if query.Get("pageSize") == "" {
			t.Error("pageSize query parameter is missing")
		}
		if query.Get("pageToken") == "" {
			writeJSON(t, w, http.StatusOK, map[string]interface{}{
				"nextPageToken": "next",
				"files": []map[string]interface{}{
					{"id": "a", "name": "a.txt", "mimeType": "text/plain", "size": "12", "md5Checksum": "same"},
					{"id": "b", "name": "b.txt", "mimeType": "text/plain", "size": "12", "md5Checksum": "same"},
				},
			})
			return
		}
		if query.Get("pageToken") != "next" {
			t.Errorf("pageToken = %q, want next", query.Get("pageToken"))
		}
		writeJSON(t, w, http.StatusOK, map[string]interface{}{
			"nextPageToken": "more",
			"files": []map[string]interface{}{
				{"id": "c", "name": "c.txt", "mimeType": "text/plain", "size": "12", "md5Checksum": "same"},
			},
		})
	})

	result, err := manager.FindDuplicates(context.Background(), &types.RequestContext{}, DuplicateOptions{
		PageSize: 2,
		MaxFiles: 3,
	})
	if err != nil {
		t.Fatalf("FindDuplicates() error = %v", err)
	}
	if requestCount != 2 {
		t.Fatalf("request count = %d, want 2", requestCount)
	}
	if result.ScannedFiles != 3 || !result.Truncated {
		t.Fatalf("unexpected scan summary: %+v", result)
	}
	if len(result.Groups) != 1 || len(result.Groups[0].Files) != 3 {
		t.Fatalf("unexpected duplicate groups: %+v", result.Groups)
	}
}
