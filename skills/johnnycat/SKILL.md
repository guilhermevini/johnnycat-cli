---
name: johnnycat
description: Uses the johnnycat CLI to run commands with the project's secrets and to list, set or remove secrets without the values showing up in the conversation. Use when the project has a .johnnycat.yaml file, when a command needs environment variables, API keys or credentials that are not in the repository, or when the person mentions johnnycat, secrets, .env or service token.
---

# johnnycat

johnnycat keeps the team's secrets on the server and the CLI delivers them straight to the process that needs them. The project has no `.env` file.

You use the CLI with the person's login. Everything you do shows up in the audit log with their email.

## The main rule

**The values of the secrets must not show up in the conversation.** What a command writes to the output enters the conversation, and from there it can go to logs and histories. So:

- For a program to use the secrets, run `johnnycat run -- command`. Nothing is printed.
- To know which secrets exist, run `johnnycat secrets --json`. It lists names, versions and dates, without values.
- To know what is missing in an environment, run `johnnycat secrets diff OTHER --names-only --json` (or `diff ENV OTHER`). It compares names only, shows no value and exits with code 1 when something differs: that exit code is the answer, not a failure. Without `--names-only` it also says which values differ, still without showing them; that form needs a person's login and is recorded in the audit log.
- To check that a file and an environment have the same values, run `johnnycat secrets verify FILE --json`. It answers with names only and exits with code 1 when something differs. Do not compare hashes, and do not open the file.
- To take a value from one environment to another, run `johnnycat secrets copy NAME --to PROJECT/ENV --json`. Do not chain `run` or `secrets get` into `secrets set`.
- Do not run `johnnycat secrets --show`, `johnnycat secrets get` or `johnnycat secrets download` without `-o`. All three write values to the output.
- Do not run `johnnycat run -- env`, `printenv`, `echo $NAME` or anything that prints the environment.
- Do not write the secrets to a file to read the file afterwards.

If the person clearly asks to see a value, warn them that it will stay in the conversation and suggest that they run the command themselves in their terminal.

## Before you start

```sh
johnnycat whoami --json     # who is signed in; fails if nobody is
johnnycat projects --json   # projects and environments the account can reach
```

- **CLI not installed:** show the install command and let the person run it:
  `curl -Ls https://cli.johnnycat.net/install.sh | sh`
- **"unknown command" or a missing flag**: the CLI may be old. `johnnycat update --check --json` shows `current` and `latest` (from 0.6.0 on; before that, the install command updates). Updating replaces a program on the person's machine: suggest `johnnycat update` and let them run it.
- **"you are not signed in to ..."**: ask the person to run `johnnycat login` in their terminal. The login opens the browser and they are the one who approves.
- **"no project set"**: the folder has no `.johnnycat.yaml`. Without an interactive terminal, `setup` needs both names:
  `johnnycat setup --project NAME --env dev`
  The file it writes has no secrets and can go to Git.
- **The folder has a `.env`** (or an `appsettings.json`) and is not using johnnycat yet: see "Starting a project" below.
- **The project does not exist yet** (`project "x" not found`, and it is not in `johnnycat projects --json`): if the person asked for a new project, create it as in "Creating projects and service tokens". Do not create one to get around a typo: check the name with them first.

The default environment is the one in `.johnnycat.yaml`. `-e` switches it for a single command, and `-p` switches the project.

## Starting a project

`johnnycat init` links the folder, imports the `.env` and takes care of `.gitignore` in one command. You have no interactive terminal, so it needs the names and `--yes`:

```sh
johnnycat init --project NAME --env dev --yes --json
johnnycat init --project NAME --env dev --yes --json --from appsettings.json
```

For an application that has no project in johnnycat yet, create the project first, when the person asks for it, and then link the folder:

```sh
johnnycat projects create NAME --json
johnnycat init --project NAME --env dev --yes --json
```

- Do not open the file to look at it. The command reads it, and the output has only the names.
- `--yes` here is a confirmation like any other: first say which file goes to which project and environment, and wait for the person to agree. For a production environment, follow "Removing and touching production".
- In a folder that already has `.johnnycat.yaml`, `--project` and `--env` can be left out: the linked target is reused.
- Without a `.env` and without `--from`, it only links the folder.
- The JSON document says what happened: `imported` (names), `skipped` (JSON paths with no value), `gitignore_changed`, `git_tracked` and `file_in_place`.
- If `git_tracked` is true, the file is in the Git history. Tell the person that those values must be rotated and that `git rm --cached FILE` takes the file out of the index. Do not run it or rewrite the history on your own.
- `init` never deletes the file without a person at the terminal. Do not delete it yourself: tell the person it is still there (`file_in_place`) and let them decide.

## Running commands

```sh
johnnycat run -- npm start
johnnycat run -e stg -- ./migrate up
johnnycat run --command 'npm run build && npm test'
```

Use `--command` when you need a shell (pipes, `&&`, variables). When a variable already exists in the environment, the johnnycat value wins; `--preserve-env` reverses that.

When the program only reads configuration from a file, mount one instead of downloading it:

```sh
johnnycat run --mount .env -- npm start
johnnycat run --mount config.json -- ./app
```

The file exists only while the command runs, is a pipe with nothing written to disk (Linux and macOS) and is removed at the end. Do not open it yourself: reading it prints the values. `--mount` refuses a path that already exists, so pick a name that is free, and with it the values are not in the environment variables. It does not work for a container reading through a bind mount, nor on Windows.

For a program that reads a tree, like .NET's `appsettings.json`, add `--nested` (JSON and YAML only): `DB__HOST` becomes `{"DB": {"HOST": "…"}}`. Every value stays text, and a name that is both a value and a group (`DB` and `DB__HOST`) makes the command stop.

An environment may inherit secrets from an environment of another project. `johnnycat secrets --json` marks each one with `origin` (`own` or `inherited`) and `inherited_from`. An inherited secret cannot be changed or deleted from here: `secrets delete` refuses it. Change it in the project it comes from, or `secrets set` the same name here to give this environment a value of its own.

To check a secret without revealing the value, look only at whether it exists and at its size:

```sh
johnnycat run --command 'printf %s "$DATABASE_URL" | wc -c'
```

If a program fails for lack of a variable, compare the name it expects with the list from `johnnycat secrets --json` before anything else.

## Setting

What matters is where the value passes through.

- **A value only the person knows** (API key, password): ask them to run `johnnycat secrets set NAME` in their terminal. The CLI asks for the value without showing it. Do not ask them to paste the value into the conversation.
- **A value generated on the spot:** send it through standard input, without passing through the conversation:
  `openssl rand -hex 32 | johnnycat secrets set SESSION_KEY`
- **A value that is in a file:** `johnnycat secrets set TLS_KEY < key.pem`
- **A value that is not a secret** (port, log level, public URL): `johnnycat secrets set PORT=8080 LOG_LEVEL=debug --json`
- **A `.env` that already exists:** `johnnycat secrets import .env --json`, without opening the file. Then suggest deleting the `.env` and check that it is in `.gitignore`. In a folder that is not linked yet, `johnnycat init` does all of that.
- **A JSON file, such as `appsettings.json`:** `johnnycat secrets import appsettings.json --json`, also without opening it. See "Importing JSON".

Empty standard input is refused. To set an empty value on purpose, use `NAME=`.

### Importing JSON

The path of each value becomes the name: levels joined with `__`, the index for lists, all in upper case.

```json
{ "Logging": { "LogLevel": { "Default": "Warning" } }, "Cors": { "Origins": ["https://a.com"] }, "Proxy": null }
```

becomes `LOGGING__LOGLEVEL__DEFAULT` and `CORS__ORIGINS__0`. Numbers and booleans keep the spelling of the file. Comments and a trailing comma are accepted.

- `null`, empty text, empty objects and empty lists are skipped. With `--json` they come in the `skipped` array, as paths such as `Proxy` or `A:B`. Tell the person, so they do not assume those went in.
- The import is all or nothing. It refuses a key with a character other than letters, digits and `_`, a name that starts with a digit or passes 128 characters, and two paths that give the same name. The message cites the path. Do not rename keys on your own to get around it: show the message and let the person fix the file.
- The format comes from the `.json` extension or from the content. `--format env|json` forces it.
- The CLI imports the whole file, and an `appsettings.json` usually mixes secrets with plain configuration. If the person wants only some of the keys, recommend the import in the dashboard, where each line can be dropped before saving.

## Removing and touching production

`secrets delete` always asks for confirmation. `secrets set` and `secrets import` ask when the environment is marked as production in the dashboard, whatever its name. You have no interactive terminal, so the CLI refuses with "needs confirmation: run the command again with --yes".

The `--yes` is the person's confirmation, not yours. Before using it:

1. Say what is going to change: which names, in which project and environment.
2. Wait for the person to agree to that change.
3. Only then run the command again with `--yes`.

Do not add `--yes` in advance to avoid the refusal. If the task did not mention production, do not use `-e prd` on your own.

Removing does not erase the history: the previous versions remain in the dashboard.

## CI and servers

In a pipeline and on a server there is no login: the machine uses a service token. The person creates it in the dashboard, or asks you to create it (see "Creating projects and service tokens"); it is kept in the platform's secret store and exposed as `JOHNNYCAT_TOKEN`. The token already defines the project and the environment, so there is no need for `setup`, `-p` or `-e`.

```yaml
- run: curl -Ls https://cli.johnnycat.net/install.sh | sh
- run: johnnycat run -- npm run build
  env:
    JOHNNYCAT_TOKEN: ${{ secrets.JOHNNYCAT_TOKEN }}
```

In GitHub Actions there is a way with no stored secret. An admin creates a rule for the repository in the dashboard (project, Service tokens, "GitHub Actions without a stored token") and gives you its identifier, which is not a secret. The job needs `id-token: write`:

```yaml
permissions:
  id-token: write
  contents: read
steps:
  - run: curl -Ls https://cli.johnnycat.net/install.sh | sh
  - run: johnnycat run -- npm run build
    env:
      JOHNNYCAT_IDENTITY: <identifier of the rule>
```

`johnnycat whoami --json` then shows `"token_source": "oidc"`. An `oidc_denied` error says what does not match (repository, branch or GitHub environment); fix the workflow or ask the person to adjust the rule. You cannot create the rule yourself.

On a server with containers:

```sh
johnnycat run -- docker compose up -d
johnnycat secrets download --format docker -o /run/app.env   # when a file is needed
```

When each service of one `compose.yaml` has its own project, each has its own token, kept for a subfolder named after the service. Never run `docker compose up -d` for the whole stack: bring up one service at a time, in `depends_on` order, from its folder, with `--no-deps`:

```sh
cd /srv/app/api && johnnycat run -- docker compose -f /srv/app/compose.yaml up -d --no-deps --wait api
cd /srv/app/migrate && johnnycat run -- docker compose -f /srv/app/compose.yaml run --rm --no-deps -T migrate
```

The second form is for a service that runs and ends (a migration, an init container): `up --wait` fails on it with "exited (0)" even when it succeeded. Services with no secrets come up by name, outside `johnnycat run`. The full deploy script is at https://johnnycat.net/en/docs/ci/#deploying-several-services.

As a systemd service, the token comes from a file that only root reads (mode 600, a single `JOHNNYCAT_TOKEN=` line), which the person creates:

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

`SuccessExitStatus=130` is for `docker compose up`, which exits with 130 when stopped. If the log says "neither $XDG_CONFIG_HOME nor $HOME are defined", the CLI is 0.5.0 or older: add `Environment=HOME=/root` or update it.

On a server where the person wants the token to stay, it can be stored for the application's folder instead of living in a shell profile:

```sh
johnnycat setup --token < /path/to/token-file
```

After that, commands in that folder work without `JOHNNYCAT_TOKEN`, and `johnnycat whoami --json` shows `"token_source": "folder"` and, for a token that expires, the date in `expires_at`. The person provides the token file or types the value at the prompt. Never put the token on the command line, in `echo`, or in a file inside the repository, and never read the token file yourself.

`johnnycat run` keeps an encrypted copy of the last secrets read and uses it when the server cannot be reached, with a warning that starts with "Warning: using the copy of the secrets" ("Aviso: usando a cópia dos secrets"). Tell the person when you see it: the values may be out of date. A refused token (401, 403) is never worked around, and it deletes the copy. `--no-fallback` turns the copy off.

Never write the token in a repository file or in the pipeline YAML.

## Checking and copying

**Checking a file against an environment.** After an import, or before the person deletes a `.env`:

```sh
johnnycat secrets verify .env --json
johnnycat secrets verify appsettings.json -e prd --json
```

```json
{
  "different": ["API_KEY"],
  "environment": "prd",
  "equal": 2,
  "file": ".env",
  "only_in_environment": ["NEW_ONE"],
  "only_in_file": ["LOCAL_ONLY"],
  "project_id": "F2HWJBCQVSD5B776IKGVBQ4Y5D"
}
```

Exit code 0 means every name has the same value; 1 means the lists above are not empty, and that is the answer, not a failure; anything else is an error (file missing, not signed in). The comparison is exact, and inherited values count. Tell the person the names; you still do not know the values, and you do not need them. The read is recorded in the audit log.

**Checking what a running container received.** The variables of the process, separated by NUL, with `--ignore-extra` so that `PATH` and the like do not count:

```sh
docker compose exec -T api cat /proc/1/environ | johnnycat secrets verify - --ignore-extra --json
```

Never use plain `env` for this, and never print `/proc/1/environ` without the pipe: it holds the values. A name under `different` after the person changed a value means the container has the old one and needs a new deploy; a name under `only_in_environment` is not being passed to the container (in Compose, it is missing under `environment`).

**Copying between environments.** With the person's login, to another project or to another environment of the same one:

```sh
johnnycat secrets copy REDIS_URL -p api -e dev --to worker/dev --json
johnnycat secrets copy STRIPE_KEY WEBHOOK_SECRET -e stg --to prd --yes --json
```

Nothing is written if a name is missing in the source. A production destination needs `--yes`: follow "Removing and touching production". When several services need the same value, suggest inheritance instead (set up in the dashboard): a copy has to be repeated every time the value changes.

## Creating projects and service tokens

With the person's login, the CLI creates projects and manages service tokens. A service token gives a machine access to an environment, so **create or revoke one only when the person asks for it**, for the project and environment they named. If they did not say which environment, or whether the token writes, ask.

```sh
johnnycat projects create NAME --json                 # add --workspace NAME when the person is in more than one
johnnycat tokens --json                               # names, environments, dates and ids; no values
johnnycat tokens create NAME -e ENV --store --json    # for this folder: nothing is shown
johnnycat tokens revoke NAME --yes --json
```

The value of a new token exists only when it is created, and it must not show up in the conversation. `tokens create` refuses to run without a destination:

- `--store` keeps it for the current folder and links the folder, like `setup --token`. Use it when the token is for this machine.
- `--copy` sends it to the person's clipboard. Use it when the person will paste it somewhere themselves, and tell them it is there.
- `-o FILE` writes it to a new file only their user reads, outside the repository. Tell the person where it is. **Never open, print or copy that file**, and never pass it to a command that prints it.
- `--reveal` prints the value. Use it **only piped straight into the command that stores it**, never alone and never into a file or a variable you read:

```sh
johnnycat tokens create ci -e prd --yes --reveal | gh secret set JOHNNYCAT_TOKEN
```

The token is read-only and expires in 90 days; `--write` and `--expires 7|30|90|365|never` change that only when the person asks. A production environment needs `--yes`: pass it only after the person confirmed that environment. `tokens revoke` stops whatever uses the token right away, so confirm the name and the environment with the person first; when the name is repeated, the error lists the ids.

A refusal with `forbidden` means the person is not an admin of the workspace: tell them, do not look for another way.

### Examples

A new service, from nothing to running with its own token on this machine:

```sh
johnnycat projects create billing --json
johnnycat init --project billing --env dev --yes --json
johnnycat tokens create local -e dev --store --json
johnnycat run -- npm start
```

A token for a GitHub Actions workflow. The value goes from one command to the other and is never in the output you read:

```sh
johnnycat tokens create ci -p billing -e prd --yes --reveal | gh secret set JOHNNYCAT_TOKEN
gh secret list        # names only: confirms it is there
```

A token for a server the person reaches over SSH, stored for the application's folder there:

```sh
johnnycat tokens create deploy -p billing -e prd --yes --reveal | ssh deploy@server 'cd /srv/app && johnnycat setup --token'
ssh deploy@server 'cd /srv/app && johnnycat whoami --json'    # token_source "folder", name "deploy"
```

If the command after the `|` fails, the token exists and its value is lost. Say so, revoke it and start again:

```sh
johnnycat tokens revoke deploy -p billing --yes --json
```

Replacing a token that is about to expire, without a moment in which the deploy has none. The new one has another name, and the old one is revoked only after the new one is seen working:

```sh
johnnycat tokens --json -p billing                     # expires_at and last_used_at of each
johnnycat tokens create deploy-2028 -p billing -e prd --yes --reveal | ssh deploy@server 'cd /srv/app && johnnycat setup --token'
ssh deploy@server 'cd /srv/app && johnnycat whoami --json'
johnnycat tokens revoke deploy -p billing --yes --json
```

Finding tokens nobody uses, to suggest revoking them. The list has `last_used_at` (null when never used); revoke only what the person picks:

```sh
johnnycat tokens --json -p billing
```

What `tokens create --json` answers, with `--store`. There is no `token` key unless `--reveal` was given:

```json
{
  "can_write": false,
  "delivered": "folder",
  "environment": "prd",
  "expires_at": "2027-03-30T17:20:11Z",
  "id": "448a8d8d-d674-4e47-b100-92cd3f298c68",
  "name": "deploy",
  "path": "/srv/app",
  "project": "billing",
  "project_id": "PGK37EDXIMNQDQWZ7FFHTJTHH4"
}
```

`delivered` is `folder`, `clipboard`, `file` or `stdout`. With `--reveal --json` the document includes `token`: do not use the two together unless the output goes into a pipe.

## Errors

Errors go to standard error, with a non-zero exit code, and say what to do.

The texts follow the system language and may come in Portuguese. Commands, flags and `--json` keys do not change. To decide what to do, prefer the exit code and `--json`; if you need to compare the text, the table has both languages, and `JOHNNYCAT_LANG=pt` or `JOHNNYCAT_LANG=en` pins one of them.

| Message | In Portuguese | What to do |
| --- | --- | --- |
| `you are not signed in to ...` | `você não entrou em ...` | the person runs `johnnycat login` |
| `no project set` | `nenhum projeto definido` | `johnnycat setup --project ... --env ...` |
| `no interactive terminal: pass --project and --env` | `sem terminal interativo: informe --project e --env` | run it again with both |
| `init cannot ask here (...): pass --project, --env, --yes` | `init não tem como perguntar aqui (...): informe --project, --env, --yes` | pass the flags it lists; `--yes` only after the person agrees |
| `FILE: invalid JSON on line N` | `FILE: JSON inválido na linha N` | the file is not JSON; if it is a `.env`, use `--format env` |
| `FILE: the JSON must be an object, ...` | `FILE: o JSON precisa ser um objeto, ...` | the file is a list or a single value; nothing to import |
| `FILE: key "A:my-key": only letters, digits and _ ...` | `FILE: chave "A:my-key": só letras, números e _ ...` | the person renames the key in the file |
| `FILE: "x" and "y" would become the same name, N` | `FILE: "x" e "y" virariam o mesmo nome, N` | the person removes or renames one of the two |
| `FILE: "x" would become the name N, which starts with a digit` | `FILE: "x" viraria o nome N, que começa com número` | the person renames the key |
| `FILE: "x" would become a name with N characters; the limit is 128` | `FILE: "x" viraria um nome com N caracteres; o limite é 128` | the person shortens the keys |
| `project "x" not found` | `projeto "x" não encontrado` | see the names in `johnnycat projects --json` |
| `x has no environment "y" (available: ...)` | `x não tem o ambiente "y" (existem: ...)` | use one of the listed environments |
| `more than one workspace has the project "x"` | `mais de um workspace tem o projeto "x"` | use the id shown in `johnnycat projects` |
| `the token in JOHNNYCAT_TOKEN is only valid for p/e` | `o token em JOHNNYCAT_TOKEN só vale para p/e` | the service token belongs to another environment; do not try to work around it |
| `This workspace requires two-step verification…` | `Este workspace exige a verificação em duas etapas…` | the workspace owner requires it and the person has not turned it on; tell them to do it in the dashboard, on the Account page. You cannot do it for them. |
| `nothing was written: p/e has no NAME` | `nada foi gravado: p/e não tem NAME` | `secrets copy`: the name is not in the source; check it with `johnnycat secrets --json` |
| `the source and the destination are the same environment (p/e)` | `a origem e o destino são o mesmo ambiente (p/e)` | fix `--to` |
| `-: line N: missing equals sign` (in `secrets verify -`) | `-: linha N: falta o sinal de igual` | the input is the output of plain `env`; read `/proc/1/environ` or use `env -0` |
| `nothing was created: say where the value goes, with --store ...` | `nada foi criado: diga para onde o valor vai, com --store ...` | `tokens create` needs one destination; see "Creating projects and service tokens" |
| `nothing was created: no clipboard program was found ...` | `nada foi criado: não achei um programa de área de transferência ...` | use `--store`, or a pipe with `--reveal` |
| `nothing was created: FILE already exists, and is not overwritten` | `nada foi criado: FILE já existe, e não é sobrescrito` | choose another path; do not delete the person's file |
| `this command takes a person's login, and a service token is in use` | `esse comando é para o login de uma pessoa, e um service token está em uso` | `JOHNNYCAT_TOKEN` holds a service token; the person runs `johnnycat login` and the command runs without the variable |
| `you are in more than one workspace: pass --workspace (A, B)` | `você está em mais de um workspace: informe --workspace (A, B)` | ask the person which one and pass `--workspace` |
| `more than one service token is named "x"; none was revoked ...` | `mais de um service token se chama "x"; nenhum foi revogado ...` | confirm with the person and pass the id, or `-e` |
| `no service token "x" in p` | `nenhum service token "x" em p` | see the names in `johnnycat tokens --json` |
| `... needs confirmation: run the command again with --yes` | `... exige confirmação: repita o comando com --yes` | follow "Removing and touching production" |

A permission error means that the person's role or the token does not allow the action. Tell them; do not look for another way.
