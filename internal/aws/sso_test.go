package aws

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/theopslabs/aws-profile-switcher/internal/profile"
)

func writeToken(t *testing.T, dir string, p profile.Profile, body string) {
	t.Helper()
	path, err := ssoCacheFile(dir, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSSOCacheFileName(t *testing.T) {
	// The AWS CLI names the cache file sha1(sso_session).json.
	got, _ := ssoCacheFile("/c", profile.Profile{SSOSession: "corp"})
	if want := filepath.Join("/c", "ee0bfd2552fbd840c02cc48b6e823320543c450f.json"); got != want {
		t.Errorf("got %s want %s", got, want)
	}
	a, _ := ssoCacheFile("/c", profile.Profile{SSOSession: "corp", SSOStartURL: "https://x"})
	b, _ := ssoCacheFile("/c", profile.Profile{SSOSession: "corp"})
	if a != b {
		t.Error("sso_session should take precedence over start URL")
	}
	if _, err := ssoCacheFile("/c", profile.Profile{Name: "x"}); err == nil {
		t.Error("expected error for profile without SSO settings")
	}
}

func TestSSOTokenValid(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	p := profile.Profile{Name: "prod", SSOSession: "corp"}

	tests := []struct {
		name string
		body string // empty = no file
		want bool
	}{
		{"missing", "", false},
		{"valid RFC3339", `{"accessToken":"t","expiresAt":"2026-01-01T13:00:00Z"}`, true},
		{"valid legacy UTC", `{"accessToken":"t","expiresAt":"2026-01-01T13:00:00UTC"}`, true},
		{"expired", `{"accessToken":"t","expiresAt":"2026-01-01T11:00:00Z"}`, false},
		{"within skew", `{"accessToken":"t","expiresAt":"2026-01-01T12:00:30Z"}`, false},
		{"no token", `{"expiresAt":"2026-01-01T13:00:00Z"}`, false},
		{"corrupt", `not json`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.body != "" {
				writeToken(t, dir, p, tt.body)
			}
			got, err := SSOTokenValid(dir, p, now)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
