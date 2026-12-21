package configeditor

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type backupInfo struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	SizeBytes int64     `json:"size_bytes"`
}

func (s *Server) backupDir(name string) string {
	return filepath.Join(s.configDir, ".backups", name)
}

func (s *Server) backupPath(name, id string) (string, error) {
	if !validName.MatchString(name) || !validBackupID.MatchString(id) {
		return "", fmt.Errorf("invalid backup identifier")
	}
	return filepath.Join(s.backupDir(name), id+".yaml"), nil
}

func (s *Server) createBackup(name string, data []byte) error {
	dir := s.backupDir(name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}

	createdAt := time.Now().UTC()
	var id string
	var target string
	for {
		id = createdAt.Format("20060102T150405.000000000Z")
		target = filepath.Join(dir, id+".yaml")
		if _, err := os.Stat(target); os.IsNotExist(err) {
			break
		} else if err != nil {
			return err
		}
		createdAt = createdAt.Add(time.Nanosecond)
	}
	tmp, err := os.CreateTemp(dir, ".backup-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return err
	}
	return s.pruneBackups(name)
}

func (s *Server) listBackupFiles(name string) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(s.backupDir(name))
	if os.IsNotExist(err) {
		return []os.DirEntry{}, nil
	}
	if err != nil {
		return nil, err
	}
	filtered := make([]os.DirEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".yaml")
		if validBackupID.MatchString(id) {
			filtered = append(filtered, entry)
		}
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Name() > filtered[j].Name()
	})
	return filtered, nil
}

func (s *Server) pruneBackups(name string) error {
	entries, err := s.listBackupFiles(name)
	if err != nil {
		return err
	}
	if len(entries) > backupRetention {
		for _, entry := range entries[backupRetention:] {
			if err := os.Remove(filepath.Join(s.backupDir(name), entry.Name())); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}

func (s *Server) readBackup(name, id string) ([]byte, error) {
	path, err := s.backupPath(name, id)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func (s *Server) handleBackups(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !validName.MatchString(name) {
		sendError(w, http.StatusBadRequest, "invalid account name")
		return
	}
	if r.Method != http.MethodGet {
		sendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	entries, err := s.listBackupFiles(name)
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	backups := make([]backupInfo, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			sendError(w, http.StatusInternalServerError, err.Error())
			return
		}
		id := strings.TrimSuffix(entry.Name(), ".yaml")
		createdAt, err := time.Parse("20060102T150405.000000000Z", id)
		if err != nil {
			continue
		}
		backups = append(backups, backupInfo{ID: id, CreatedAt: createdAt, SizeBytes: info.Size()})
	}
	sendJSON(w, http.StatusOK, backups)
}

func (s *Server) handleBackup(w http.ResponseWriter, r *http.Request) {
	name, id := r.PathValue("name"), r.PathValue("id")
	if !validName.MatchString(name) || !validBackupID.MatchString(id) {
		sendError(w, http.StatusBadRequest, "invalid backup identifier")
		return
	}
	if r.Method != http.MethodGet {
		sendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	backupData, err := s.readBackup(name, id)
	if os.IsNotExist(err) {
		sendError(w, http.StatusNotFound, "backup not found")
		return
	}
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	current, err := os.ReadFile(s.configPath(name))
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	backupYAML, err := redactYAML(backupData)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "could not read backup configuration")
		return
	}
	currentYAML, err := redactYAML(current)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "could not read current configuration")
		return
	}
	sendJSON(w, http.StatusOK, map[string]any{
		"id": id,
		"diff": unifiedLineDiff(string(currentYAML), string(backupYAML)),
	})
}

func (s *Server) handleRestoreBackup(w http.ResponseWriter, r *http.Request) {
	name, id := r.PathValue("name"), r.PathValue("id")
	if !validName.MatchString(name) || !validBackupID.MatchString(id) {
		sendError(w, http.StatusBadRequest, "invalid backup identifier")
		return
	}
	if r.Method != http.MethodPost {
		sendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	data, err := s.readBackup(name, id)
	if os.IsNotExist(err) {
		sendError(w, http.StatusNotFound, "backup not found")
		return
	}
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var cfg map[string]any
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		sendError(w, http.StatusUnprocessableEntity, "backup contains invalid YAML")
		return
	}
	if errs := validateConfig(cfg); len(errs) > 0 {
		sendJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": errs})
		return
	}
	if err := s.saveRaw(name, cfg); err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	sendJSON(w, http.StatusOK, map[string]any{
		"name": name, "message": "Configuration restored",
	})
}

func redactYAML(data []byte) ([]byte, error) {
	var cfg map[string]any
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	redacted := stripSecrets(cfg)
	if proxy, ok := redacted["proxy"].(string); ok && proxy != "" {
		redacted["proxy"] = "<redacted>"
	}
	return yaml.Marshal(redacted)
}

const (
	maxDiffLines = 4096
	maxDiffCells = 1_000_000
)

func unifiedLineDiff(current, backup string) []string {
	before := strings.Split(strings.TrimSuffix(current, "\n"), "\n")
	after := strings.Split(strings.TrimSuffix(backup, "\n"), "\n")
	if current == "" {
		before = nil
	}
	if backup == "" {
		after = nil
	}
	// Bound the quadratic LCS allocation so large or malformed configuration
	// files cannot exhaust memory or overflow allocation-size calculations.
	if len(before) > maxDiffLines || len(after) > maxDiffLines ||
		len(before) > maxDiffCells/(len(after)+1) {
		return []string{"--- current", "+++ backup", "(diff omitted: configuration exceeds the in-memory diff limit)"}
	}
	lcs := make([][]int, len(before)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(after)+1)
	}
	for i := len(before) - 1; i >= 0; i-- {
		for j := len(after) - 1; j >= 0; j-- {
			if before[i] == after[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	diff := []string{"--- current", "+++ backup"}
	for i, j := 0, 0; i < len(before) || j < len(after); {
		if i < len(before) && j < len(after) && before[i] == after[j] {
			diff = append(diff, " "+before[i])
			i++
			j++
		} else if i < len(before) && (j == len(after) || lcs[i+1][j] >= lcs[i][j+1]) {
			diff = append(diff, "-"+before[i])
			i++
		} else {
			diff = append(diff, "+"+after[j])
			j++
		}
	}
	return diff
}
