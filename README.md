# johnnycat-cli

CLI for johnnycat, a secrets manager for small teams: it delivers the secrets straight to the process that needs them, with no `.env` file.

**Documentation:** [johnnycat.net/en/docs](https://johnnycat.net/en/docs/) ([em português](https://johnnycat.net/docs/)), also [for agents](https://johnnycat.net/llms.txt).

## Installation

On macOS and Linux:

```sh
(curl -Ls --tlsv1.2 --proto "=https" --retry 3 https://cli.johnnycat.net/install.sh || wget -t 3 -qO- https://cli.johnnycat.net/install.sh) | sh
```

The [script](install.sh) downloads the binary from the [Releases](https://github.com/guilhermevini/johnnycat-cli/releases), checks the SHA-256 sum and installs to `/usr/local/bin` or, without permission, to `~/.local/bin`. It does not call `sudo`. `JOHNNYCAT_VERSION=0.1.0` chooses the version and `JOHNNYCAT_INSTALL_DIR` the folder. For Windows, download the `.zip` from the Releases.

To update, from version 0.6.0 on:

```sh
johnnycat update            # downloads the latest version, checks its SHA-256 sum and replaces the binary
johnnycat update --check    # only tells whether there is a new version
johnnycat update --version 0.5.2   # a specific version, an earlier one included
```

Nothing is replaced if the sum does not match or if the new binary does not run. The command does not call `sudo`: where the binary sits in a folder you cannot write to, it says so and stops. No other command checks for new versions. Earlier versions update by running the installation line again.

With Go: `go install github.com/guilhermevini/johnnycat-cli@latest` (the binary comes out as `johnnycat-cli` and points to `localhost`; see [Configuration](#configuration)).

## Usage

```sh
johnnycat login                 # approve in the browser
johnnycat init                  # link the folder and import its .env
johnnycat run -- npm start      # run with the secrets in the environment
```

`init` writes `.johnnycat.yaml`, which has no secrets and can go to Git. [Get started](https://johnnycat.net/en/docs/) goes through each step.

| Command | What it does |
| --- | --- |
| `run [-e prd] -- cmd` | runs the command; `--command '...'` uses the shell |
| `run --mount FILE -- cmd` | hands the secrets over as a temporary file instead |
| `run --mount appsettings.json --nested -- cmd` | same, splitting names at `__` into nested JSON or YAML |
| `secrets [--show]` | lists names; `--show` includes the values |
| `secrets get NAME` | writes one value |
| `secrets set NAME` | asks for the value without showing it, or reads it from standard input |
| `secrets set A=1 B=2` | sets several (it stays in the shell history) |
| `secrets delete NAME...` | removes, after confirming |
| `init [--from FILE]` | links the folder, imports `.env`, fixes `.gitignore` |
| `setup` | only links the folder to a project and environment |
| `setup --token` | stores a service token for the folder, on a server |
| `secrets import FILE` | sets everything from a `.env` or JSON file |
| `secrets download -f env\|docker\|json\|yaml` | exports; `--nested` nests JSON and YAML at `__` |
| `secrets diff [ENV] OTHER` | compares two environments, without values |
| `secrets verify FILE` | checks a `.env` or JSON file against the environment, without values |
| `secrets copy NAME --to PROJECT/ENV` | copies secrets to another environment, without values |
| `projects`, `whoami`, `logout` | `whoami` also says when the service token in use expires (`expires_at` in `--json`) |
| `projects create NAME` | creates a project, with `--workspace` when you are in more than one |
| `tokens` | lists the service tokens of the project, without values |
| `tokens create NAME -e prd --store` | creates a service token and stores it for the folder, without showing it |
| `tokens revoke NAME` | revokes a service token, after confirming |

In an environment that inherits from another project's environment, `run` and `secrets download` deliver the inherited values too, and `secrets` and `secrets diff` say where each value comes from (`origin` and `inherited_from` in `--json`).

`secrets verify` and `secrets copy` do what would otherwise take printing values:

```sh
# did the migration change anything? names only, exit code 1 when something differs
johnnycat secrets verify .env -e prd

# does the running container have every secret, with the current values?
docker compose exec -T api cat /proc/1/environ | johnnycat secrets verify - --ignore-extra

# take a value to another project, or to another environment of this one
johnnycat secrets copy REDIS_URL -p api -e dev --to worker/dev
johnnycat secrets copy STRIPE_KEY -e stg --to prd
```

`tokens create` never prints the value unless asked to. It needs one destination: `--store` (this folder), `--copy` (the clipboard), `-o FILE` (a new file only your user reads) or `--reveal` (standard output, to pipe into another command such as `gh secret set`). The token is read-only and lasts 90 days unless `--write` and `--expires` say otherwise, and production asks for confirmation. These commands take the login of a person: an admin for tokens, a developer for projects.

```sh
# a new project, linked to this folder
johnnycat projects create billing
johnnycat setup --project billing --env dev

# a token for GitHub Actions, straight into the repository's secrets
johnnycat tokens create ci -e prd --reveal | gh secret set JOHNNYCAT_TOKEN

# a token for a server, stored for the application's folder over SSH
johnnycat tokens create deploy -e prd --reveal | ssh deploy@server 'cd /srv/app && johnnycat setup --token'

# replace a token before it expires, then revoke the old one
johnnycat tokens                                   # expiry and last use of each
johnnycat tokens create deploy-2028 -e prd --reveal | ssh deploy@server 'cd /srv/app && johnnycat setup --token'
johnnycat tokens revoke deploy
```

The [CLI reference](https://johnnycat.net/en/docs/cli/) covers programs that only read a file, importing JSON, comparing environments, confirmation, `--json` output and what happens without a connection.

## CI, servers and agents

- [CI and servers](https://johnnycat.net/en/docs/ci/): service tokens, GitHub Actions without a stored token, VPS and Docker, and [deploying a Compose stack with one project per service](https://johnnycat.net/en/docs/ci/#deploying-several-services).
- [Agents](https://johnnycat.net/en/docs/agents/): the [skill](skills/johnnycat/SKILL.md) that keeps the values out of the conversation, and how to install it.
- [Security](https://johnnycat.net/en/docs/security/): how secrets are stored. It is not zero-knowledge.

With systemd, the service token can come from a file that only root reads. `/etc/johnnycat/app.env` holds a single line, `JOHNNYCAT_TOKEN=jcs_...`, with owner root and mode 600:

```ini
# /etc/systemd/system/app.service
[Unit]
Description=app
Wants=network-online.target
After=network-online.target docker.service

[Service]
WorkingDirectory=/srv/app
EnvironmentFile=/etc/johnnycat/app.env
ExecStart=/usr/local/bin/johnnycat run -- docker compose up
SuccessExitStatus=130
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

`systemctl enable --now app` starts it, now and at boot. systemd reads the token file as root, so it can stay at mode 600 even when the service has a `User=`. The program does receive `JOHNNYCAT_TOKEN` in its environment, along with the secrets: use a read-only token. `SuccessExitStatus=130` is for `docker compose up`, which exits with 130 when it is stopped. If johnnycat cannot be reached when the service starts, `run` uses the encrypted copy of the last read.

Version 0.5.0 and earlier fail in a service without `User=` ("neither $XDG_CONFIG_HOME nor $HOME are defined"); there, add `Environment=HOME=/root`.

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
