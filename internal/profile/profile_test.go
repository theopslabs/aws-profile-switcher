package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func fixturePaths() Paths {
	return Paths{
		Config:      filepath.Join("testdata", "config"),
		Credentials: filepath.Join("testdata", "credentials"),
	}
}

func TestLoad(t *testing.T) {
	profiles, err := Load(fixturePaths())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	wantNames := []string{"default", "dev", "legacy-sso", "prod-admin", "prod-readonly", "tool"}
	if len(profiles) != len(wantNames) {
		t.Fatalf("got %d profiles, want %d: %+v", len(profiles), len(wantNames), profiles)
	}
	for i, n := range wantNames {
		if profiles[i].Name != n {
			t.Errorf("profiles[%d] = %q, want %q (sorted)", i, profiles[i].Name, n)
		}
	}

	tests := []struct {
		name       string
		wantType   Type
		wantRegion string
		wantStart  string
		wantSource string
		inConfig   bool
		inCreds    bool
	}{
		{"default", TypeKeys, "us-east-1", "", "", true, true},
		{"dev", TypeKeys, "us-west-2", "", "", false, true},
		{"legacy-sso", TypeSSO, "", "https://legacy.awsapps.com/start", "", true, false},
		{"prod-admin", TypeSSO, "ap-southeast-1", "https://corp.awsapps.com/start", "", true, false},
		{"prod-readonly", TypeRole, "ap-southeast-1", "", "prod-admin", true, false},
		{"tool", TypeProcess, "", "", "", true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, ok := Find(profiles, tt.name)
			if !ok {
				t.Fatalf("profile %q not found", tt.name)
			}
			if p.Type != tt.wantType {
				t.Errorf("Type = %q, want %q", p.Type, tt.wantType)
			}
			if p.Region != tt.wantRegion {
				t.Errorf("Region = %q, want %q", p.Region, tt.wantRegion)
			}
			if p.SSOStartURL != tt.wantStart {
				t.Errorf("SSOStartURL = %q, want %q", p.SSOStartURL, tt.wantStart)
			}
			if p.SourceProfile != tt.wantSource {
				t.Errorf("SourceProfile = %q, want %q", p.SourceProfile, tt.wantSource)
			}
			if p.InConfig != tt.inConfig || p.InCredentials != tt.inCreds {
				t.Errorf("InConfig/InCredentials = %v/%v, want %v/%v", p.InConfig, p.InCredentials, tt.inConfig, tt.inCreds)
			}
		})
	}
}

func TestLoadIgnoresNonProfileSections(t *testing.T) {
	profiles, err := Load(fixturePaths())
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"corp", "sso-session corp", "local", "services local"} {
		if _, ok := Find(profiles, bad); ok {
			t.Errorf("section %q should not be a profile", bad)
		}
	}
}

func TestLoadMissingFiles(t *testing.T) {
	dir := t.TempDir()
	profiles, err := Load(Paths{
		Config:      filepath.Join(dir, "nope"),
		Credentials: filepath.Join(dir, "nope2"),
	})
	if err != nil {
		t.Fatalf("missing files should not error: %v", err)
	}
	if len(profiles) != 0 {
		t.Errorf("got %d profiles, want 0", len(profiles))
	}
}

func TestSSORoot(t *testing.T) {
	profiles, err := Load(fixturePaths())
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		want   string
		wantOK bool
	}{
		{"prod-admin", "prod-admin", true},
		{"prod-readonly", "prod-admin", true},
		{"dev", "", false},
		{"missing", "", false},
	}
	for _, tt := range tests {
		got, ok := SSORoot(profiles, tt.name)
		if ok != tt.wantOK || got.Name != tt.want {
			t.Errorf("SSORoot(%q) = %q,%v; want %q,%v", tt.name, got.Name, ok, tt.want, tt.wantOK)
		}
	}
}

func TestSSORootCycle(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config")
	data := "[profile a]\nrole_arn = arn:aws:iam::1:role/x\nsource_profile = b\n" +
		"[profile b]\nrole_arn = arn:aws:iam::1:role/y\nsource_profile = a\n"
	if err := os.WriteFile(cfg, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	profiles, err := Load(Paths{Config: cfg, Credentials: filepath.Join(dir, "none")})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := SSORoot(profiles, "a"); ok {
		t.Error("cycle should not resolve to an SSO profile")
	}
}

func TestDefaultPathsEnvOverride(t *testing.T) {
	t.Setenv("AWS_CONFIG_FILE", "/x/config")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/x/creds")
	p, err := DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	if p.Config != "/x/config" || p.Credentials != "/x/creds" {
		t.Errorf("got %+v", p)
	}
}
