// Package aws wraps the small set of AWS interactions awsp needs:
// STS caller identity and the SSO token cache / login flow.
package aws

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// DefaultTimeout bounds every network call.
const DefaultTimeout = 5 * time.Second

// Identity is the result of sts:GetCallerIdentity.
type Identity struct {
	Account string
	ARN     string
	UserID  string
}

// CallerIdentity resolves credentials for profile (and optional region) the
// same way the AWS CLI does and asks STS who they belong to.
func CallerIdentity(ctx context.Context, profile, region string) (Identity, error) {
	ctx, cancel := context.WithTimeout(ctx, DefaultTimeout)
	defer cancel()

	var opts []func(*config.LoadOptions) error
	if profile != "" {
		opts = append(opts, config.WithSharedConfigProfile(profile))
	}
	if region != "" {
		opts = append(opts, config.WithRegion(region))
	}
	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return Identity{}, fmt.Errorf("load AWS config for %q: %w", profile, err)
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1" // STS is global; any region works
	}
	out, err := sts.NewFromConfig(cfg).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return Identity{}, fmt.Errorf("get caller identity for %q: %w", profile, err)
	}
	id := Identity{}
	if out.Account != nil {
		id.Account = *out.Account
	}
	if out.Arn != nil {
		id.ARN = *out.Arn
	}
	if out.UserId != nil {
		id.UserID = *out.UserId
	}
	return id, nil
}
