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
secrets initialize --path /path/to/production.json --alias production
```

Enter `alice` when prompted for the vault owner username. `initialize` creates an encrypted vault using Alice's public key without asking for her password. An administrator can create the vault on her behalf without receiving access to it. Alice must have activated her account first. Only her account can unlock the new vault; there is no separate vault password.

Add and list secrets. When prompted, enter your username and personal password:

```sh
secrets add "my secret" --alias production
secrets list --alias production
secrets list "secret" --alias production
```

Use the secret ID returned by `list` to edit or delete it:

```sh
secrets edit SECRET_ID --alias production
secrets delete SECRET_ID --alias production
```

Secret values can span multiple lines. Finish input with Ctrl+D on Linux/macOS or Ctrl+Z on Windows.

## Users and vault sharing

Create and activate additional users in the same way. Once Bob has activated his account, Alice can grant him access without knowing his password:

```sh
secrets user-create bob
secrets user-activate bob
secrets user-add bob --alias production
```

For `user-add bob`, Alice enters her own username and password when prompted. Bob can then access the same vault by entering his own username and password:

```sh
secrets list --alias production
```

Manage access and account passwords:

```sh
secrets user-list --alias production
secrets user-remove bob --alias production
secrets user-password-change alice
```

`user-remove` revokes access to that vault but leaves Bob's account intact. To revoke a user from all configured vaults and delete the account:

```sh
secrets user-destroy bob
```

For `user-list`, `user-remove` and `user-destroy`, enter the acting user's username and password when prompted. Positional usernames still identify the target account. The acting user must be able to access the configured vaults. All vaults involving Bob must be present in the CLI configuration before destroying his account. Revocation rotates affected vault keys, but older backups remain decryptable with credentials valid when they were created.

## Vaults and configuration

`--alias` selects a configured vault; `--path` selects a vault file directly. Each vault has its own set of authorized users.

By default, the CLI stores vault aliases in `~/.config/secrets/config.json` and users in `~/.config/secrets/users`, respecting `XDG_CONFIG_HOME`. To keep user accounts somewhere else (for example, in a synchronized Dropbox folder), set one global `UsersDir` in `config.json`:

```json
{
  "UsersDir": "/home/alice/Dropbox/secrets/users",
  "Vaults": [
    {"Path": "/home/alice/Dropbox/secrets/production.json", "Alias": "production"}
  ]
}
```

Use an absolute `UsersDir` path. The old JSON array of vault aliases remains supported and uses the default account directory. The CLI upgrades that format on its next configuration write; it does not rewrite configuration files merely to read them. The `--users-dir` flag overrides the configured directory for an individual command. Changing `UsersDir` does not move existing account files: copy or sync `users/` to the chosen location before using it. Update web to a version that understands the new format before changing a shared configuration file.

Vault files can be backed up or synchronized using your preferred tools. Back up the user directory as well: without the users' encrypted identities and their passwords, encrypted vaults may become inaccessible.

Run `secrets --help` for the full command and option reference. Check the installed version with `secrets --version`. Release builds use the Git tag; development builds show a commit identifier (and `-dirty` for uncommitted changes).

## Legacy vaults

Legacy password-only vaults are no longer supported. If you still use them, stay on the latest [secrets-cli 7.x](https://github.com/jarmo/secrets-cli/releases) and [secrets-web 2.x](https://github.com/jarmo/secrets-web/releases). Back up and migrate all legacy vaults to user-only access with CLI 7.x before upgrading to CLI 8.x or web 3.x. See the [7.x migration guide](https://github.com/jarmo/secrets-cli/blob/v7.1.1/README.md#migrating-legacy-vaults). Existing user-only version-2 vaults do not need migration.

## Shell completion

Generate completion scripts for Bash or Zsh. Completion suggests commands, options, configured vault aliases, and local usernames without unlocking vaults.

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

```sh
git clone https://github.com/jarmo/secrets-cli.git
cd secrets-cli
make test
make install
```

`make install` builds the `secrets` executable into the Go binary directory. Use `INSTALL_DIR=/custom/bin` to change the installation directory.

Bump `VERSION` in `secrets.go`, commit the change, then run `make release`. The release script creates the GitHub tag automatically and fails if the tag already exists. Set `GITHUB_RELEASE_TOKEN` to a token with repository Contents write permission.

