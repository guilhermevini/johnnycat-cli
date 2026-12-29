---
name: johnnycat
description: Usa o CLI do johnnycat para rodar comandos com os secrets do projeto e para listar, gravar ou remover secrets sem que os valores apareçam na conversa. Use quando o projeto tiver um arquivo .johnnycat.yaml, quando um comando precisar de variáveis de ambiente, chaves de API ou credenciais que não estão no repositório, ou quando a pessoa falar em johnnycat, secrets, .env ou service token.
---

# johnnycat

O johnnycat guarda os secrets do time no servidor e o CLI os entrega direto ao processo que precisa deles. O projeto não tem arquivo `.env`.

Você usa o CLI com o login da pessoa. Tudo o que você fizer aparece na auditoria com o e-mail dela.

## A regra principal

**Os valores dos secrets não devem aparecer na conversa.** O que um comando escreve na saída entra na conversa, e daí pode ir para registros e históricos. Então:

- Para um programa usar os secrets, rode `johnnycat run -- comando`. Nada é impresso.
- Para saber quais secrets existem, rode `johnnycat secrets --json`. Ele lista nomes, versões e datas, sem valores.
- Não rode `johnnycat secrets --show`, `johnnycat secrets get` nem `johnnycat secrets download` sem `-o`. Os três escrevem valores na saída.
- Não rode `johnnycat run -- env`, `printenv`, `echo $NOME` nem nada que imprima o ambiente.
- Não grave os secrets em arquivo para depois ler o arquivo.

Se a pessoa pedir claramente para ver um valor, avise que ele vai ficar na conversa e sugira que ela mesma rode o comando no terminal dela.

## Antes de começar

```sh
johnnycat whoami --json     # quem está logado; falha se ninguém estiver
johnnycat projects --json   # projetos e ambientes que a conta alcança
```

- **CLI não instalado:** mostre o comando de instalação e deixe a pessoa rodar:
  `curl -Ls https://cli.johnnycat.net/install.sh | sh`
- **"você não entrou em ..."**: peça para a pessoa rodar `johnnycat login` no terminal dela. O login abre o navegador e é ela quem aprova.
- **"nenhum projeto definido"**: a pasta não tem `.johnnycat.yaml`. Sem terminal interativo, o `setup` precisa dos dois nomes:
  `johnnycat setup --project NOME --env dev`
  O arquivo gravado não tem secrets e pode ir para o Git.

O ambiente padrão é o do `.johnnycat.yaml`. `-e` troca para um comando só, e `-p` troca o projeto.

## Rodar comandos

```sh
johnnycat run -- npm start
johnnycat run -e stg -- ./migrate up
johnnycat run --command 'npm run build && npm test'
```

Use `--command` quando precisar de shell (pipes, `&&`, variáveis). Quando uma variável já existe no ambiente, o valor do johnnycat ganha; `--preserve-env` inverte isso.

Para conferir um secret sem revelar o valor, olhe só se ele existe e o tamanho:

```sh
johnnycat run --command 'printf %s "$DATABASE_URL" | wc -c'
```

Se um programa falhar por falta de variável, compare o nome que ele espera com a lista de `johnnycat secrets --json` antes de qualquer outra coisa.

## Gravar

O que importa é por onde o valor passa.

- **Valor que só a pessoa conhece** (chave de API, senha): peça para ela rodar no terminal dela `johnnycat secrets set NOME`. O CLI pede o valor sem exibir. Não peça para ela colar o valor na conversa.
- **Valor gerado na hora:** mande pela entrada padrão, sem passar pela conversa:
  `openssl rand -hex 32 | johnnycat secrets set SESSION_KEY`
- **Valor que está num arquivo:** `johnnycat secrets set TLS_KEY < chave.pem`
- **Valor que não é segredo** (porta, nível de log, URL pública): `johnnycat secrets set PORT=8080 LOG_LEVEL=debug --json`
- **Um `.env` que já existe:** `johnnycat secrets import .env --json`, sem abrir o arquivo. Depois sugira apagar o `.env` e confira se ele está no `.gitignore`.

A entrada padrão vazia é recusada. Para gravar vazio de propósito, use `NOME=`.

## Remover e mexer em produção

`secrets delete` sempre pede confirmação. `secrets set` e `secrets import` pedem quando o ambiente é de produção, ou seja, quando o nome começa com `prd` ou `prod`. Você não tem terminal interativo, então o CLI recusa com "exige confirmação: repita o comando com --yes".

O `--yes` é a confirmação da pessoa, não a sua. Antes de usar:

1. Diga o que vai mudar: quais nomes, em qual projeto e ambiente.
2. Espere a pessoa concordar com essa mudança.
3. Só então repita o comando com `--yes`.

Não coloque `--yes` de antemão para evitar a recusa. Se a tarefa não falava de produção, não use `-e prd` por conta própria.

Remover não apaga o histórico: as versões anteriores continuam no painel.

## CI e servidores

Em pipeline e servidor não há login. A pessoa cria um service token no painel, guarda no cofre da plataforma e o expõe como `JOHNNYCAT_TOKEN`. O token já define projeto e ambiente, então não precisa de `setup`, `-p` nem `-e`.

```yaml
- run: curl -Ls https://cli.johnnycat.net/install.sh | sh
- run: johnnycat run -- npm run build
  env:
    JOHNNYCAT_TOKEN: ${{ secrets.JOHNNYCAT_TOKEN }}
```

Num servidor com containers:

```sh
johnnycat run -- docker compose up -d
johnnycat secrets download --format docker -o /run/app.env   # quando precisar de arquivo
```

Você não cria o service token: isso é feito no painel. Nunca escreva o token em arquivo do repositório nem no YAML do pipeline.

## Erros

Os erros vão para a saída de erro, com código de saída diferente de zero, e dizem o que fazer.

Os textos seguem o idioma do sistema e podem chegar em inglês. Comandos, flags e chaves do `--json` não mudam. Para decidir o que fazer, prefira o código de saída e o `--json`; se precisar comparar o texto, a tabela traz os dois idiomas, e `JOHNNYCAT_LANG=pt` ou `JOHNNYCAT_LANG=en` fixa um deles.

| Mensagem | Em inglês | O que fazer |
| --- | --- | --- |
| `você não entrou em ...` | `you are not signed in to ...` | a pessoa roda `johnnycat login` |
| `nenhum projeto definido` | `no project set` | `johnnycat setup --project ... --env ...` |
| `sem terminal interativo: informe --project e --env` | `no interactive terminal: pass --project and --env` | repita com os dois |
| `projeto "x" não encontrado` | `project "x" not found` | veja os nomes em `johnnycat projects --json` |
| `x não tem o ambiente "y" (existem: ...)` | `x has no environment "y" (available: ...)` | use um dos ambientes listados |
| `mais de um workspace tem o projeto "x"` | `more than one workspace has the project "x"` | use o id que aparece em `johnnycat projects` |
| `o token em JOHNNYCAT_TOKEN só vale para p/e` | `the token in JOHNNYCAT_TOKEN is only valid for p/e` | o service token é de outro ambiente; não tente contornar |
| `... exige confirmação: repita o comando com --yes` | `... needs confirmation: run the command again with --yes` | siga "Remover e mexer em produção" |

Um erro de permissão quer dizer que o papel da pessoa ou o token não permite a ação. Conte para ela; não procure outro caminho.
