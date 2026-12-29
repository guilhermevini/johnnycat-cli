# johnnycat-cli

CLI for johnnycat, a secrets manager for small teams: it delivers the secrets straight to the process that needs them, with no `.env` file.

## Installation

On macOS and Linux:

```sh
(curl -Ls --tlsv1.2 --proto "=https" --retry 3 https://cli.johnnycat.net/install.sh || wget -t 3 -qO- https://cli.johnnycat.net/install.sh) | sh
```

The [script](install.sh) downloads the binary from the [Releases](https://github.com/guilhermevini/johnnycat-cli/releases), checks the SHA-256 sum and installs to `/usr/local/bin` or, without permission, to `~/.local/bin`. It does not call `sudo`. `JOHNNYCAT_VERSION=0.1.0` chooses the version and `JOHNNYCAT_INSTALL_DIR` the folder. For Windows, download the `.zip` from the Releases.

With Go: `go install github.com/guilhermevini/johnnycat-cli@latest` (the binary comes out as `johnnycat-cli` and points to `localhost`; see [Configuration](#configuration)).

## Usage

```sh
johnnycat login                 # approve in the browser
johnnycat init                  # link the folder and import its .env
johnnycat run -- npm start      # run with the secrets in the environment
```

`init` is the way in for a project that already has a `.env`. In the project folder it:

1. links the folder to a project and environment, like `setup` (a folder that is already linked is reused);
2. offers to import `.env`, or the file given with `--from`, which can be JSON;
3. inside a Git repository, offers to add the file to `.gitignore`, and warns when the file is already tracked: the values are in the history and must be rotated (`git rm --cached .env` takes it out of the index; `init` does not touch Git);
4. offers to delete the imported file. The default answer is no, and the file does not go to the trash;
5. shows the next step: `johnnycat run -- <command>`.

Without a `.env` and without `--from`, `init` only links the folder. In a production environment the import asks for the same confirmation as `secrets import`, with the names.

Without an interactive terminal, `init` needs `--yes` and a known target, from `--project` and `--env` or from a folder that is already linked. It then links, imports and fixes `.gitignore`, and never deletes the file:

```sh
johnnycat init --project api --env dev --yes
johnnycat init --from appsettings.json --yes --json
```

| Command | What it does |
| --- | --- |
| `run [-e prd] -- cmd` | runs the command; `--command '...'` uses the shell |
| `run --mount FILE -- cmd` | hands the secrets over as a temporary file instead |
| `secrets [--show]` | lists names; `--show` includes the values |
| `secrets get NAME` | writes one value |
| `secrets set NAME` | asks for the value without showing it, or reads it from standard input |
| `secrets set A=1 B=2` | sets several (it stays in the shell history) |
| `secrets delete NAME...` | removes, after confirming |
| `init [--from FILE]` | links the folder, imports `.env`, fixes `.gitignore` |
| `setup` | only links the folder to a project and environment |
| `setup --token` | stores a service token for the folder, on a server |
| `secrets import FILE` | sets everything from a `.env` or JSON file |
| `secrets download -f env\|docker\|json\|yaml` | exports |
| `secrets diff [ENV] OTHER` | compares two environments, without values |
| `projects`, `whoami`, `logout` | |

`init` and `setup` write `.johnnycat.yaml`, which has no secrets and can go to Git.

## Programs that read a file

Some programs only read configuration from a file. `run --mount` gives them one that exists only while the command runs:

```sh
johnnycat run --mount .env -- npm start
johnnycat run --mount config.json -- ./app
johnnycat run --mount settings --mount-format yaml -- ./app
```

- On Linux and macOS the file is a named pipe: the content is never written to disk. It can be read as many times as the program wants while it runs.
- The file is removed when the command ends, also when it fails or is stopped by a signal. If `johnnycat` itself is killed with `SIGKILL`, an empty pipe is left behind, with no content in it.
- A file that already exists at that path is never overwritten: the command refuses.
- With `--mount` the values go only to the file, not to the environment variables.
- The format comes from the extension (`.json`, `.yaml`, `.yml`; anything else is `env`) or from `--mount-format env|docker|json|yaml`.
- `johnnycat` stays running as the parent of the command, passes signals on and exits with the command's exit code.

Two limits. A program that needs to seek in the file, or that checks that it is a regular file, cannot read a pipe. And a pipe does not cross a Docker bind mount as a file with content: for containers, use `johnnycat run -- docker compose up` or `secrets download -o` into a `tmpfs` such as `/run`. On Windows `--mount` is refused.

## Comparing environments

`secrets diff` answers "does stg have all that prd has?" without showing a value. The server compares and returns only the names:

```console
$ johnnycat secrets diff stg prd
DATABASE_URL  different value
SENTRY_DSN    only in prd
```

With one environment, the folder's environment is compared with it. The command exits with code 1 when there is a difference, so it can gate a pipeline. Values that differ between environments are usually the normal case: `--names-only` counts only missing names, and that form reads nothing and stays out of the audit log.

```sh
johnnycat secrets diff prd --names-only || echo "something is missing"
johnnycat secrets diff stg prd --json
```

Comparing values is recorded in the audit log as a comparison and takes a person's login: a service token reaches a single environment.

## Importing JSON

`secrets import` and `init --from` read JSON as well as `.env`, so an `appsettings.json` goes in without converting it by hand:

```json
{
  // comments and a trailing comma are fine
  "ConnectionStrings": { "Default": "Server=db;User=app" },
  "Cors": { "Origins": ["https://a.com", "https://b.com"] },
  "Port": 8080,
  "Proxy": null,
}
```

```sh
johnnycat secrets import appsettings.json
```

```
CONNECTIONSTRINGS__DEFAULT=Server=db;User=app
CORS__ORIGINS__0=https://a.com
CORS__ORIGINS__1=https://b.com
PORT=8080
```

The path of each value becomes the name: the levels joined with `__`, the index for lists, all in upper case. That is how .NET reads hierarchical configuration from environment variables. A flat `{"NAME": "value"}`, which is what `secrets download -f json` writes, follows the same rule.

- Text keeps its value. Numbers and booleans keep the spelling of the file (`8080`, `1.50`, `true`).
- `null`, empty text, empty objects and empty lists are skipped. The command says which ones (`Proxy` above), and `--json` lists them under `skipped`.
- Nothing is set when a key has a character other than letters, digits and `_` (such as `.`, `-` or `:`), when a name would start with a digit or pass 128 characters, or when two paths give the same name. The message cites the path in the file, such as `Cors:Origins:0`. Fix the file and import again.

The format comes from `--format env|json`. Without the flag, a file ending in `.json` is JSON; any other file is JSON when its content starts with `{`, `[` or a comment (`/`), and `.env` otherwise.

The CLI imports the whole file, and an `appsettings.json` mixes secrets with plain configuration. To choose which keys go in, import through the dashboard, where each line can be dropped before saving.

## Confirmation

`secrets delete` always asks before removing. `secrets set` and `secrets import` ask when the environment is a production one (the name starts with `prd` or `prod`). Without an interactive terminal, as in scripts, CI and agents, the command refuses and asks for `--yes`:

```sh
johnnycat secrets delete API_KEY --yes
johnnycat secrets set PORT=8080 -e prd --yes
```

The confirmation protects against mistakes. Who can change what is still decided by the person's role or by the service token.

## Output for programs

`secrets`, `secrets set`, `secrets delete`, `secrets import`, `secrets diff`, `init`, `projects` and `whoami` accept `--json` and write a single document to standard output. Errors go to standard error, with a non-zero exit code.

```sh
johnnycat secrets --json          # names, versions and dates; values only with --show
johnnycat secrets set A=1 --json  # {"changed": ["A"], "deleted": [], ...}
johnnycat secrets import appsettings.json --json   # adds "skipped": ["Proxy"]
johnnycat init --yes --json       # what was done, with names and no values
```

`init --json` asks nothing, so it needs `--yes`. Its document:

```json
{
  "project_id": "0b6e...",
  "project": "api",
  "environment": "dev",
  "file": ".env",
  "imported": ["API_KEY", "DATABASE_URL"],
  "gitignore_changed": true,
  "git_tracked": false,
  "file_in_place": true
}
```

`file` is left out when there was nothing to import, and `skipped` shows up when a JSON file had empty values.

## Use with agents

A coding agent, such as Claude Code, uses the CLI with your login: what it does shows up in the audit log with your email. To keep the values out of the conversation:

- Prefer `johnnycat run -- command`: the secrets go straight to the process and nothing is printed.
- `johnnycat secrets` and `--json` list only the names. Avoid `--show`, `secrets get` and `secrets download`, which write the values to the output.
- Set the sensitive values yourself, with `johnnycat secrets set NAME`, which asks for the value without showing it. If the agent runs `secrets set NAME=value`, the value stays in the conversation and in the shell history.
- The agent has no interactive terminal, so removals and writes to production only go through with `--yes`. Read the command before approving.
- `johnnycat init --project NAME --env dev --yes` lets the agent move a `.env` to johnnycat without opening it. It never deletes the file; that stays with you.

These rules are in a [skill](skills/johnnycat/SKILL.md) that the agent loads by itself when the subject comes up. To install it in Claude Code, copy the folder to `~/.claude/skills/` (applies to all your projects) or to the repository's `.claude/skills/` (applies to the team):

```sh
git clone --depth 1 https://github.com/guilhermevini/johnnycat-cli /tmp/johnnycat-cli
mkdir -p ~/.claude/skills && cp -R /tmp/johnnycat-cli/skills/johnnycat ~/.claude/skills/
```

## CI and servers

Create a service token in the dashboard and set `JOHNNYCAT_TOKEN`. It already determines the project and the environment, so there is no need for `setup`:

```sh
JOHNNYCAT_HOST=https://your-server JOHNNYCAT_TOKEN=jcs_... johnnycat run -- ./deploy.sh
```

### GitHub Actions without a stored token

In the dashboard, under the project's Service tokens, an admin creates a rule for the repository and copies its identifier. The job needs `id-token: write`; the CLI asks GitHub for the run's OIDC token and trades it for a 10-minute access to the rule's environment. The identifier is not a secret:

```yaml
permissions:
  id-token: write
  contents: read
steps:
  - run: curl -Ls https://cli.johnnycat.net/install.sh | sh
  - run: johnnycat run -- npm run build
    env:
      JOHNNYCAT_IDENTITY: 3f6c...
```

Each command makes its own trade, so a job can run for longer than 10 minutes. `JOHNNYCAT_TOKEN`, when set, wins. When the rule names a branch or a GitHub environment, the run has to match it, and the error says which one does not.

### A server that keeps the token

On a VPS, instead of leaving the token in a shell profile, store it once for the application's folder. The value is asked for without showing it, or read from standard input; it is never an argument, which would show in `ps` and in the shell history:

```sh
cd /srv/app
johnnycat setup --token            # asks for the token
johnnycat setup --token < token    # or reads it from a file or a pipe
johnnycat run -- docker compose up -d
```

From then on, commands run in that folder (and in the ones inside it) work without `JOHNNYCAT_TOKEN`. The token goes to the system keyring or, on a server without one, to a file that only your user can read, and the CLI warns you. It never goes to `.johnnycat.yaml`. `JOHNNYCAT_TOKEN`, when set, wins over the stored token, and the stored token is only sent to the address it was stored for. `johnnycat whoami` says where the token in use came from. `johnnycat logout` in that folder removes it from the machine; revoking it is done in the dashboard.

### When the server cannot be reached

A VPS that restarts while johnnycat is unreachable should still bring the application up, and so should your own machine on a poor connection. `johnnycat run` keeps an encrypted copy of the last secrets it read and uses it when the server cannot be reached or fails on its side (network error or a 5xx answer), warning on standard error with the date of the copy:

```console
$ johnnycat run -- ./app
The server did not answer: could not reach https://app.johnnycat.net: ...
Warning: using the copy of the secrets saved on 2026-12-29 10:02. This read does not show in the audit log.
```

- The copy is encrypted with a key derived from the token, in a file that only your user can read, one per token, project and environment. It does put the secrets on the machine's disk, encrypted, for every environment you run, production included. If the token is stored on the same disk, whoever reads both can open the copy.
- A refusal is never worked around. When the server answers 401, 403 or 404 (token revoked, no permission, environment gone), the command fails and the copy is deleted: revoking a token takes the access away from that machine the next time it reaches the server.
- A copy older than 7 days is not used and is deleted; `--fallback-max-age 72h` changes the limit.
- `--no-fallback` turns it off, for a machine that should never hold a copy. `--fallback-only` does not talk to the server at all.
- A read from the copy cannot be reported to the server, so it is not in the audit log.

With systemd, the token can also come from a file that only root reads:

```ini
[Service]
WorkingDirectory=/srv/app
EnvironmentFile=/etc/johnnycat/app.env
ExecStart=/usr/local/bin/johnnycat run -- docker compose up
```

`/etc/johnnycat/app.env` holds a single line, `JOHNNYCAT_TOKEN=jcs_...`, with owner root and mode 600.

## Configuration

The order is flag, environment variable, file.

| Flag | Variable | |
| --- | --- | --- |
| `--host` | `JOHNNYCAT_HOST` | API address; after login, it is remembered |
| `-p, --project` | `JOHNNYCAT_PROJECT` | name or id |
| `-e, --env` | `JOHNNYCAT_ENV` | environment |
| | `JOHNNYCAT_TOKEN` | token, in place of the stored service token and of the login |
| | `JOHNNYCAT_IDENTITY` | identifier of a trust rule; in GitHub Actions, replaces the token |
| | `JOHNNYCAT_LANG` | language of the texts: `pt` or `en` |

The login token is kept in the system keyring (Keychain, Credential Manager or Secret Service). Without a keyring, it goes to a file that only your user can read, and the CLI warns you. HTTP without TLS is only accepted on localhost.

The published binaries point to `https://app.johnnycat.net`. Built from source, the default address is `http://localhost:8080`. To build with another one:

```sh
go build -ldflags "-X github.com/guilhermevini/johnnycat-cli/internal/cli.DefaultHost=https://your-server -X github.com/guilhermevini/johnnycat-cli/internal/cli.Version=0.1.0" -o johnnycat .
```

## Language

The CLI speaks Portuguese and English. It follows the system language (`LC_ALL`, `LC_MESSAGES` or `LANG`, in that order; on Windows, the interface language) and uses English when the system is in any other language. `JOHNNYCAT_LANG` chooses by hand and accepts `pt`, `pt-BR`, `en`, `en-US` and the like:

```sh
JOHNNYCAT_LANG=pt johnnycat secrets
export JOHNNYCAT_LANG=en
```

The language changes only the texts: help, prompts, messages, table headers and dates. Commands, flags, `--json` keys and export formats are the same in both. In English the confirmation is answered with `y`; in Portuguese, with `s` or `y`. The error messages that come from the API arrive in the same language.

## License

[Apache-2.0](LICENSE).
