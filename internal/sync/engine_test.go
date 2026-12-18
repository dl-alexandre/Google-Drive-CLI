package sync

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/dl-alexandre/gdrv/internal/api"
	"github.com/dl-alexandre/gdrv/internal/logging"
	"github.com/dl-alexandre/gdrv/internal/sync/diff"
	"github.com/dl-alexandre/gdrv/internal/sync/index"
	"github.com/dl-alexandre/gdrv/internal/types"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

func TestInitialPlanGetsChangeTokenBeforeFullScan(t *testing.T) {
	var requests []string
	server, engine, cfg, reqCtx := newSyncEngineFixture(t, "", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/drive/v3/changes/startPageToken":
			requests = append(requests, "token")
			writeSyncJSON(t, w, map[string]string{"startPageToken": "snapshot-token"})
		case "/drive/v3/files":
			requests = append(requests, "scan")
			writeSyncJSON(t, w, map[string]interface{}{"files": []interface{}{}})
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	})
	defer server.Close()

	plan, err := engine.Plan(context.Background(), cfg, Options{Mode: diff.ModeBidirectional, UseChanges: true}, reqCtx)
	if err != nil {
		t.Fatalf("Plan() error = %v", err)
	}
	if plan.ChangeToken != "snapshot-token" {
		t.Fatalf("change token = %q, want snapshot-token", plan.ChangeToken)
	}
	if !reflect.DeepEqual(requests, []string{"token", "scan"}) {
		t.Fatalf("request order = %v, want token then scan", requests)
	}
}

func TestPlanFallsBackToFreshSnapshotWhenChangeTokenExpires(t *testing.T) {
	var requests []string
	server, engine, cfg, reqCtx := newSyncEngineFixture(t, "expired-token", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/drive/v3/changes":
			requests = append(requests, "changes")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusGone)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"error": map[string]interface{}{
					"code":    http.StatusGone,
					"message": "Page token expired",
					"errors":  []map[string]string{{"domain": "global", "reason": "pageTokenExpired", "message": "Page token expired"}},
				},
			})
		case "/drive/v3/changes/startPageToken":
			requests = append(requests, "token")
			writeSyncJSON(t, w, map[string]string{"startPageToken": "fresh-token"})
		case "/drive/v3/files":
			requests = append(requests, "scan")
			writeSyncJSON(t, w, map[string]interface{}{"files": []interface{}{}})
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	})
	defer server.Close()

	plan, err := engine.Plan(context.Background(), cfg, Options{Mode: diff.ModeBidirectional, UseChanges: true}, reqCtx)
	if err != nil {
		t.Fatalf("Plan() error = %v", err)
	}
	if plan.ChangeToken != "fresh-token" {
		t.Fatalf("change token = %q, want fresh-token", plan.ChangeToken)
	}
	if !reflect.DeepEqual(requests, []string{"changes", "token", "scan"}) {
		t.Fatalf("request order = %v, want changes then fresh token then scan", requests)
	}
}

func newSyncEngineFixture(t *testing.T, changeToken string, handler http.HandlerFunc) (*httptest.Server, *Engine, index.SyncConfig, *types.RequestContext) {
	t.Helper()
	localRoot := t.TempDir()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	service, err := drive.NewService(context.Background(),
		option.WithEndpoint(server.URL+"/drive/v3/"),
		option.WithHTTPClient(server.Client()),
	)
	if err != nil {
		t.Fatalf("create Drive service: %v", err)
	}
	client := api.NewClient(service, 0, 0, logging.NewNoOpLogger())
	db, err := index.Open(filepath.Join(t.TempDir(), "index.db"))
	if err != nil {
		t.Fatalf("open sync index: %v", err)
	}
	cfg := index.SyncConfig{
		ID:              "config1",
		LocalRoot:       localRoot,
		RemoteRootID:    "root",
		ConflictPolicy:  "rename-both",
		Direction:       "bidirectional",
		LastChangeToken: changeToken,
	}
	if err := db.UpsertConfig(context.Background(), cfg); err != nil {
		_ = db.Close()
		t.Fatalf("save sync config: %v", err)
	}
	engine := NewEngine(client, db)
	t.Cleanup(func() {
		if err := engine.Close(); err != nil {
			t.Errorf("close sync engine: %v", err)
		}
	})
	reqCtx := api.NewRequestContext("default", "", types.RequestTypeListOrSearch)
	return server, engine, cfg, reqCtx
}

func writeSyncJSON(t *testing.T, w http.ResponseWriter, payload interface{}) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		t.Errorf("write fixture JSON: %v", err)
	}
}
