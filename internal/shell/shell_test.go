package shell

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for _, in := range []string{"bash", "ZSH", " fish "} {
		if _, err := Parse(in); err != nil {
			t.Errorf("Parse(%q): %v", in, err)
		}
	}
	if _, err := Parse("powershell"); err == nil {
		t.Error("Parse(powershell) should fail")
	}
}

func TestDetect(t *testing.T) {
	t.Setenv(EnvShell, "")
	t.Setenv("SHELL", "/usr/bin/fish")
	if got := Detect(); got != Fish {
		t.Errorf("Detect from $SHELL = %q, want fish", got)
	}
	t.Setenv(EnvShell, "zsh")
	if got := Detect(); got != Zsh {
		t.Errorf("Detect from $AWSP_SHELL = %q, want zsh", got)
	}
	t.Setenv(EnvShell, "")
	t.Setenv("SHELL", "/bin/tcsh")
	if got := Detect(); got != Bash {
		t.Errorf("Detect fallback = %q, want bash", got)
	}
}

func TestScript(t *testing.T) {
	tests := []struct {
		sh   Shell
		want string
	}{
		{Bash, "export AWS_PROFILE='it'\\''s'\nunset AWS_REGION\n"},
		{Zsh, "export AWS_PROFILE='it'\\''s'\nunset AWS_REGION\n"},
		{Fish, "set -gx AWS_PROFILE 'it\\'s'\nset -e AWS_REGION\n"},
	}
	for _, tt := range tests {
		s := NewScript(tt.sh)
		s.Export("AWS_PROFILE", "it's")
		s.Unset("AWS_REGION")
		if got := s.String(); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.sh, got, tt.want)
		}
	}
}

func TestExportInvalidNamePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic for invalid name")
		}
	}()
	NewScript(Bash).Export("A;rm -rf /", "x")
}

func TestWriteEvalFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "eval")
	t.Setenv(EnvEvalFile, f)
	s := NewScript(Bash)
	s.Export("X", "1")
	var stdout bytes.Buffer
	if err := s.Write(&stdout); err != nil {
		t.Fatal(err)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout should be empty when eval file is set, got %q", stdout.String())
	}
	data, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "export X='1'\n" {
		t.Errorf("eval file = %q", data)
	}
}

func TestWriteStdoutFallback(t *testing.T) {
	t.Setenv(EnvEvalFile, "")
	s := NewScript(Bash)
	s.Export("X", "1")
	var stdout bytes.Buffer
	if err := s.Write(&stdout); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "export X='1'\n" {
		t.Errorf("stdout = %q", stdout.String())
	}
}

// nasty values that must round-trip through a real shell unchanged.
var nasty = []string{
	"plain",
	"with space",
	"it's",
	`back\slash`,
	`$(touch /tmp/pwned)`,
	"`id`",
	`"double"`,
	"semi;colon && echo hi",
	"new\nline",
	"",
}

func TestQuotingRoundTrip(t *testing.T) {
	for _, sh := range Supported {
		bin, err := exec.LookPath(string(sh))
		if err != nil {
			t.Logf("skipping %s: not installed", sh)
			continue
		}
		for _, v := range nasty {
			s := NewScript(sh)
			s.Export("AWSP_TEST", v)
			script := s.String() + `printf '%s' "$AWSP_TEST"`
			out, err := exec.Command(bin, "-c", script).Output()
			if err != nil {
				t.Errorf("%s: value %q: %v", sh, v, err)
				continue
			}
			if string(out) != v {
				t.Errorf("%s: value %q round-tripped as %q", sh, v, out)
			}
		}
	}
}

func TestInitWrapperEndToEnd(t *testing.T) {
	// A fake binary that writes an export into the eval file, proving the
	// wrapper sources it into the calling shell.
	dir := t.TempDir()
	fake := filepath.Join(dir, "fake-awsp")
	body := "#!/bin/sh\nprintf \"export AWS_PROFILE='%s'\\n\" \"$1\" > \"$AWSP_EVAL_FILE\"\n"
	if err := os.WriteFile(fake, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, sh := range []Shell{Bash, Zsh} {
		bin, err := exec.LookPath(string(sh))
		if err != nil {
			t.Logf("skipping %s: not installed", sh)
			continue
		}
		wrapper, err := Init(sh, "awsp", fake)
		if err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(bin, "-c", wrapper+"\nawsp dev\nprintf '%s' \"$AWS_PROFILE\"").CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v: %s", sh, err, out)
		}
		if strings.TrimSpace(string(out)) != "dev" {
			t.Errorf("%s: AWS_PROFILE = %q, want dev", sh, out)
		}
	}
}

func TestInitUnsupported(t *testing.T) {
	if _, err := Init("csh", "awsp", "awsp-bin"); err == nil {
		t.Error("expected error")
	}
}
