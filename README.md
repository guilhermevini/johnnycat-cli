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
johnnycat setup                 # link the folder to a project and environment
johnnycat run -- npm start      # run with the secrets in the environment
```

| Command | What it does |
| --- | --- |
| `run [-e prd] -- cmd` | runs the command; `--command '...'` uses the shell |
| `secrets [--show]` | lists names; `--show` includes the values |
| `secrets get NAME` | writes one value |
| `secrets set NAME` | asks for the value without showing it, or reads it from standard input |
| `secrets set A=1 B=2` | sets several (it stays in the shell history) |
| `secrets delete NAME...` | removes, after confirming |
| `secrets import .env` | sets everything from a file |
| `secrets download -f env\|docker\|json\|yaml` | exports |
| `projects`, `whoami`, `logout` | |

`setup` writes `.johnnycat.yaml`, which has no secrets and can go to Git.

## Confirmation

`secrets delete` always asks before removing. `secrets set` and `secrets import` ask when the environment is a production one (the name starts with `prd` or `prod`). Without an interactive terminal, as in scripts, CI and agents, the command refuses and asks for `--yes`:

```sh
johnnycat secrets delete API_KEY --yes
johnnycat secrets set PORT=8080 -e prd --yes
```

The confirmation protects against mistakes. Who can change what is still decided by the person's role or by the service token.

## Output for programs

`secrets`, `secrets set`, `secrets delete`, `secrets import`, `projects` and `whoami` accept `--json` and write a single document to standard output. Errors go to standard error, with a non-zero exit code.

```sh
johnnycat secrets --json          # names, versions and dates; values only with --show
johnnycat secrets set A=1 --json  # {"changed": ["A"], "deleted": [], ...}
```

## Use with agents

A coding agent, such as Claude Code, uses the CLI with your login: what it does shows up in the audit log with your email. To keep the values out of the conversation:

- Prefer `johnnycat run -- command`: the secrets go straight to the process and nothing is printed.
- `johnnycat secrets` and `--json` list only the names. Avoid `--show`, `secrets get` and `secrets download`, which write the values to the output.
- Set the sensitive values yourself, with `johnnycat secrets set NAME`, which asks for the value without showing it. If the agent runs `secrets set NAME=value`, the value stays in the conversation and in the shell history.
- The agent has no interactive terminal, so removals and writes to production only go through with `--yes`. Read the command before approving.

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

## Configuration

The order is flag, environment variable, file.

| Flag | Variable | |
| --- | --- | --- |
| `--host` | `JOHNNYCAT_HOST` | API address; after login, it is remembered |
| `-p, --project` | `JOHNNYCAT_PROJECT` | name or id |
| `-e, --env` | `JOHNNYCAT_ENV` | environment |
| | `JOHNNYCAT_TOKEN` | token, in place of the login |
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
