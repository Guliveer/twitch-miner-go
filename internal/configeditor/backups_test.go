package configeditor

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSaveRawCreatesPrivateBackupBeforeReplacement(t *testing.T) {
	srv, dir := newTestServer(t)
	writeYAML(t, dir, "alice", "streamers:\n  - username: old-channel\n")
	path := filepath.Join(dir, "alice.yaml")
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := srv.saveRaw("alice", map[string]any{
		"streamers": []any{map[string]any{"username": "new-channel"}},
	}); err != nil {
		t.Fatalf("saving config: %v", err)
	}

	backups, err := srv.listBackupFiles("alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 {
		t.Fatalf("expected one backup, got %d", len(backups))
	}
	backupPath := filepath.Join(srv.backupDir("alice"), backups[0].Name())
	backup, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(backup), "old-channel") {
		t.Fatalf("backup does not contain previous config: %s", backup)
	}
	backupInfo, err := os.Stat(backupPath)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if backupInfo.Mode().Perm() != 0o600 {
			t.Fatalf("expected private backup permissions 0600, got %o", backupInfo.Mode().Perm())
		}
		if after.Mode().Perm() != before.Mode().Perm() {
			t.Fatalf("expected config permissions to be preserved: before=%o after=%o", before.Mode().Perm(), after.Mode().Perm())
		}
	}
	configTemps, err := filepath.Glob(filepath.Join(dir, "alice-*.tmp"))
	if err != nil || len(configTemps) != 0 {
		t.Fatalf("unexpected config temp files after atomic save: %v (%v)", configTemps, err)
	}
	backupTemps, err := filepath.Glob(filepath.Join(srv.backupDir("alice"), ".backup-*.tmp"))
	if err != nil || len(backupTemps) != 0 {
		t.Fatalf("unexpected backup temp files after atomic save: %v (%v)", backupTemps, err)
	}
}

func TestBackupRetentionIsBounded(t *testing.T) {
	srv, dir := newTestServer(t)
	writeYAML(t, dir, "alice", "streamers:\n  - username: initial\n")
	for i := 0; i < backupRetention+3; i++ {
		cfg := map[string]any{
			"streamers": []any{map[string]any{"username": "channel"}},
			"revision":  i,
		}
		if err := srv.saveRaw("alice", cfg); err != nil {
			t.Fatalf("saving revision %d: %v", i, err)
		}
	}
	backups, err := srv.listBackupFiles("alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != backupRetention {
		t.Fatalf("expected %d retained backups, got %d", backupRetention, len(backups))
	}
}

func TestRestoreBackupPreservesPreviousVersionAndCreatesRecoveryPoint(t *testing.T) {
	srv, dir := newTestServer(t)
	writeYAML(t, dir, "alice", "streamers:\n  - username: old-channel\nnotifications:\n  telegram:\n    token: old-secret\n")
	if err := srv.saveRaw("alice", map[string]any{
		"streamers":     []any{map[string]any{"username": "new-channel"}},
		"proxy":         "socks5://new-user:new-password@127.0.0.1:1080",
		"notifications": map[string]any{"telegram": map[string]any{"token": "new-secret"}},
	}); err != nil {
		t.Fatal(err)
	}
	backups, err := srv.listBackupFiles("alice")
	if err != nil || len(backups) != 1 {
		t.Fatalf("expected one backup, got %d, err=%v", len(backups), err)
	}

	response := apiRequest(t, srv, http.MethodPost, "/api/accounts/alice/backups/"+strings.TrimSuffix(backups[0].Name(), ".yaml")+"/restore", nil)
	if response.Code != http.StatusOK {
		t.Fatalf("expected restore 200, got %d: %s", response.Code, response.Body.String())
	}
	current, err := os.ReadFile(filepath.Join(dir, "alice.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(current), "old-channel") || !strings.Contains(string(current), "old-secret") {
		t.Fatalf("expected old config and secret to be restored, got %s", current)
	}
	backups, err = srv.listBackupFiles("alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 2 {
		t.Fatalf("restore should create a recovery point for the replaced config, got %d backups", len(backups))
	}
}

func TestInvalidBackupRestoreDoesNotChangeCurrentConfig(t *testing.T) {
	srv, dir := newTestServer(t)
	writeYAML(t, dir, "alice", "streamers:\n  - username: current-channel\n")
	if err := srv.createBackup("alice", []byte("::: invalid yaml")); err != nil {
		t.Fatal(err)
	}
	backups, err := srv.listBackupFiles("alice")
	if err != nil || len(backups) != 1 {
		t.Fatalf("expected one backup, got %d, err=%v", len(backups), err)
	}
	id := strings.TrimSuffix(backups[0].Name(), ".yaml")
	response := apiRequest(t, srv, http.MethodPost, "/api/accounts/alice/backups/"+id+"/restore", nil)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d: %s", response.Code, response.Body.String())
	}
	current, err := os.ReadFile(filepath.Join(dir, "alice.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(current), "current-channel") {
		t.Fatalf("invalid backup changed current config: %s", current)
	}
}

func TestBackupDiffDoesNotExposeSecrets(t *testing.T) {
	srv, dir := newTestServer(t)
	writeYAML(t, dir, "alice", "streamers:\n  - username: old-channel\nproxy: socks5://old-user:old-password@127.0.0.1:1080\nnotifications:\n  telegram:\n    token: old-secret-token\n")
	if err := srv.saveRaw("alice", map[string]any{
		"streamers": []any{map[string]any{"username": "new-channel"}},
		"notifications": map[string]any{
			"telegram": map[string]any{"token": "new-secret-token"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	backups, err := srv.listBackupFiles("alice")
	if err != nil || len(backups) != 1 {
		t.Fatalf("expected one backup, got %d, err=%v", len(backups), err)
	}
	id := strings.TrimSuffix(backups[0].Name(), ".yaml")
	response := apiRequest(t, srv, http.MethodGet, "/api/accounts/alice/backups/"+id, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	var out struct {
		Diff []string `json:"diff"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	diff := strings.Join(out.Diff, "\n")
	if strings.Contains(diff, "old-secret-token") || strings.Contains(diff, "new-secret-token") ||
		strings.Contains(diff, "old-password") || strings.Contains(diff, "new-password") {
		t.Fatalf("backup diff leaked a notification secret: %s", diff)
	}
	if !strings.Contains(diff, "old-channel") || !strings.Contains(diff, "new-channel") {
		t.Fatalf("expected diff to show config changes: %s", diff)
	}
}

func TestSaveRawAbortsWhenBackupCannotBeCreated(t *testing.T) {
	srv, dir := newTestServer(t)
	writeYAML(t, dir, "alice", "streamers:\n  - username: current-channel\n")
	if err := os.WriteFile(filepath.Join(dir, ".backups"), []byte("not-a-directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := srv.saveRaw("alice", map[string]any{
		"streamers": []any{map[string]any{"username": "new-channel"}},
	})
	if err == nil {
		t.Fatal("expected save to fail when a safe backup cannot be created")
	}
	current, readErr := os.ReadFile(filepath.Join(dir, "alice.yaml"))
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !strings.Contains(string(current), "current-channel") {
		t.Fatalf("failed backup attempt overwrote current config: %s", current)
	}
}

func TestInvalidConfigBackupRestoreDoesNotChangeCurrentConfig(t *testing.T) {
	srv, dir := newTestServer(t)
	writeYAML(t, dir, "alice", "streamers:\n  - username: current-channel\n")
	if err := srv.createBackup("alice", []byte("enabled: true\n")); err != nil {
		t.Fatal(err)
	}
	backups, err := srv.listBackupFiles("alice")
	if err != nil || len(backups) != 1 {
		t.Fatalf("expected one backup, got %d, err=%v", len(backups), err)
	}
	id := strings.TrimSuffix(backups[0].Name(), ".yaml")
	response := apiRequest(t, srv, http.MethodPost, "/api/accounts/alice/backups/"+id+"/restore", nil)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d: %s", response.Code, response.Body.String())
	}
	current, err := os.ReadFile(filepath.Join(dir, "alice.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(current), "current-channel") {
		t.Fatalf("invalid config backup changed current config: %s", current)
	}
}

func TestBackupHistoryEndpointListsVersionsNewestFirst(t *testing.T) {
	srv, dir := newTestServer(t)
	writeYAML(t, dir, "alice", "streamers:\n  - username: initial\n")
	for _, username := range []string{"second", "third"} {
		if err := srv.saveRaw("alice", map[string]any{
			"streamers": []any{map[string]any{"username": username}},
		}); err != nil {
			t.Fatal(err)
		}
	}
	response := apiRequest(t, srv, http.MethodGet, "/api/accounts/alice/backups", nil)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	var backups []backupInfo
	if err := json.Unmarshal(response.Body.Bytes(), &backups); err != nil {
		t.Fatal(err)
	}
	if len(backups) != 2 {
		t.Fatalf("expected two backups, got %d", len(backups))
	}
	if backups[0].CreatedAt.Before(backups[1].CreatedAt) {
		t.Fatalf("expected newest backup first, got %+v", backups)
	}
}

func TestUnifiedLineDiffBoundsLargeInputs(t *testing.T) {
	current := strings.Repeat("current-line\n", 1200)
	backup := strings.Repeat("backup-line\n", 1200)

	diff := unifiedLineDiff(current, backup)
	if len(diff) != 3 || diff[2] != "(diff omitted: configuration exceeds the in-memory diff limit)" {
		t.Fatalf("expected a bounded diff response, got %d lines: %v", len(diff), diff)
	}
}
