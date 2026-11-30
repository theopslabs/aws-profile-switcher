package aws

import (
	"context"
	"crypto/sha1" //nolint:gosec // matches the AWS CLI cache file naming, not used for security
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/theopslabs/aws-profile-switcher/internal/profile"
)

// expirySkew treats tokens that expire within this window as already expired.
const expirySkew = time.Minute

// SSOCacheDir returns ~/.aws/sso/cache.
func SSOCacheDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".aws", "sso", "cache"), nil
}

// ssoCacheFile mirrors the AWS CLI: sha1(sso_session name) for the newer
// sso-session config, sha1(sso_start_url) for legacy profiles.
func ssoCacheFile(dir string, p profile.Profile) (string, error) {
	key := p.SSOSession
	if key == "" {
		key = p.SSOStartURL
	}
	if key == "" {
		return "", fmt.Errorf("profile %q has no sso_session or sso_start_url", p.Name)
	}
	sum := sha1.Sum([]byte(key)) //nolint:gosec // see import comment
	return filepath.Join(dir, hex.EncodeToString(sum[:])+".json"), nil
}

type cachedToken struct {
	AccessToken string `json:"accessToken"`
	ExpiresAt   string `json:"expiresAt"`
}

// SSOTokenValid reports whether a non-expired SSO access token is cached for p.
// It only inspects expiry; the token itself is never returned or printed.
func SSOTokenValid(dir string, p profile.Profile, now time.Time) (bool, error) {
	path, err := ssoCacheFile(dir, p)
	if err != nil {
		return false, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read SSO cache: %w", err)
	}
	var tok cachedToken
	if err := json.Unmarshal(data, &tok); err != nil {
		return false, nil // corrupt cache: treat as needing login
	}
	if tok.AccessToken == "" || tok.ExpiresAt == "" {
		return false, nil
	}
	exp, err := parseExpiry(tok.ExpiresAt)
	if err != nil {
		return false, nil
	}
	return exp.After(now.Add(expirySkew)), nil
}

func parseExpiry(s string) (time.Time, error) {
	// The CLI has written several formats over the years.
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05UTC", "2006-01-02T15:04:05Z0700"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized expiresAt %q", s)
}

// SSOLogin runs `aws sso login --profile name`. The CLI's own output goes to
// out (stderr, so it never reaches the eval script); stdin is the terminal.
func SSOLogin(ctx context.Context, name string, out io.Writer) error {
	awsBin, err := exec.LookPath("aws")
	if err != nil {
		return errors.New("the AWS CLI (aws) is required for SSO login but was not found in PATH")
	}
	cmd := exec.CommandContext(ctx, awsBin, "sso", "login", "--profile", name)
	cmd.Stdin = os.Stdin
	cmd.Stdout = out
	cmd.Stderr = out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("aws sso login --profile %s: %w", name, err)
	}
	return nil
}
