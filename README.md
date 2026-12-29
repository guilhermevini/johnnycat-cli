# johnnycat-cli

CLI do johnnycat, um gerenciador de secrets para times pequenos: entrega os secrets direto ao processo que precisa deles, sem arquivo `.env`.

## Instalação

Em macOS e Linux:

```sh
(curl -Ls --tlsv1.2 --proto "=https" --retry 3 https://cli.johnnycat.net/install.sh || wget -t 3 -qO- https://cli.johnnycat.net/install.sh) | sh
```

O [script](install.sh) baixa o binário das [Releases](https://github.com/guilhermevini/johnnycat-cli/releases), confere a soma SHA-256 e instala em `/usr/local/bin` ou, sem permissão, em `~/.local/bin`. Ele não chama `sudo`. `JOHNNYCAT_VERSION=0.1.0` escolhe a versão e `JOHNNYCAT_INSTALL_DIR` a pasta. Para Windows, baixe o `.zip` das Releases.

Com Go: `go install github.com/guilhermevini/johnnycat-cli@latest` (o binário sai como `johnnycat-cli` e aponta para `localhost`; veja [Configuração](#configuração)).

## Uso

```sh
johnnycat login                 # aprova pelo navegador
johnnycat setup                 # liga a pasta a um projeto e ambiente
johnnycat run -- npm start      # roda com os secrets no ambiente
```

| Comando | O que faz |
| --- | --- |
| `run [-e prd] -- cmd` | roda o comando; `--command '...'` usa o shell |
| `secrets [--show]` | lista nomes; `--show` inclui os valores |
| `secrets get NOME` | escreve um valor |
| `secrets set NOME` | pede o valor sem exibir, ou lê da entrada padrão |
| `secrets set A=1 B=2` | grava vários (fica no histórico do shell) |
| `secrets delete NOME...` | remove, depois de confirmar |
| `secrets import .env` | grava tudo de um arquivo |
| `secrets download -f env\|docker\|json\|yaml` | exporta |
| `projects`, `whoami`, `logout` | |

`setup` grava `.johnnycat.yaml`, que não tem secrets e pode ir para o Git.

## Confirmação

`secrets delete` sempre pergunta antes de remover. `secrets set` e `secrets import` perguntam quando o ambiente é de produção (o nome começa com `prd` ou `prod`). Sem terminal interativo, como em scripts, CI e agentes, o comando recusa e pede `--yes`:

```sh
johnnycat secrets delete API_KEY --yes
johnnycat secrets set PORT=8080 -e prd --yes
```

A confirmação protege contra engano. Quem pode alterar o quê continua sendo decidido pelo papel da pessoa ou pelo service token.

## Saída para programas

`secrets`, `secrets set`, `secrets delete`, `secrets import`, `projects` e `whoami` aceitam `--json` e escrevem um único documento na saída padrão. Erros vão para a saída de erro, com código de saída diferente de zero.

```sh
johnnycat secrets --json          # nomes, versões e datas; valores só com --show
johnnycat secrets set A=1 --json  # {"changed": ["A"], "deleted": [], ...}
```

## Uso com agentes

Um agente de código, como o Claude Code, usa o CLI com o seu login: o que ele faz aparece na auditoria com o seu e-mail. Para os valores não irem parar na conversa:

- Prefira `johnnycat run -- comando`: os secrets vão direto ao processo e nada é impresso.
- `johnnycat secrets` e `--json` listam só os nomes. Evite `--show`, `secrets get` e `secrets download`, que escrevem os valores na saída.
- Grave você mesmo os valores sensíveis, com `johnnycat secrets set NOME`, que pede o valor sem exibir. Se o agente rodar `secrets set NOME=valor`, o valor fica na conversa e no histórico do shell.
- O agente não tem terminal interativo, então remoções e gravações em produção só passam com `--yes`. Leia o comando antes de aprovar.

Essas regras estão numa [skill](skills/johnnycat/SKILL.md) que o agente carrega sozinho quando o assunto aparece. Para instalar no Claude Code, copie a pasta para `~/.claude/skills/` (vale para todos os seus projetos) ou para `.claude/skills/` do repositório (vale para o time):

```sh
git clone --depth 1 https://github.com/guilhermevini/johnnycat-cli /tmp/johnnycat-cli
mkdir -p ~/.claude/skills && cp -R /tmp/johnnycat-cli/skills/johnnycat ~/.claude/skills/
```

## CI e servidores

Crie um service token no painel e defina `JOHNNYCAT_TOKEN`. Ele já determina o projeto e o ambiente, então não precisa de `setup`:

```sh
JOHNNYCAT_HOST=https://seu-servidor JOHNNYCAT_TOKEN=jcs_... johnnycat run -- ./deploy.sh
```

## Configuração

A ordem é flag, variável de ambiente, arquivo.

| Flag | Variável | |
| --- | --- | --- |
| `--host` | `JOHNNYCAT_HOST` | endereço da API; depois do login, fica lembrado |
| `-p, --project` | `JOHNNYCAT_PROJECT` | nome ou id |
| `-e, --env` | `JOHNNYCAT_ENV` | ambiente |
| | `JOHNNYCAT_TOKEN` | token, no lugar do login |
| | `JOHNNYCAT_LANG` | idioma dos textos: `pt` ou `en` |

O token do login fica no cofre do sistema (Keychain, Credential Manager ou Secret Service). Sem cofre, vai para um arquivo que só o seu usuário lê, e o CLI avisa. HTTP sem TLS só é aceito em localhost.

Os binários publicados apontam para `https://app.johnnycat.net`. Compilado do código, o endereço padrão é `http://localhost:8080`. Para compilar com outro:

```sh
go build -ldflags "-X github.com/guilhermevini/johnnycat-cli/internal/cli.DefaultHost=https://seu-servidor -X github.com/guilhermevini/johnnycat-cli/internal/cli.Version=0.1.0" -o johnnycat .
```

## Idioma

O CLI fala português e inglês. Ele segue o idioma do sistema (`LC_ALL`, `LC_MESSAGES` ou `LANG`, nessa ordem; no Windows, o idioma da interface) e usa inglês quando o sistema está em qualquer outro idioma. `JOHNNYCAT_LANG` escolhe na mão e aceita `pt`, `pt-BR`, `en`, `en-US` e parecidos:

```sh
JOHNNYCAT_LANG=pt johnnycat secrets
export JOHNNYCAT_LANG=en
```

O idioma muda só os textos: ajuda, perguntas, mensagens, títulos e datas das tabelas. Comandos, flags, chaves do `--json` e formatos de exportação são os mesmos nos dois. Em inglês a confirmação se responde com `y`; em português, com `s` ou `y`. As mensagens de erro que vêm da API chegam no mesmo idioma.

## Licença

[Apache-2.0](LICENSE).
