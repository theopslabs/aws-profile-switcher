# Configuration

awsp reads the standard AWS shared files and only modifies them when you explicitly pass `--default` / `-d` or run `awsp default`.

## Files

| File        | Default              | Override env var              |
|-------------|----------------------|-------------------------------|
| Config      | `~/.aws/config`      | `AWS_CONFIG_FILE`             |
| Credentials | `~/.aws/credentials` | `AWS_SHARED_CREDENTIALS_FILE` |
| SSO cache   | `~/.aws/sso/cache/`  | none                          |
| Default state | `~/.local/state/awsp/default.json` | `XDG_STATE_HOME` |

If a file is missing, awsp skips it. If a file is malformed, awsp reports an error. The state file records the original name of whichever profile currently occupies `[default]` so it can be restored when another profile becomes `[default]`.

## How profiles are found

- Config file: `[default]` and `[profile NAME]` sections. Other sections such as `[sso-session NAME]` and `[services NAME]` are not profiles.
- Credentials file: every `[NAME]` section.
- A profile defined in both files is merged into one entry.

## Profile types

The type is shown in `awsp list` and in the picker:

| Type      | Detected by                                         |
|-----------|-----------------------------------------------------|
| `sso`     | `sso_session` or `sso_start_url`                    |
| `role`    | `role_arn` (usually with `source_profile`)          |
| `process` | `credential_process`                                |
| `keys`    | `aws_access_key_id` in the credentials file         |
| `config`  | Anything else (e.g. a profile with only `region`)   |

Example:

```ini
# ~/.aws/config
[sso-session corp]
sso_start_url = https://corp.awsapps.com/start
sso_region = ap-southeast-1

[profile prod-admin]
sso_session = corp
sso_account_id = 111111111111
sso_role_name = AdministratorAccess
region = ap-southeast-1

[profile prod-readonly]
role_arn = arn:aws:iam::111111111111:role/ReadOnly
source_profile = prod-admin
region = ap-southeast-1
```

## SSO

When you switch, awsp follows the `source_profile` chain to the first SSO profile. It then checks `~/.aws/sso/cache/<sha1>.json` for an unexpired token, using the same file naming as the AWS CLI:
- `sha1(sso_session name)` for `sso-session` profiles
- `sha1(sso_start_url)` for legacy profiles

A token that expires in less than one minute counts as expired.

If there's no valid token, awsp runs `aws sso login --profile <sso profile>`, which needs AWS CLI v2. awsp only checks the token's expiry time and never reads out or prints the token.

## Environment variables

### Set or unset by awsp

| Variable                | When                                                              |
|-------------------------|-------------------------------------------------------------------|
| `AWS_PROFILE`           | Set on switch; unset by `awsp unset`                              |
| `AWS_REGION`            | Set to the profile's or `--region` value; unset if there is none  |
| `AWS_DEFAULT_REGION`    | Same as `AWS_REGION` (for older SDKs and AWS CLI v1)              |
| `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN` | Unset on switch if present, because they override `AWS_PROFILE` |

### Used internally

These are set by the shell function, and you shouldn't need to set them yourself:

| Variable          | Purpose                                                        |
|-------------------|----------------------------------------------------------------|
| `AWSP_SHELL`      | Which shell syntax to write (`bash`, `zsh`, `fish`)            |
| `AWSP_EVAL_FILE`  | Temp file the binary writes shell code to                      |
