package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/ini.v1"
)

// DefaultResult describes the changes made by SetDefault.
type DefaultResult struct {
	Target       string
	RestoredFrom string
	BackedUpAs   string
}

type defaultStateFile struct {
	Entries map[string]defaultEntry `json:"entries"`
}

type defaultEntry struct {
	OriginalName string `json:"original_name"`
}

type rawFile struct {
	data   []byte
	mode   fs.FileMode
	exists bool
}

// DefaultStatePath returns the path to the state file that tracks which
// profile currently occupies [default].
func DefaultStatePath() (string, error) {
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return filepath.Join(dir, "awsp", "default.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".local", "state", "awsp", "default.json"), nil
}

// LoadDefaultOriginal returns the original profile name currently stored as
// [default] for paths, or "" if none is recorded.
func LoadDefaultOriginal(statePath string, paths Paths) (string, error) {
	st, err := loadStateFile(statePath)
	if err != nil {
		return "", err
	}
	return st.Entries[stateKey(paths)].OriginalName, nil
}

// SetDefault promotes target to [default] in paths.Config and paths.Credentials.
// If [default] already exists and statePath records its original name, it is
// restored to that name first (or backed up if that name already exists).
// Any pre-existing untracked [default] is preserved under a backup name such
// as "default-original".
func SetDefault(paths Paths, statePath, target string) (DefaultResult, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return DefaultResult{}, errors.New("profile name cannot be empty")
	}

	profiles, err := Load(paths)
	if err != nil {
		return DefaultResult{}, err
	}
	if _, ok := Find(profiles, target); !ok {
		return DefaultResult{}, fmt.Errorf("profile %q not found", target)
	}
	if target == "default" {
		return DefaultResult{Target: "default"}, nil
	}

	cfgFile, err := readRawFile(paths.Config)
	if err != nil {
		return DefaultResult{}, fmt.Errorf("read config %s: %w", paths.Config, err)
	}
	credsFile, err := readRawFile(paths.Credentials)
	if err != nil {
		return DefaultResult{}, fmt.Errorf("read credentials %s: %w", paths.Credentials, err)
	}

	st, err := loadStateFile(statePath)
	if err != nil {
		return DefaultResult{}, err
	}

	newCfg := cfgFile.data
	newCreds := credsFile.data
	res := DefaultResult{Target: target}

	if _, hasDefault := Find(profiles, "default"); hasDefault {
		used := make(map[string]bool, len(profiles))
		for _, p := range profiles {
			used[p.Name] = true
		}

		trackedOrig := st.Entries[stateKey(paths)].OriginalName
		var restoreName string
		switch {
		case trackedOrig != "" && !used[trackedOrig]:
			restoreName = trackedOrig
			res.RestoredFrom = trackedOrig
		case trackedOrig != "":
			restoreName = uniqueBackupName(used, trackedOrig+"-backup")
			res.BackedUpAs = restoreName
		default:
			restoreName = uniqueBackupName(used, "default-original")
			res.BackedUpAs = restoreName
		}

		if cfgFile.exists {
			newCfg = renameProfileSection(newCfg, true, "default", restoreName)
		}
		if credsFile.exists {
			newCreds = renameProfileSection(newCreds, false, "default", restoreName)
		}
	}

	if cfgFile.exists {
		newCfg = renameProfileSection(newCfg, true, target, "default")
	}
	if credsFile.exists {
		newCreds = renameProfileSection(newCreds, false, target, "default")
	}

	cfgChanged := cfgFile.exists && !bytes.Equal(cfgFile.data, newCfg)
	credsChanged := credsFile.exists && !bytes.Equal(credsFile.data, newCreds)

	if cfgChanged {
		if err := writeFileAtomic(paths.Config, newCfg, cfgFile.mode); err != nil {
			return DefaultResult{}, fmt.Errorf("write config %s: %w", paths.Config, err)
		}
	}
	if credsChanged {
		if err := writeFileAtomic(paths.Credentials, newCreds, credsFile.mode); err != nil {
			if cfgChanged {
				_ = writeFileAtomic(paths.Config, cfgFile.data, cfgFile.mode)
			}
			return DefaultResult{}, fmt.Errorf("write credentials %s: %w", paths.Credentials, err)
		}
	}

	if st.Entries == nil {
		st.Entries = map[string]defaultEntry{}
	}
	st.Entries[stateKey(paths)] = defaultEntry{OriginalName: target}
	if err := saveStateFile(statePath, st); err != nil {
		if credsChanged {
			_ = writeFileAtomic(paths.Credentials, credsFile.data, credsFile.mode)
		}
		if cfgChanged {
			_ = writeFileAtomic(paths.Config, cfgFile.data, cfgFile.mode)
		}
		return DefaultResult{}, fmt.Errorf("save default profile state: %w", err)
	}

	return res, nil
}

func stateKey(p Paths) string {
	return filepath.Clean(p.Config) + "\x00" + filepath.Clean(p.Credentials)
}

func uniqueBackupName(used map[string]bool, base string) string {
	if !used[base] {
		return base
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s-%d", base, i)
		if !used[candidate] {
			return candidate
		}
	}
}

func readRawFile(path string) (rawFile, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return rawFile{}, nil
	}
	if err != nil {
		return rawFile{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return rawFile{}, err
	}
	return rawFile{
		data:   data,
		mode:   info.Mode().Perm(),
		exists: true,
	}, nil
}

func loadStateFile(path string) (defaultStateFile, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return defaultStateFile{}, nil
	}
	if err != nil {
		return defaultStateFile{}, fmt.Errorf("read default state %s: %w", path, err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return defaultStateFile{}, nil
	}
	var st defaultStateFile
	if err := json.Unmarshal(data, &st); err != nil {
		return defaultStateFile{}, fmt.Errorf("parse default state %s: %w", path, err)
	}
	return st, nil
}

func saveStateFile(path string, st defaultStateFile) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeFileAtomic(path, data, 0o600)
}

func writeFileAtomic(path string, data []byte, mode fs.FileMode) error {
	targetPath := path
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		targetPath = resolved
	}
	if mode == 0 {
		mode = 0o600
	}

	dir := filepath.Dir(targetPath)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(targetPath)+".awsp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// renameProfileSection rewrites matching INI section headers from oldName to
// newName while preserving all comments, formatting, line endings and nested values.
func renameProfileSection(data []byte, isConfig bool, oldName, newName string) []byte {
	src := string(data)
	var out strings.Builder
	out.Grow(len(src) + 16)

	isLastValueEmpty := false
	for len(src) > 0 {
		var line, nl string
		if idx := strings.IndexByte(src, '\n'); idx >= 0 {
			line = src[:idx]
			nl = "\n"
			src = src[idx+1:]
		} else {
			line = src
			src = ""
		}
		cr := ""
		if strings.HasSuffix(line, "\r") {
			line = line[:len(line)-1]
			cr = "\r"
		}

		if isLastValueEmpty && len(line) > 0 && (line[0] == ' ' || line[0] == '\t') {
			out.WriteString(line)
			out.WriteString(cr)
			out.WriteString(nl)
			continue
		}

		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == "" || trimmed[0] == '#' || trimmed[0] == ';' {
			out.WriteString(line)
			out.WriteString(cr)
			out.WriteString(nl)
			continue
		}

		if trimmed[0] == '[' {
			isLastValueEmpty = false
			if closeIdx := strings.LastIndexByte(trimmed, ']'); closeIdx > 0 {
				inner := trimmed[1:closeIdx]
				if name, ok := sectionProfileName(inner, isConfig); ok && name == oldName {
					leading := line[:len(line)-len(trimmed)]
					trailing := trimmed[closeIdx+1:]
					out.WriteString(leading)
					out.WriteByte('[')
					out.WriteString(formatProfileSection(newName, isConfig))
					out.WriteByte(']')
					out.WriteString(trailing)
					out.WriteString(cr)
					out.WriteString(nl)
					continue
				}
			}
			out.WriteString(line)
			out.WriteString(cr)
			out.WriteString(nl)
			continue
		}

		isLastValueEmpty = keyHasEmptyValue(trimmed)
		out.WriteString(line)
		out.WriteString(cr)
		out.WriteString(nl)
	}
	return []byte(out.String())
}

func sectionProfileName(inner string, isConfig bool) (string, bool) {
	if isConfig {
		return configProfileName(inner)
	}
	name := strings.TrimSpace(inner)
	if name == "" || name == ini.DefaultSection {
		return "", false
	}
	return name, true
}

func formatProfileSection(name string, isConfig bool) string {
	if isConfig && name != "default" {
		return "profile " + name
	}
	return name
}

func keyHasEmptyValue(trimmed string) bool {
	idx := strings.IndexAny(trimmed, "=:")
	if idx < 0 {
		return false
	}
	val := strings.TrimSpace(trimmed[idx+1:])
	if val == "" {
		return true
	}
	return val[0] == '#' || val[0] == ';'
}
