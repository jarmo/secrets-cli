# secrets-cli

Command-line client for [secrets](https://github.com/jarmo/secrets). It works independently of the [web app](https://github.com/jarmo/secrets-web) and can also administer vaults used by the web app.

## Installation

Download a binary from [releases](https://github.com/jarmo/secrets-cli/releases), extract it, and put the `secrets` executable in your `PATH`. You can also build it from source.

## Getting started

Create a user first. The command prints a one-time setup code, valid for 48 hours:

```sh
secrets user-create alice
```

Activate the user with that code and choose a password (12–1,024 bytes):

```sh
secrets user-activate alice
```

Now create a vault for Alice:

```sh
secrets initialize --vault production
```

Enter `alice` when prompted for the vault owner username. `initialize` creates an encrypted vault using Alice's public key without asking for her password. An administrator can create the vault on her behalf without receiving access to it. Alice must have activated her account first. Only her account can unlock the new vault; there is no separate vault password.

Add and list secrets. When prompted, enter your username and personal password:

```sh
secrets add "my secret" --vault production
secrets list --vault production
secrets list "secret" --vault production
```

Use the secret ID returned by `list` to edit or delete it:

```sh
secrets edit SECRET_ID --vault production
secrets delete SECRET_ID --vault production
```

Secret values can span multiple lines. Finish input with Ctrl+D on Linux/macOS or Ctrl+Z on Windows.

## Users and vault sharing

Create and activate additional users in the same way. Once Bob has activated his account, Alice can grant him access without knowing his password:

```sh
secrets user-create bob
secrets user-activate bob
secrets user-add bob --vault production
```

For `user-add bob`, Alice enters her own username and password when prompted. Bob can then access the same vault by entering his own username and password:

```sh
secrets list --vault production
```

Manage access and account passwords:

```sh
secrets user-list --vault production
secrets user-remove bob --vault production
secrets user-password-change alice
```

A password change revokes all enrolled web passkeys. Enroll them again after password login. It does not rotate the account identity or vault keys; someone with a copied private key or an old account record and its old password may retain access. Before upgrading, ensure every user knows their current password, since existing web passkeys need one-time re-enrollment.

Usernames are case-insensitive and stored in lowercase. Usernames ending in `.pending` are reserved. Migrate any existing account using that suffix before upgrading; see the [library security and backup guidance](https://github.com/jarmo/secrets#security-and-backups).

`user-remove` revokes access to that vault but leaves Bob's account intact.

Membership commands warn about unreadable or invalid account files (including synchronization conflict copies) and continue only if all actual vault recipients can be resolved. If a member's account file is missing, restore the record or wait for synchronization before retrying. To deliberately revoke every unresolvable recipient, use:

```sh
secrets user-remove bob --remove-unknown --vault production
# Or revoke only unresolved recipients, e.g. if the target account is missing:
secrets user-remove --remove-unknown --vault production
```

This requires typing `yes` to confirm. All unresolved entries at execution time are removed, not just the missing user you suspect. Their names cannot be recovered from opaque vault recipient identifiers; the command reports the number removed and warns about skipped files. Known recipients other than the explicit target retain access, and the vault key is rotated. The acting account must be resolvable, and removal of the last recipient is rejected. Stop synchronization and other membership changes before using recovery; verify the retained members can still open the vault. Older copies remain decryptable by their original members. `user-destroy` never implicitly drops unknown recipients; recover affected vaults first.

To revoke a user from all vaults in `VaultsDir` and delete the account:

```sh
secrets user-destroy bob
```

For `user-list`, `user-remove` and `user-destroy`, enter the acting user's username and password when prompted. Positional usernames still identify the target account. The acting user must be able to inspect every discovered vault. All active vaults involving Bob must be present directly in `VaultsDir` before destroying his account; vaults outside that directory (including those opened using `--path`), hidden vaults and nested vaults are not included. Stop concurrent vault creation, moves and access changes while destroying an account. Revocation rotates affected vault keys, but older backups remain decryptable with credentials valid when they were created.

## Credential compromise and recovery

A password change (`secrets user-password-change alice`) revokes current web passkeys and sessions but only re-encrypts the same identity key. Use it when the password or an enrolled passkey is suspected compromised and there is no evidence that the underlying private key was copied. An attacker who logged in may already have read or changed secrets; investigate membership and rotate exposed credentials at their issuing services.

If an attacker has a copy of the account JSON with the password valid for that copy, an unlocked identity key, or a usable passkey wrapper and its PRF result, changing the password is insufficient. Use the existing administrative commands to remove the old identity and create a fresh one:

1. Isolate compromised hosts and remove their storage and sync access. Stop web services, other writers and synchronization across peers; make a consistent backup of the current, verified account and vault files.
2. Inventory every vault the old identity can open (including external paths, hidden and nested vaults). Consolidate active vaults directly in the effective `VaultsDir` and record their memberships. The acting recovery account must have access to **every** discovered vault, even unrelated ones. Use a trusted account other than the one being destroyed; temporarily grant it access where necessary. For a personal vault, the original user must grant a trusted recovery account access before removing the old account. This discloses the vault contents to that recovery account. If nobody can unlock a vault, there is no recovery; do not destroy the last usable identity.
3. Run `secrets user-destroy alice` and authenticate as the recovery account. This rotates the keys of affected vaults, removes the old identity and deletes the account. If it fails, stop and investigate; the operation spans multiple files and is not atomic. Verify memberships and retain access before proceeding.
4. Run `secrets user-create alice` and `secrets user-activate alice`. The new account has a fresh X25519 key. Restore its intended membership with `secrets user-add alice --vault production` (repeat for every previously authorized vault) using the recovery account or another retained member.
5. Verify the new account and retained members can read the vaults; remove any temporary recovery membership with `user-remove`. Re-enroll web passkeys, rotate the actual exposed credentials, and synchronize only the verified current files to trusted peers before restarting services.

If only a vault encryption key is compromised, remove the compromised recipient with `user-remove` (or, when all members are trusted, remove and re-add a consenting member to trigger key rotation). For a single-member vault, first add a trusted temporary recovery account, then remove that account to rotate the key; if the sole member's identity was compromised, replace that identity as above instead. Do not re-add a compromised identity. Never remove the last recipient. Every member has equal privileges; a temporary recovery member can read and copy all secrets.

Revocation affects current, successfully rotated vaults only. Backups and old synchronized files remain readable with their original keys, and an untrusted writer can roll back membership. Do not restore old files to an active deployment without checking their membership and rotating affected keys. There is no built-in protection against rollback or account substitution.

## Vaults and configuration

`--vault` selects a vault by its filename without the `.json` extension; `--path` selects a vault file directly. The options are mutually exclusive. Each vault has its own set of authorized users.

Terminal output from `list`, `add`, `edit` and `delete` escapes unsafe control characters by default while preserving normal multiline values. Output redirected to a file or pipe remains unchanged. Use `--raw` only when intentionally displaying unescaped data in a trusted terminal.

Configuration is optional and read-only. The configuration file must not be group- or world-writable (use `0644` or `0600`). Both CLI and web use the following defaults, respecting `XDG_CONFIG_HOME`:

| Setting | Default |
| --- | --- |
| Configuration | `~/.config/secrets/config.json` |
| Vaults | `~/.config/secrets/vaults` |
| User accounts | `~/.config/secrets/users` |

Override either directory with an absolute path in `config.json`, for example:

```json
{
  "VaultsDir": "/home/alice/Dropbox/secrets/vaults",
  "UsersDir": "/home/alice/Dropbox/secrets/users"
}
```

Only these two case-sensitive properties are supported. Omitted or empty properties use their defaults. Create explicitly configured vault directories before use; the default vault directory is created automatically when initializing a named vault. The `--users-dir` flag overrides `UsersDir` for an individual command. Changing a configured directory does not move any existing files.

Vaults are discovered automatically from regular, non-hidden `.json` files directly in `VaultsDir`. Names are case-sensitive and may contain ASCII letters, digits, hyphens, underscores and dots, but must not start with a dot. Symbolic links, subdirectories, lock files and other extensions are excluded. Keep only active vault files in this directory; store backups elsewhere. Renaming `production.json` to `company.json` changes its vault name to `company`. A newly synchronized vault appears automatically without editing the configuration.

Use `--path` for exceptional access outside `VaultsDir`, for example `secrets list --path /mnt/backup/production.json`. Initialization with `--path` creates the file at the given location, without registering it or changing the configuration. To use a vault with both CLI and web, keep it directly in `VaultsDir` with a valid filename.

Vault files can be backed up or synchronized using your preferred tools. Back up the user directory as well: without the users' encrypted identities and their passwords, encrypted vaults may become inaccessible.

Run `secrets --help` for the full command and option reference. Check the installed version with `secrets --version`. Release builds use the Git tag; development builds show a commit identifier (and `-dirty` for uncommitted changes).

## Migrating configuration from CLI 7.x / web 2.x

CLI 8.x and web 3.x no longer support the array-based configuration or the object containing a `Vaults` array. The `--alias` flag has been replaced by `--vault`. Migrate before starting the new versions:

1. Stop the web server and other vault writers (including synchronization during file moves). Back up `config.json`, all vault files and the user directory. If any vault still uses legacy password-based access, migrate it using CLI 7.x first (see below).
2. Inspect every old `Path` and `Alias`. Choose one directory for all active vaults. If the vaults already share a directory and have suitable `.json` filenames, leave them where they are; otherwise move or copy them into the chosen directory. Resolve name collisions without overwriting any files, and rename files if you want the old aliases to remain their names. Keep any old copies outside the active directory and preserve their permissions.
3. Replace the old configuration with the two-property object above, using the actual vault directory as `VaultsDir` and retaining the previous `UsersDir` (or omit it if the default is still correct). Do not retain the old `Vaults` array. Old configurations are rejected with an error rather than silently ignored.
4. Upgrade CLI and web together. Check that all vaults are discoverable, that existing users can access their vaults, and that all active vaults are included before using `user-destroy`. Resume synchronization only after verifying the new layout. Update scripts and completion installations to use `--vault` instead of `--alias`.

Already-migrated user-only version-2 vaults do not need re-encryption or a format conversion for this configuration change. If the old alias was `production` but the file was `company-secrets.json`, use `--vault company-secrets` and `/vaults/company-secrets`, or rename the file to `production.json` to retain the original name and URL.

## Legacy vaults

Legacy password-only vaults are no longer supported. If you still use them, stay on the latest [secrets-cli 7.x](https://github.com/jarmo/secrets-cli/releases) and [secrets-web 2.x](https://github.com/jarmo/secrets-web/releases). Back up and migrate all legacy vaults to user-only access with CLI 7.x before upgrading to CLI 8.x or web 3.x. See the [7.x migration guide](https://github.com/jarmo/secrets-cli/blob/v7.1.1/README.md#migrating-legacy-vaults). Existing user-only version-2 vaults do not need migration.

## Shell completion

Generate completion scripts for Bash or Zsh. Completion suggests commands, options, discovered vault names, and local usernames without unlocking vaults.

**Bash:**

```sh
mkdir -p ~/.local/share/bash-completion/completions
secrets completion bash > ~/.local/share/bash-completion/completions/secrets
```

Create the destination directory if needed. Bash completion needs to be enabled in your shell; start a new shell after installing the script.

**Zsh:**

```sh
mkdir -p ~/.zsh/completions
secrets completion zsh > ~/.zsh/completions/_secrets
```

Add the directory to `fpath` before initializing completion in `~/.zshrc`:

```sh
fpath=(~/.zsh/completions $fpath)
autoload -Uz compinit
compinit
```

Then start a new shell. Secret IDs are not completed because looking them up would require decrypting a vault.

## Development

On Windows, use a private NTFS account directory and run CLI and web under the same Windows account. See the [library Windows ACL policy](https://github.com/jarmo/secrets#security-and-backups).

`make test` runs Go tests and `go vet`. Use `make race` for the Go race detector (requires CGO and a supported native compiler/platform), and `make vulncheck` for the pinned Go vulnerability scanner (requires network access to the module proxy and vulnerability database). `make release` requires all these checks to succeed before publishing.

GitHub Actions runs tests, `go vet`, race-detector tests and `govulncheck` on pushes, pull requests and weekly. The workflow verifies the committed vendored dependency tree; when updating modules, run the usual `make` or `make test` and commit the regenerated vendor files. Dependabot proposes Go module and GitHub Actions updates; review them and regenerate vendor files if needed. CI has read-only repository permissions and does not publish releases.

```sh
git clone https://github.com/jarmo/secrets-cli.git
cd secrets-cli
make test
make install
```

`make install` builds the `secrets` executable into the Go binary directory. Use `INSTALL_DIR=/custom/bin` to change the installation directory.

Bump `VERSION` in `secrets.go`, commit the change, then run `make release`. The release script creates the GitHub tag automatically and fails if the tag already exists. Set `GITHUB_RELEASE_TOKEN` to a token with repository Contents write permission.

### Release verification

Release archives are accompanied by SHA-512 checksums. To check a downloaded archive, run the following command from the download directory, substituting the actual archive filename:

```sh
shasum -a 512 -c archive.zip.sha512
```

Checksums detect corruption but do not independently authenticate the publisher: an attacker able to replace both the archive and checksum can bypass this check. If you prefer not to trust prebuilt binaries, check out a trusted release tag or commit and build from source using the development instructions above. This still requires trusting the source, dependencies and build environment.
