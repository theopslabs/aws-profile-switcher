package profile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixture(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSetDefaultSwapAndRestore(t *testing.T) {
	dir := t.TempDir()
	paths := Paths{
		Config:      filepath.Join(dir, "config"),
		Credentials: filepath.Join(dir, "credentials"),
	}
	statePath := filepath.Join(dir, "state", "default.json")

	cfgInit := `# AWS config
[profile dev] # dev comment
region = us-west-2

[profile prod]
region = ap-southeast-1
s3 =
  max_concurrent_requests = 10

[sso-session corp]
sso_start_url = https://corp.awsapps.com/start
`
	credsInit := `[dev]
aws_access_key_id = AKIADEV
aws_secret_access_key = secretdev
`
	writeFixture(t, paths.Config, cfgInit, 0o644)
	writeFixture(t, paths.Credentials, credsInit, 0o600)

	// 1. Promote dev -> default (no existing [default]).
	res, err := SetDefault(paths, statePath, "dev")
	if err != nil {
		t.Fatalf("SetDefault(dev): %v", err)
	}
	if res.Target != "dev" || res.RestoredFrom != "" || res.BackedUpAs != "" {
		t.Fatalf("unexpected result: %+v", res)
	}

	gotCfg := readText(t, paths.Config)
	if !strings.Contains(gotCfg, "[default] # dev comment\nregion = us-west-2") {
		t.Errorf("config did not promote dev to default:\n%s", gotCfg)
	}
	if strings.Contains(gotCfg, "[profile dev]") {
		t.Errorf("config still contains [profile dev]:\n%s", gotCfg)
	}
	if !strings.Contains(gotCfg, "[sso-session corp]") || !strings.Contains(gotCfg, "  max_concurrent_requests = 10") {
		t.Errorf("config lost non-profile or nested content:\n%s", gotCfg)
	}

	gotCreds := readText(t, paths.Credentials)
	if !strings.Contains(gotCreds, "[default]\naws_access_key_id = AKIADEV") {
		t.Errorf("credentials did not promote dev to default:\n%s", gotCreds)
	}
	info, err := os.Stat(paths.Credentials)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("credentials mode = %o, want 0600", info.Mode().Perm())
	}

	orig, err := LoadDefaultOriginal(statePath, paths)
	if err != nil || orig != "dev" {
		t.Fatalf("LoadDefaultOriginal = %q, %v; want dev", orig, err)
	}

	// 2. Promote prod -> default: dev must be restored to [profile dev] / [dev].
	res, err = SetDefault(paths, statePath, "prod")
	if err != nil {
		t.Fatalf("SetDefault(prod): %v", err)
	}
	if res.Target != "prod" || res.RestoredFrom != "dev" || res.BackedUpAs != "" {
		t.Fatalf("unexpected result: %+v", res)
	}

	gotCfg = readText(t, paths.Config)
	if !strings.Contains(gotCfg, "[profile dev] # dev comment\nregion = us-west-2") {
		t.Errorf("dev was not restored in config:\n%s", gotCfg)
	}
	if !strings.Contains(gotCfg, "[default]\nregion = ap-southeast-1") {
		t.Errorf("prod was not promoted in config:\n%s", gotCfg)
	}

	gotCreds = readText(t, paths.Credentials)
	if !strings.Contains(gotCreds, "[dev]\naws_access_key_id = AKIADEV") || strings.Contains(gotCreds, "[default]") {
		t.Errorf("dev was not restored in credentials:\n%s", gotCreds)
	}

	// 3. Switch back to dev -> default: prod must be restored to [profile prod].
	res, err = SetDefault(paths, statePath, "dev")
	if err != nil {
		t.Fatalf("SetDefault(dev again): %v", err)
	}
	if res.Target != "dev" || res.RestoredFrom != "prod" {
		t.Fatalf("unexpected result: %+v", res)
	}
	gotCfg = readText(t, paths.Config)
	if !strings.Contains(gotCfg, "[profile prod]\nregion = ap-southeast-1") {
		t.Errorf("prod was not restored in config:\n%s", gotCfg)
	}
	if !strings.Contains(gotCfg, "[default] # dev comment") {
		t.Errorf("dev was not promoted back in config:\n%s", gotCfg)
	}
}

func TestSetDefaultPreservesUntrackedDefault(t *testing.T) {
	dir := t.TempDir()
	paths := Paths{
		Config:      filepath.Join(dir, "config"),
		Credentials: filepath.Join(dir, "credentials"),
	}
	statePath := filepath.Join(dir, "default.json")

	writeFixture(t, paths.Config, "[default]\nregion = us-east-1\n\n[profile dev]\nregion = us-west-2\n", 0o600)
	writeFixture(t, paths.Credentials, "[default]\naws_access_key_id = AKIADEF\n\n[dev]\naws_access_key_id = AKIADEV\n", 0o600)

	res, err := SetDefault(paths, statePath, "dev")
	if err != nil {
		t.Fatalf("SetDefault: %v", err)
	}
	if res.BackedUpAs != "default-original" || res.RestoredFrom != "" {
		t.Fatalf("unexpected result: %+v", res)
	}

	gotCfg := readText(t, paths.Config)
	if !strings.Contains(gotCfg, "[profile default-original]\nregion = us-east-1") {
		t.Errorf("config missing backup:\n%s", gotCfg)
	}
	if !strings.Contains(gotCfg, "[default]\nregion = us-west-2") {
		t.Errorf("config missing promoted default:\n%s", gotCfg)
	}

	gotCreds := readText(t, paths.Credentials)
	if !strings.Contains(gotCreds, "[default-original]\naws_access_key_id = AKIADEF") {
		t.Errorf("credentials missing backup:\n%s", gotCreds)
	}
	if !strings.Contains(gotCreds, "[default]\naws_access_key_id = AKIADEV") {
		t.Errorf("credentials missing promoted default:\n%s", gotCreds)
	}
}

func TestSetDefaultBackupAndRestoreCollision(t *testing.T) {
	dir := t.TempDir()
	paths := Paths{
		Config:      filepath.Join(dir, "config"),
		Credentials: filepath.Join(dir, "none"),
	}
	statePath := filepath.Join(dir, "default.json")

	// Pre-existing [default-original] forces backup suffix -2.
	writeFixture(t, paths.Config, "[default]\nregion = us-east-1\n[profile default-original]\nregion = eu-west-1\n[profile dev]\nregion = us-west-2\n", 0o600)
	res, err := SetDefault(paths, statePath, "dev")
	if err != nil {
		t.Fatal(err)
	}
	if res.BackedUpAs != "default-original-2" {
		t.Fatalf("BackedUpAs = %q, want default-original-2", res.BackedUpAs)
	}

	// Simulate manual addition of [profile dev] while dev is occupying [default].
	cur := readText(t, paths.Config)
	writeFixture(t, paths.Config, cur+"[profile dev]\nregion = ap-south-1\n[profile prod]\nregion = ap-southeast-1\n", 0o600)
	res, err = SetDefault(paths, statePath, "prod")
	if err != nil {
		t.Fatal(err)
	}
	if res.BackedUpAs != "dev-backup" {
		t.Fatalf("BackedUpAs = %q, want dev-backup", res.BackedUpAs)
	}
	gotCfg := readText(t, paths.Config)
	if !strings.Contains(gotCfg, "[profile dev-backup]\nregion = us-west-2") {
		t.Errorf("colliding restore not backed up:\n%s", gotCfg)
	}
}

func TestSetDefaultAlreadyDefaultAndErrors(t *testing.T) {
	dir := t.TempDir()
	paths := Paths{
		Config:      filepath.Join(dir, "config"),
		Credentials: filepath.Join(dir, "none"),
	}
	statePath := filepath.Join(dir, "default.json")
	origCfg := "[default]\nregion = us-east-1\n"
	writeFixture(t, paths.Config, origCfg, 0o600)

	res, err := SetDefault(paths, statePath, "default")
	if err != nil {
		t.Fatalf("SetDefault(default): %v", err)
	}
	if res.Target != "default" {
		t.Errorf("Target = %q, want default", res.Target)
	}
	if got := readText(t, paths.Config); got != origCfg {
		t.Errorf("config modified on no-op:\n%s", got)
	}

	if _, err := SetDefault(paths, statePath, "missing"); err == nil {
		t.Error("expected error for unknown profile")
	}
	if _, err := SetDefault(paths, statePath, "  "); err == nil {
		t.Error("expected error for empty profile")
	}
}

func TestRenameProfileSectionPreservesCRLFAndNoTrailingNewline(t *testing.T) {
	in := "[profile dev]\r\nregion = us-west-2\r\ns3 =\r\n  [not-a-section] = 1\r\n[profile prod]\r\nregion = us-east-1"
	got := string(renameProfileSection([]byte(in), true, "dev", "default"))
	want := "[default]\r\nregion = us-west-2\r\ns3 =\r\n  [not-a-section] = 1\r\n[profile prod]\r\nregion = us-east-1"
	if got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestDefaultStatePath(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "/tmp/xdg-state")
	got, err := DefaultStatePath()
	if err != nil || got != filepath.Join("/tmp/xdg-state", "awsp", "default.json") {
		t.Errorf("DefaultStatePath with XDG = %q, %v", got, err)
	}

	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("HOME", "/tmp/test-home")
	got, err = DefaultStatePath()
	if err != nil || got != filepath.Join("/tmp/test-home", ".local", "state", "awsp", "default.json") {
		t.Errorf("DefaultStatePath without XDG = %q, %v", got, err)
	}
}
