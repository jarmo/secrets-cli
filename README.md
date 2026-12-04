# secrets-cli

Command-line client for [secrets](https://github.com/jarmo/secrets). It works independently of the [web app](https://github.com/jarmo/secrets-web) and can also administer vaults used by the web app.

## Installation

Download a binary from [releases](https://github.com/jarmo/secrets-cli/releases), extract it, and put the `secrets` executable in your `PATH`. You can also [build it from source](#development). On Windows, use private NTFS storage; see the [filesystem requirements](https://github.com/jarmo/secrets#security-and-backups).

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

Usernames are case-insensitive. Names ending in `.pending` are reserved. Changing a password revokes all enrolled web passkeys; users can enroll them again with their new password.

`user-remove` revokes access to a vault but leaves the account intact. All members have equal privileges, including the ability to share or revoke access.

### Unresolved vault members

If a vault member's account file is missing or invalid, restore it before modifying membership. To deliberately revoke all unresolved recipients, use:

```sh
secrets user-remove --remove-unknown --vault production
```

To also remove a known member, use `secrets user-remove bob --remove-unknown --vault production`. Confirmation is required. This removes every unresolved recipient, including legitimate users whose account files are missing. The last member cannot be removed.

### Deleting an account

To revoke a user from all vaults in `VaultsDir` and delete the account:

```sh
secrets user-destroy bob
```

Authenticate as a different trusted user who can access every discovered vault. All affected vaults must be present directly in `VaultsDir`; external, hidden and nested vaults are not included. If Bob is the only member of a vault, grant a trusted recovery account access before removing him. Resolve unknown recipients before destroying an account. Stop other writers during the operation, and verify that the remaining users retain access.

## Credential compromise and recovery

If a password or web passkey is compromised, change the account password with `secrets user-password-change alice`. This revokes web sessions and passkeys but does not replace the underlying identity key. Investigate unauthorized access and replace exposed passwords, tokens and other secrets at their issuing services.

If the identity key itself may have been exposed (for example, an account file and its password were both stolen), replace the account:

1. Isolate compromised hosts, revoke their storage access, stop other writers and back up the account and vault files.
2. Record the memberships of all affected vaults. Ensure they are directly in `VaultsDir` and that a separate trusted recovery account can access every discovered vault. For personal vaults, grant this account access first; it will be able to read and copy all secrets.
3. Run `secrets user-destroy alice` as the recovery account. This removes the old account and rotates affected vault keys. If any step fails, investigate before continuing; the operation is not atomic across vaults.
4. Recreate Alice with `secrets user-create alice` and `secrets user-activate alice`. Restore her intended memberships with `secrets user-add alice --vault production` for each relevant vault.
5. Verify access, remove any temporary recovery memberships and re-enroll web passkeys.

If a vault key alone was compromised, removing a member rotates the vault key. If every member is trusted, you can add and then remove a temporary trusted account instead. Never re-add a compromised identity or remove the last member.

There is no recovery if nobody can unlock a vault. Historical copies and already disclosed secrets cannot be revoked. See the [security and backup guidance](https://github.com/jarmo/secrets#security-and-backups).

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
  "VaultsDir": "/home/alice/secrets/vaults",
  "UsersDir": "/home/alice/secrets/users"
}
```

Only these two case-sensitive properties are supported. Omitted or empty properties use their defaults. Create explicitly configured vault directories before use; the default vault directory is created automatically when initializing a named vault. The `--users-dir` flag overrides `UsersDir` for an individual command. Changing a configured directory does not move any existing files.

Vaults are discovered automatically from regular, non-hidden `.json` files directly in `VaultsDir`. Names are case-sensitive and may contain ASCII letters, digits, hyphens, underscores and dots, but must not start with a dot. Symbolic links, subdirectories, lock files and other extensions are excluded. Keep only active vault files in this directory; store backups elsewhere. Renaming `production.json` to `company.json` changes its vault name to `company`.

Use `--path` for exceptional access outside `VaultsDir`, for example `secrets list --path /mnt/backup/production.json`. Initialization with `--path` creates the file at the given location, without registering it or changing the configuration. To use a vault with both CLI and web, keep it directly in `VaultsDir` with a valid filename.

Back up both vault files and the user directory. See the [filesystem requirements](https://github.com/jarmo/secrets#security-and-backups).

Run `secrets --help` for the full command and option reference. Check the installed version with `secrets --version`.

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

Install the Go version specified in `.tool-versions`:

```sh
git clone https://github.com/jarmo/secrets-cli.git
cd secrets-cli
make test
make install
```

`make install` installs the executable into the Go binary directory. Set `INSTALL_DIR=/custom/bin` to use another directory.

`make test` runs Go tests and `go vet`. Use `make race` for race detection (requires CGO and a compatible C compiler) and `make vulncheck` for vulnerability scanning (requires network access). When changing dependencies, commit the regenerated vendor files.

To publish a release, bump `VERSION` in `secrets.go`, commit the change, set `GITHUB_RELEASE_TOKEN` to a token with repository Contents write permission and run `make release`. It runs the required checks and creates the GitHub tag automatically.

### Release verification

Release archives include SHA-512 checksums. From the download directory, substitute the actual filename:

```sh
shasum -a 512 -c archive.zip.sha512
```

Checksums verify integrity, not publisher authenticity. Alternatively, build from a trusted source revision.

## Post-quantum migration

Password authentication automatically upgrades a legacy account. Opening an
accessible legacy vault attempts migration without losing access while other
recipients still need to upgrade their accounts. A new vault requires an
upgraded recipient identity.

Inspect the record formats without authenticating or modifying files:

```sh
secrets pq-status
secrets pq-status --vault production
secrets pq-status --path /path/to/vault.json --users-dir /path/to/users
```

Authenticate once and attempt migration of accessible configured vaults, or
select a single vault:

```sh
secrets pq-migrate
secrets pq-migrate --vault production
secrets pq-migrate --path /path/to/vault.json --users-dir /path/to/users
```

The migration command reports recipients still requiring a password login and
counts unresolved recipients. It never removes recipients. Incomplete explicit
migrations or blocked accessible vaults return a nonzero exit status. Status
reports structural formats, not authenticated integrity. Back up the account
and vault directories, upgrade all clients before authenticating, and coordinate
migration on a single writer when using replicated storage. Old backups remain
classical-only.
