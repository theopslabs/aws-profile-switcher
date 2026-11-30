// Package profile loads AWS named profiles from the shared config and
// credentials files and merges them into a single list.
package profile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/ini.v1"
)

// Type describes how a profile obtains credentials.
type Type string

const (
	TypeSSO     Type = "sso"
	TypeRole    Type = "role"
	TypeProcess Type = "process"
	TypeKeys    Type = "keys"
	TypeOther   Type = "config"
)

// Profile is a merged view of one named profile. It never contains secrets.
type Profile struct {
	Name          string
	Region        string
	Type          Type
	SSOStartURL   string
	SSOSession    string
	SSORegion     string
	SSOAccountID  string
	SSORoleName   string
	RoleARN       string
	SourceProfile string
	// InConfig / InCredentials report which file(s) define the profile.
	InConfig      bool
	InCredentials bool
}

// Paths holds the locations of the shared AWS files.
type Paths struct {
	Config      string
	Credentials string
}

// DefaultPaths resolves file locations the same way the AWS CLI does:
// $AWS_CONFIG_FILE / $AWS_SHARED_CREDENTIALS_FILE, else ~/.aws/{config,credentials}.
func DefaultPaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, fmt.Errorf("resolve home directory: %w", err)
	}
	p := Paths{
		Config:      filepath.Join(home, ".aws", "config"),
		Credentials: filepath.Join(home, ".aws", "credentials"),
	}
	if v := os.Getenv("AWS_CONFIG_FILE"); v != "" {
		p.Config = v
	}
	if v := os.Getenv("AWS_SHARED_CREDENTIALS_FILE"); v != "" {
		p.Credentials = v
	}
	return p, nil
}

// Load reads both files and returns the profiles sorted by name.
// A missing file is not an error; a malformed one is.
func Load(p Paths) ([]Profile, error) {
	byName := map[string]*Profile{}
	get := func(name string) *Profile {
		if pr, ok := byName[name]; ok {
			return pr
		}
		pr := &Profile{Name: name}
		byName[name] = pr
		return pr
	}

	cfg, err := loadINI(p.Config)
	if err != nil {
		return nil, fmt.Errorf("load config %s: %w", p.Config, err)
	}
	sessions := map[string]*ini.Section{}
	if cfg != nil {
		for _, sec := range cfg.Sections() {
			if name, ok := strings.CutPrefix(sec.Name(), "sso-session "); ok {
				sessions[strings.TrimSpace(name)] = sec
			}
		}
		for _, sec := range cfg.Sections() {
			name, ok := configProfileName(sec.Name())
			if !ok {
				continue
			}
			pr := get(name)
			pr.InConfig = true
			pr.Region = sec.Key("region").String()
			pr.SSOStartURL = sec.Key("sso_start_url").String()
			pr.SSORegion = sec.Key("sso_region").String()
			pr.SSOSession = sec.Key("sso_session").String()
			pr.SSOAccountID = sec.Key("sso_account_id").String()
			pr.SSORoleName = sec.Key("sso_role_name").String()
			pr.RoleARN = sec.Key("role_arn").String()
			pr.SourceProfile = sec.Key("source_profile").String()
			if pr.SSOSession != "" {
				if s, ok := sessions[pr.SSOSession]; ok {
					if pr.SSOStartURL == "" {
						pr.SSOStartURL = s.Key("sso_start_url").String()
					}
					if pr.SSORegion == "" {
						pr.SSORegion = s.Key("sso_region").String()
					}
				}
			}
			switch {
			case pr.SSOStartURL != "" || pr.SSOSession != "":
				pr.Type = TypeSSO
			case pr.RoleARN != "":
				pr.Type = TypeRole
			case sec.HasKey("credential_process"):
				pr.Type = TypeProcess
			}
		}
	}

	creds, err := loadINI(p.Credentials)
	if err != nil {
		return nil, fmt.Errorf("load credentials %s: %w", p.Credentials, err)
	}
	if creds != nil {
		for _, sec := range creds.Sections() {
			name := strings.TrimSpace(sec.Name())
			if name == ini.DefaultSection || name == "" {
				continue
			}
			pr := get(name)
			pr.InCredentials = true
			if pr.Type == "" {
				switch {
				case sec.HasKey("aws_access_key_id"):
					pr.Type = TypeKeys
				case sec.HasKey("credential_process"):
					pr.Type = TypeProcess
				case sec.HasKey("role_arn"):
					pr.Type = TypeRole
					pr.RoleARN = sec.Key("role_arn").String()
					pr.SourceProfile = sec.Key("source_profile").String()
				}
			}
			if pr.Region == "" {
				pr.Region = sec.Key("region").String()
			}
		}
	}

	out := make([]Profile, 0, len(byName))
	for _, pr := range byName {
		if pr.Type == "" {
			pr.Type = TypeOther
		}
		out = append(out, *pr)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Find returns the profile with the given name.
func Find(profiles []Profile, name string) (Profile, bool) {
	for _, p := range profiles {
		if p.Name == name {
			return p, true
		}
	}
	return Profile{}, false
}

// SSORoot follows the source_profile chain starting at name and returns the
// first SSO profile found, so role profiles that chain off SSO can trigger a login.
func SSORoot(profiles []Profile, name string) (Profile, bool) {
	seen := map[string]bool{}
	for name != "" && !seen[name] {
		seen[name] = true
		p, ok := Find(profiles, name)
		if !ok {
			return Profile{}, false
		}
		if p.Type == TypeSSO {
			return p, true
		}
		name = p.SourceProfile
	}
	return Profile{}, false
}

// configProfileName maps a config-file section name to a profile name.
// "default" and "profile X" are profiles; "sso-session X", "services X" etc. are not.
func configProfileName(section string) (string, bool) {
	section = strings.TrimSpace(section)
	if section == "default" {
		return section, true
	}
	if name, ok := strings.CutPrefix(section, "profile "); ok {
		name = strings.TrimSpace(name)
		return name, name != ""
	}
	return "", false
}

func loadINI(path string) (*ini.File, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	f, err := ini.LoadSources(ini.LoadOptions{
		Loose:                    true,
		AllowNestedValues:        true, // e.g. "s3 =\n  max_concurrent_requests = 10"
		SpaceBeforeInlineComment: true,
		SkipUnrecognizableLines:  true,
	}, data)
	if err != nil {
		return nil, err
	}
	return f, nil
}
