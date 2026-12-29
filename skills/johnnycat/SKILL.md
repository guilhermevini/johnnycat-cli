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
- **"you are not signed in to ..."**: ask the person to run `johnnycat login` in their terminal. The login opens the browser and they are the one who approves.
- **"no project set"**: the folder has no `.johnnycat.yaml`. Without an interactive terminal, `setup` needs both names:
  `johnnycat setup --project NAME --env dev`
  The file it writes has no secrets and can go to Git.

The default environment is the one in `.johnnycat.yaml`. `-e` switches it for a single command, and `-p` switches the project.

## Running commands

```sh
johnnycat run -- npm start
johnnycat run -e stg -- ./migrate up
johnnycat run --command 'npm run build && npm test'
```

Use `--command` when you need a shell (pipes, `&&`, variables). When a variable already exists in the environment, the johnnycat value wins; `--preserve-env` reverses that.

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
- **A `.env` that already exists:** `johnnycat secrets import .env --json`, without opening the file. Then suggest deleting the `.env` and check that it is in `.gitignore`.

Empty standard input is refused. To set an empty value on purpose, use `NAME=`.

## Removing and touching production

`secrets delete` always asks for confirmation. `secrets set` and `secrets import` ask when the environment is a production one, that is, when the name starts with `prd` or `prod`. You have no interactive terminal, so the CLI refuses with "needs confirmation: run the command again with --yes".

The `--yes` is the person's confirmation, not yours. Before using it:

1. Say what is going to change: which names, in which project and environment.
2. Wait for the person to agree to that change.
3. Only then run the command again with `--yes`.

Do not add `--yes` in advance to avoid the refusal. If the task did not mention production, do not use `-e prd` on your own.

Removing does not erase the history: the previous versions remain in the dashboard.

## CI and servers

In a pipeline and on a server there is no login. The person creates a service token in the dashboard, stores it in the platform's secret store and exposes it as `JOHNNYCAT_TOKEN`. The token already defines the project and the environment, so there is no need for `setup`, `-p` or `-e`.

```yaml
- run: curl -Ls https://cli.johnnycat.net/install.sh | sh
- run: johnnycat run -- npm run build
  env:
    JOHNNYCAT_TOKEN: ${{ secrets.JOHNNYCAT_TOKEN }}
```

On a server with containers:

```sh
johnnycat run -- docker compose up -d
johnnycat secrets download --format docker -o /run/app.env   # when a file is needed
```

You do not create the service token: that is done in the dashboard. Never write the token in a repository file or in the pipeline YAML.

## Errors

Errors go to standard error, with a non-zero exit code, and say what to do.

The texts follow the system language and may come in Portuguese. Commands, flags and `--json` keys do not change. To decide what to do, prefer the exit code and `--json`; if you need to compare the text, the table has both languages, and `JOHNNYCAT_LANG=pt` or `JOHNNYCAT_LANG=en` pins one of them.

| Message | In Portuguese | What to do |
| --- | --- | --- |
| `you are not signed in to ...` | `você não entrou em ...` | the person runs `johnnycat login` |
| `no project set` | `nenhum projeto definido` | `johnnycat setup --project ... --env ...` |
| `no interactive terminal: pass --project and --env` | `sem terminal interativo: informe --project e --env` | run it again with both |
| `project "x" not found` | `projeto "x" não encontrado` | see the names in `johnnycat projects --json` |
| `x has no environment "y" (available: ...)` | `x não tem o ambiente "y" (existem: ...)` | use one of the listed environments |
| `more than one workspace has the project "x"` | `mais de um workspace tem o projeto "x"` | use the id shown in `johnnycat projects` |
| `the token in JOHNNYCAT_TOKEN is only valid for p/e` | `o token em JOHNNYCAT_TOKEN só vale para p/e` | the service token belongs to another environment; do not try to work around it |
| `... needs confirmation: run the command again with --yes` | `... exige confirmação: repita o comando com --yes` | follow "Removing and touching production" |

A permission error means that the person's role or the token does not allow the action. Tell them; do not look for another way.
