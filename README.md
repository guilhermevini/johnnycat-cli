# johnnycat-cli

CLI do johnnycat, um gerenciador de secrets para times pequenos: entrega os secrets direto ao processo que precisa deles, sem arquivo `.env`.

```sh
go build -o johnnycat .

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
| `secrets delete NOME...` | remove |
| `secrets import .env` | grava tudo de um arquivo |
| `secrets download -f env\|docker\|json\|yaml` | exporta |
| `projects`, `whoami`, `logout` | |

`setup` grava `.johnnycat.yaml`, que não tem secrets e pode ir para o Git.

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

O token do login fica no cofre do sistema (Keychain, Credential Manager ou Secret Service). Sem cofre, vai para um arquivo que só o seu usuário lê, e o CLI avisa. HTTP sem TLS só é aceito em localhost.

O endereço padrão é `http://localhost:8080`. Para distribuir com outro:

```sh
go build -ldflags "-X github.com/guilhermevini/johnnycat-cli/internal/cli.DefaultHost=https://seu-servidor -X github.com/guilhermevini/johnnycat-cli/internal/cli.Version=0.1.0" -o johnnycat .
```

## Licença

[Apache-2.0](LICENSE).
