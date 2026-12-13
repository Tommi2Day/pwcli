# Changelog pwcli

## [v3.1.1 - 2026-12-13]
### Changed
- update dependencies
- use Go1.27
### Fixed
- fix linter issues

## [v3.1.0 - 2026-10-04]
### New
- add `awssm` command to manage AWS Secrets Manager secrets, mirroring `vault`
  - `awssm read` — read a secret, decoded as JSON (optionally a single key, `--json`, `--export` or `--dotenv` output)
  - `awssm write` — write json encoded data to a secret, creating it if it does not exist; `--awssm_kms_keyid` / `SECRETSMANAGER_KMS_KEY_ID` encrypts it with a customer managed KMS key
  - `awssm secrets` — list all secret names/ARNs
- add `awssm` as a method for `get` command (`--method awssm`), using `--path` for the secret ID/ARN and `--entry` for the key
- add `--awssm_endpoint` flag / `SECRETSMANAGER_ENDPOINT` env var to target an alternative Secrets Manager endpoint
- add `rds` command with `rds token` to generate AWS RDS IAM auth tokens (`--endpoint`, `--user`, `--rds_region`, `--rds_port`)
- add `rds` as a method for `get` command (`--method rds`), using `--system`/`--db` as RDS endpoint `host[:port]` and `--user` as database user
- add global `--aws_profile` and `--aws_mfa_token` flags (`PW_AWS_PROFILE`, `PW_AWS_MFA_TOKEN`) for `kms`, `awssm` and `rds`;
  the MFA token is prompted on demand if the profile needs it and `--no-prompt` isn't set
- document required AWS IAM permissions for KMS and Secrets Manager usage in README.md
### Changed
- update `gomodules` (pwlib) to v1.28.0
- update direct dependencies to their latest versions (`github.com/matthewhartstonge/argon2` v1.5.6 → v1.6.3)
- switch the `kms` Docker test container from `nsmithuk/local-kms` to the `motoserver/moto` mock server (shared
  container-launch helper with the new `awssm` Docker test), and drop the now-unused local-kms seed provisioning
  (`test/docker/kms/init/seed.yaml`, `test/docker/kms/awslocal.sh`)
- KMS and Secrets Manager connection failures (e.g. unknown AWS profile) are returned as errors instead of terminating the program
- show `--no-prompt` in the help of `kms`, `awssm` and `rds` subcommands, as they may prompt for an MFA token
- report the error of a failed command at error level before exiting, so it is visible without `--info`/`--debug`;
  commands no longer log an error and then return it again (no duplicate messages)
- `config save` no longer prints `DONE` when saving failed

## [v3.0.2 - 2026-07-28]
### Changed
- update dependencies
- migrate docker-based tests (KMS, Vault, LDAP) from `ory/dockertest/v3` to `ory/dockertest/v4`
### Fixed
- `vault read --export` output is now shell-injection safe: values are single-quoted with proper `'` escaping instead of double-quoted (which left `$`, backticks, etc. subject to shell expansion), and secret keys are sanitized to valid shell variable names (non `[A-Za-z0-9_]` characters replaced with `_`) so a malicious/unexpected key can no longer break out of the generated `export NAME=...` statement
- `vault read`/`read --json`/`read --export` tests now verify the returned secret via `--debug` output instead of `--info`, since the value is only ever logged at debug level (never at the default info level)


## [v3.0.1 - 2026-07-24]
### Changed
- replace `golang.org/x/exp/slices` with stdlib `slices` package (available since Go 1.21)
- refactor command flag definitions: extract named constants for command names (`cmdCheck`, `cmdGet`, etc.) and flag strings (`flagApp`, `flagMethod`, etc.) to improve test maintainability
- adjust `goconst` linter min-occurrences threshold from 2 to 4
- update LDAP docker image to 2.6.13 and adjust container configuration paths
- update dependencies
### Fixed
- `vault read --export` output is now shell-injection safe: values are single-quoted with proper `'` escaping instead of double-quoted (which left `$`, backticks, etc. subject to shell expansion), and secret keys are sanitized to valid shell variable names (non `[A-Za-z0-9_]` characters replaced with `_`) so a malicious/unexpected key can no longer break out of the generated `export NAME=...` statement

## [v3.0.0 - 2026-04-09]
### New
- release as pwcli v3.0.0
### Changed
- use go 1.20
- gopass config is now parsed using the native gopass config-like INI format instead of YAML
- update test fixture format for `gopass stores from config mounts` to match new pwlib config parser

## [v2.20.0 - 2026-03-28]
### New
- `gopass identity create age` supports `--passphrase` to create passphrase-protected private key files (age scrypt encryption)
- `gopass read` prompts for age identity passphrase as last resort when identity files are encrypted and no `--keypass` is given
- `get --method gopass` propagates prompted identity passphrase through auto-detect to decryption
- add `--keypass` flag to `gopass read` for non-interactive passphrase supply
- add `--no-prompt` global flag to disable all interactive prompts and return an error instead (for CI/batch use); also readable via env var `PW_NO_PROMPT=true`
- `decrypt`, `sign`, `get` prompt for key passphrase as last resort when the operation fails and no `--keypass` flag was given (age/gpg/openssl/go methods); respects `--no-prompt`
- `genkey --type age --keypass <pw>` now creates a passphrase-encrypted private key file (age scrypt); behaviour without `--keypass` is unchanged
- add `--debug` keypass-source logging: each key operation emits one of `--keypass flag`, `config/env/default`, or `interactive prompt` so the effective passphrase origin is visible in debug output; initial source is also logged at config-init time

### Changed
- `gopass stores` uses `pwlib.GopassMounts` instead of manual config parsing
- `gopass pull`/`gopass push` use `common.ExecuteOsCommand` instead of direct `exec.Command`
- identity auto-detection now tries plaintext identities first, then falls back to passphrase-protected detection
- `--unit-test` flag is now hidden from all help output (internal test use only)
- `--no-prompt` is now hidden from help of commands that never prompt (hash, vault, kms, ldap, totp, genpass, checkpass, version, encrypt, list, genkey)
- missing `hideGlobalFlags` added to totp, version, kms subcommands, and `ldap setpass`
- fixed bug in `totp.go` where `checkCmd.SetHelpFunc` was called instead of `totpCmd.SetHelpFunc`
- `hideGlobalFlags` refactored: new `hideFlags(cmd, flags...)` base helper; `hideGlobalFlags` accepts variadic extra flag names
- update dependencies
- Refactor README

## [v2.19.0 - 2026-03-18]
### New
- add `gopass` command to manage a gopass-compatible password store (age/GPG)
  - `gopass list` — list all secrets in the store
  - `gopass read` — decrypt and print a secret (first line or full raw content with `--raw`)
  - `gopass write` — encrypt and store a secret (from `--content` or stdin)
  - `gopass stores` — list configured stores from gopass config
  - `gopass recipients list/add` — manage store recipient public keys
  - `gopass identity list/add/create` — manage age and GPG identity key files
  - `gopass pull/push` — git sync of store directory
- add `gopass` as a method for `get` command (`--method gopass`)
- auto-detect age identity file from identity directory when `--key-file` is not given
- resolve identity directory from `--identity-dir` flag, `GOPASS_IDENTITY_DIR` env, gopass config `age.identity_dir`, config sibling `identities/` dir, or `~/.config/gopass/identities/` fallback
- add `--logical` flag to `vault read` to support logical API paths (e.g., database secrets engine)
- add `--json` flag to `vault read` for JSON output format
- add PostgreSQL container to Vault test suite for dynamic database role verification
- add subtests for connecting to PostgreSQL using Vault-generated credentials (JSON and export formats)

### Changed
- update README with gopass command reference and examples
- update Vault ACL policies to include `read` capabilities for `database/` mount point
- normalize paths in Vault HCL policies (remove leading slashes)
- improve test output parsing for Vault commands to robustly extract credentials
- remove arm6 build as 32bit os isnt compatible with argon2

### Fixed
- vault list test expectations to match provisioned data
- vault test container provisioning by using /bin/sh for vault_init.sh
- KMS key ID handling to prioritize command-line flags over environment variables and prevent test state leakage
- G703 path traversal warning in `gopass_test.go` by using `filepath.Clean` on file paths
- fix Vault database role paths in policies by removing incorrect `test/` segments
- reduce cognitive complexity in `prepareVaultContainer` by extracting `getPgHostFromContainer` helper
- reduce cognitive complexity in `TestVault` by extracting `connectVaultDBCredentials` and `connectVaultDBExportCredentials` helpers
- fix trailing whitespace in `vault_docker_test.go`


# [v2.18.0 - 2026-02-14]
### New
- add vault read --export flag to export secrets in bash environment variable format
- add more vault tests
### Changed
- update dependencies
- rename vault list to vault secrets and print all secrets path recoursive
- remove version in linter workflow
- remove gopass options
### Fixed
- coredump when calling --help and want no global options printed
- linter issues

## [v2.16.3 - 2025-12-25]
### Changed
- use Go1.25
- update dependencies
- change password profile functions
- replace obsolete bitnami/openldap docker test container and scripts
- use golangci-lint v2
- update password profiles

## [v2.16.0 - 2025-03-08]
### New
- config get key option
- config print/list/show output as json
- create missing directories
### Changed
- use Go1.24
- config file search and processing
- try to create directories for config, keys and data if not exists
- update dependencies
- update docker test container

# [v2.15.0 - 2025-02-27]
### New
- search case insensitive per default
- add case-sensitive option to get
- add list passwordprofiles to check and genpass
- new option password_profiles for genpass, checkpass and ldap
### Changed
- rename check command to checkpass and use check as alias
- use password profile functions from pwlib 1.10+
- update tests
- change search order for configs
- use separate file for profile sets
- allow more special chars
- enhance README`

## [v2.14.0 - 2025-02-21]
### New
- add profileset option for genpass/checkpass
- add list option for get command
### Changed
- update dependencies
### Fixed
- fix panic in vault list command

## [v2.13.0 - 2024-10-24]
### New
- add ldap members command
### Changed
- update dependencies

## [v2.12.1 - 2024-10-03]
### New
- add arm64 target
### Changed
- use Go1.23
- update dependencies
- use Goreleaser V2 and v6 GitHub Action

## [v2.12.0 - 2024-09-24]
### New
- add new command `pwcli decrypt`
### Changed
- update dependencies
- update docker test container
- update actions

## [v2.11.2 - 2024-08-18]
### Changed
- refactor testinit
- replace os.ReadFile and os.WriteFile
- update dependencies
### Fixed
- fix new linter issues

## [v2.11.1 - 2024-08-03]
### New
- add Argon2 hash method
- replace --hash-mod switch with similar sub commands
### Changed
- update dependencies


## [v2.10.0 - 2024-07-25]
### New
- add Basic Auth (hash) method
### Changed
- update dependencies

## [v2.9.1 - 2024-05-25]
### Changed
- use Go1.22
- update dependencies

## [v2.9.0 - 2024-05-24]
### New
- add ssha hash method
### Changed
- add prefix and test option to hash command
- update dependencies

## [v2.8.0 - 2024-03-17]
### New
- add method kms get,list and encrypt for Amazon KMS Service
### Changed
- update dependencies
- refactor genkey command
- refactor vault flags and tests

## [v2.7.1 - 2024-03-01]
### New
- add scram, md5 and bcrypt password hash command
### Changed
- use gomodules v1.11.5
- add sshpubkey attribute if not already there

## [v2.6.1 - 2024-02-27]
### New
- add new command `pwcli ldap setpass` to set ldap passwords
- add new command `pwcli ldap setssh` to set public ssh keys
- add new command `pwcli ldap show` to retrieve ldap attributes
- add new command `pwcli ldap groups` to list membership of groups
- use bitname ldap test container
- add scripts and docs to packages
### Changed
- use gomodules v1.11.3
- update dependencies
- move docker container to test/docker
- remove tools.go
### fixed
- linter issues

## [v2.5.0 - 2023-10-27]
### Changed
- use go 1.21
- use gomodules v1.10.0
- update testinit
- update workflow

## [v2.4.7 - 2023-08-09]
### New
- add new flag --unit-tests to redirect output for unit tests
### Changed
- use gomodules v1.9.3
- use common.CmdRun instead of cmdTest
- use common.CmdFlagChanged instead of cmd.Flags().Lookup().Changed

## [v2.4.6 - 2023-08-04]
### New
- add version test
### Changed
- move tests to there packages

## [v2.4.5 - 2023-08-01]
### New
- add no-color switch to explicit disable colored output
### Changed
- refactor config file handling

## [v2.4.0 - 2023-07-16]
### New
- add config save --filename and --force switch
### Changed
- use go 1.20 and update dependencies
- update gomodule version to 1.9.0
- use docker_helper for tests
- load config file from $HOME/etc or current dir
- use default method openssl

## [2.3.1 - 2023-05-19]
### Changed
- update gomodule version to 1.7.4
- change goreleaser version date string and changelog

## [2.3.0 - 2023-05-11]
### New
- add vault method to get command
- add vault test container
### Changed
- update gomodule version to 1.7.1

## [v2.2.0 - 2023-05-07]
### New
- add vault read/write functions
- add totp functions
- add deb and rpm packages via nfpm
### Changed
- update gomodule version to 1.7.0

## [v2.0.0 - 2023-04-20]
initial public release
