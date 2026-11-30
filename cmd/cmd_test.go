package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/theopslabs/aws-profile-switcher/internal/shell"
)

// setup points awsp at fixture files and an isolated HOME / eval file.
func setup(t *testing.T) (evalFile string) {
	t.Helper()
	abs, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(abs, "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(abs, "credentials"))
	for _, v := range []string{envProfile, envRegion, envDefaultRegion, "AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN"} {
		unsetenv(t, v)
	}
	t.Setenv(shell.EnvShell, "bash")
	evalFile = filepath.Join(t.TempDir(), "eval")
	t.Setenv(shell.EnvEvalFile, evalFile)
	return evalFile
}

// unsetenv removes v for the duration of the test (t.Setenv restores it after).
func unsetenv(t *testing.T, v string) {
	t.Helper()
	t.Setenv(v, "")
	if err := os.Unsetenv(v); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	root := newRootCmd(BuildInfo{Version: "1.2.3", Commit: "abc", Date: "today"})
	var out, errb bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errb)
	root.SetArgs(args)
	err = root.Execute()
	return out.String(), errb.String(), err
}

func readEval(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(b)
}

func TestSwitchWithRegion(t *testing.T) {
	ev := setup(t)
	stdout, stderr, err := run(t, "dev", "--no-verify", "--no-login")
	if err != nil {
		t.Fatal(err)
	}
	want := "export AWS_PROFILE='dev'\nexport AWS_REGION='us-west-2'\nexport AWS_DEFAULT_REGION='us-west-2'\n"
	if got := readEval(t, ev); got != want {
		t.Errorf("eval = %q, want %q", got, want)
	}
	if stdout != "" {
		t.Errorf("stdout must be empty when eval file is used, got %q", stdout)
	}
	if !strings.Contains(stderr, "switched to dev") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestSwitchRegionOverrideAndNoRegion(t *testing.T) {
	ev := setup(t)
	if _, _, err := run(t, "use", "dev", "-r", "eu-west-1", "--no-verify"); err != nil {
		t.Fatal(err)
	}
	if got := readEval(t, ev); !strings.Contains(got, "export AWS_REGION='eu-west-1'") {
		t.Errorf("override not applied: %q", got)
	}

	// "tool" has no region: previous region vars must be cleared.
	if _, _, err := run(t, "tool", "--no-verify"); err != nil {
		t.Fatal(err)
	}
	if got := readEval(t, ev); !strings.Contains(got, "unset AWS_REGION\nunset AWS_DEFAULT_REGION") {
		t.Errorf("region not unset: %q", got)
	}
}

func TestSwitchClearsStaticCredentials(t *testing.T) {
	ev := setup(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAEXAMPLE")
	_, stderr, err := run(t, "dev", "--no-verify")
	if err != nil {
		t.Fatal(err)
	}
	if got := readEval(t, ev); !strings.Contains(got, "unset AWS_ACCESS_KEY_ID") {
		t.Errorf("static creds not cleared: %q", got)
	}
	if strings.Contains(stderr, "AKIAEXAMPLE") {
		t.Error("secret value leaked to stderr")
	}
}

func TestSwitchUnknownProfile(t *testing.T) {
	ev := setup(t)
	if _, _, err := run(t, "nope", "--no-verify"); err == nil {
		t.Fatal("expected error")
	}
	if got := readEval(t, ev); got != "" {
		t.Errorf("nothing should be written on error, got %q", got)
	}
}

func TestSwitchInvalidRegion(t *testing.T) {
	setup(t)
	if _, _, err := run(t, "dev", "-r", "mars-1; rm -rf /", "--no-verify"); err == nil {
		t.Fatal("expected invalid region error")
	}
}

func TestSwitchStdoutFallback(t *testing.T) {
	setup(t)
	unsetenv(t, shell.EnvEvalFile)
	stdout, _, err := run(t, "dev", "--no-verify")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stdout, "export AWS_PROFILE='dev'") {
		t.Errorf("stdout = %q", stdout)
	}
}

func TestSwitchFish(t *testing.T) {
	ev := setup(t)
	t.Setenv(shell.EnvShell, "fish")
	if _, _, err := run(t, "dev", "--no-verify"); err != nil {
		t.Fatal(err)
	}
	if got := readEval(t, ev); !strings.HasPrefix(got, "set -gx AWS_PROFILE 'dev'\n") {
		t.Errorf("eval = %q", got)
	}
}

func TestRegionAndUnset(t *testing.T) {
	ev := setup(t)
	if _, _, err := run(t, "region", "ap-southeast-1"); err != nil {
		t.Fatal(err)
	}
	if got := readEval(t, ev); got != "export AWS_REGION='ap-southeast-1'\nexport AWS_DEFAULT_REGION='ap-southeast-1'\n" {
		t.Errorf("region eval = %q", got)
	}
	if _, _, err := run(t, "region", "bogus"); err == nil {
		t.Error("expected invalid region error")
	}
	if _, _, err := run(t, "unset"); err != nil {
		t.Fatal(err)
	}
	if got := readEval(t, ev); got != "unset AWS_PROFILE\nunset AWS_REGION\nunset AWS_DEFAULT_REGION\n" {
		t.Errorf("unset eval = %q", got)
	}
}

func TestList(t *testing.T) {
	setup(t)
	t.Setenv(envProfile, "dev")
	stdout, _, err := run(t, "list")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"* dev", "prod-admin", "sso", "111111111111 / AdministratorAccess"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("list output missing %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "AKIA") || strings.Contains(stdout, "secret") {
		t.Error("list leaked credentials")
	}
	names, _, _ := run(t, "list", "--names")
	if names != "default\ndev\nlegacy-sso\nprod-admin\nprod-readonly\ntool\n" {
		t.Errorf("names = %q", names)
	}
}

func TestPrompt(t *testing.T) {
	setup(t)
	if out, _, _ := run(t, "prompt"); out != "" {
		t.Errorf("prompt with no profile = %q, want empty", out)
	}
	t.Setenv(envProfile, "dev")
	t.Setenv(envRegion, "us-west-2")
	if out, _, _ := run(t, "prompt"); out != "dev@us-west-2\n" {
		t.Errorf("prompt = %q", out)
	}
	if out, _, _ := run(t, "prompt", "--no-region"); out != "dev\n" {
		t.Errorf("prompt --no-region = %q", out)
	}
}

func TestCurrentNoVerify(t *testing.T) {
	setup(t)
	t.Setenv(envProfile, "dev")
	out, _, err := run(t, "current", "--no-verify")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Profile: dev") || strings.Contains(out, "Account") {
		t.Errorf("current = %q", out)
	}
}

func TestLoginRejectsNonSSO(t *testing.T) {
	setup(t)
	if _, _, err := run(t, "login", "dev"); err == nil || !strings.Contains(err.Error(), "does not use AWS SSO") {
		t.Errorf("err = %v", err)
	}
}

func TestInitAndVersion(t *testing.T) {
	setup(t)
	for _, sh := range []string{"bash", "zsh", "fish"} {
		out, _, err := run(t, "init", sh)
		if err != nil {
			t.Fatalf("init %s: %v", sh, err)
		}
		if !strings.Contains(out, "awsp") || !strings.Contains(out, shell.EnvEvalFile) {
			t.Errorf("init %s output unexpected:\n%s", sh, out)
		}
	}
	if _, _, err := run(t, "init", "tcsh"); err == nil {
		t.Error("expected error for unsupported shell")
	}
	out, _, _ := run(t, "version")
	if out != "awsp 1.2.3 (commit abc, built today)\n" {
		t.Errorf("version = %q", out)
	}
}
