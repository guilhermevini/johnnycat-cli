package i18n

// T tem todos os textos que a pessoa lê. Um texto novo entra aqui nos dois
// idiomas; o teste do pacote falha se um deles faltar ou se os verbos de
// formatação forem diferentes.
//
// Nomes de comandos, flags, chaves do JSON e formatos de exportação não são
// textos: ficam no código e são iguais nos dois idiomas.
var T = struct {
	// Geral
	ErrorLine, ExitCode, HintLogin, HintNotFound, NotSignedIn, Cancelled Msg
	RootShort, FlagHost, FlagProject, FlagEnv, FlagJSON                  Msg

	// login, logout, whoami
	LoginShort, LoginApprove, LoginCancelled, LoginNoKeyring, LoginDone Msg
	LogoutShort, LogoutNotSignedIn, LogoutNotRevoked, LogoutDone        Msg
	WhoamiShort, WhoamiService                                          Msg

	// projects, setup
	ProjectsShort, ColProject, ColWorkspace, ColEnvironments   Msg
	SetupShort, SetupLong, SetupNoProjects, SetupNoEnvironment Msg
	SetupDone, PromptProject, PromptEnvironment                Msg
	ChooseEmpty, ChooseNoTerminal                              Msg

	// Projeto e ambiente em uso
	ProjectFileHeader, ProjectNotFound, ProjectAmbiguous, TokenScope Msg
	NoProject, NeedEnv                                               Msg

	// run
	RunUse, RunShort, RunExample, RunNeedCommand Msg
	FlagCommand, FlagPreserveEnv                 Msg

	// secrets
	SecretsShort, FlagShow, ColName, ColValue, ColVersion              Msg
	ColChangedBy, ColChangedAt, DateLayout                             Msg
	GetUse, GetShort                                                   Msg
	SetUse, SetShort, SetLong, SetExample, SetBadFormat                Msg
	ValuePrompt, EmptyStdin                                            Msg
	DeleteUse, DeleteShort                                             Msg
	ImportUse, ImportShort, ImportEmpty                                Msg
	ConfirmHelp, FlagYes, AndMore                                      Msg
	ConfirmSetPrompt, ConfirmDeletePrompt                              Msg
	ConfirmSetRequired, ConfirmDeleteRequired, CancelledNothingChanged Msg
	Changed, Deleted, NothingChanged                                   Msg
	DownloadShort, FlagOutput, BadFormat, Downloaded, DockerLineBreak  Msg

	// Cliente da API
	InvalidHost, NotHTTPS, Unreachable, BadStatus, BadResponse Msg

	// Arquivo .env
	EnvMissingEquals, EnvBadName, EnvUnclosedQuote, EnvTextAfterQuote Msg
}{
	ErrorLine: Msg{
		PT: "erro: %v",
		EN: "error: %v",
	},
	ExitCode: Msg{
		PT: "código de saída %d",
		EN: "exit code %d",
	},
	HintLogin: Msg{
		PT: "Rode `johnnycat login`.",
		EN: "Run `johnnycat login`.",
	},
	HintNotFound: Msg{
		PT: "Confira o projeto, o ambiente e o nome. `johnnycat projects` lista o que você acessa.",
		EN: "Check the project, the environment and the name. `johnnycat projects` lists what you can access.",
	},
	NotSignedIn: Msg{
		PT: "você não entrou em %s; rode `johnnycat login` ou defina JOHNNYCAT_TOKEN",
		EN: "you are not signed in to %s; run `johnnycat login` or set JOHNNYCAT_TOKEN",
	},
	Cancelled: Msg{
		PT: "cancelado",
		EN: "canceled",
	},
	RootShort: Msg{
		PT: "Secrets do seu time, direto no processo que precisa deles",
		EN: "Your team's secrets, straight to the process that needs them",
	},
	FlagHost: Msg{
		PT: "endereço da API (ou JOHNNYCAT_HOST)",
		EN: "API address (or JOHNNYCAT_HOST)",
	},
	FlagProject: Msg{
		PT: "projeto, por nome ou id (ou JOHNNYCAT_PROJECT)",
		EN: "project, by name or id (or JOHNNYCAT_PROJECT)",
	},
	FlagEnv: Msg{
		PT: "ambiente (ou JOHNNYCAT_ENV)",
		EN: "environment (or JOHNNYCAT_ENV)",
	},
	FlagJSON: Msg{
		PT: "escreve o resultado em JSON",
		EN: "write the result as JSON",
	},

	LoginShort: Msg{
		PT: "Entra pelo navegador",
		EN: "Sign in through the browser",
	},
	LoginApprove: Msg{
		PT: "Confira se o navegador mostra o código %s e aprove:\n%s\n\n",
		EN: "Check that the browser shows the code %s and approve:\n%s\n\n",
	},
	LoginCancelled: Msg{
		PT: "login cancelado",
		EN: "sign-in canceled",
	},
	LoginNoKeyring: Msg{
		PT: "Aviso: sem cofre do sistema disponível; o token ficou em um arquivo que só o seu usuário lê.",
		EN: "Warning: no system keychain available. The token is in a file that only your user can read.",
	},
	LoginDone: Msg{
		PT: "Pronto, você entrou como %s.\n",
		EN: "Done, you are signed in as %s.\n",
	},
	LogoutShort: Msg{
		PT: "Revoga o token e o apaga desta máquina",
		EN: "Revoke the token and remove it from this machine",
	},
	LogoutNotSignedIn: Msg{
		PT: "Você já não estava conectado.",
		EN: "You were not signed in.",
	},
	LogoutNotRevoked: Msg{
		PT: "token apagado desta máquina, mas não revogado no servidor: %w",
		EN: "token removed from this machine, but not revoked on the server: %w",
	},
	LogoutDone: Msg{
		PT: "Você saiu.",
		EN: "You are signed out.",
	},
	WhoamiShort: Msg{
		PT: "Mostra a conta ou o token em uso",
		EN: "Show the account or token in use",
	},
	WhoamiService: Msg{
		PT: "service token %q em %s/%s (%s)\n",
		EN: "service token %q in %s/%s (%s)\n",
	},

	ProjectsShort: Msg{
		PT: "Lista os projetos e seus ambientes",
		EN: "List projects and their environments",
	},
	ColProject: Msg{
		PT: "PROJETO",
		EN: "PROJECT",
	},
	ColWorkspace: Msg{
		PT: "WORKSPACE",
		EN: "WORKSPACE",
	},
	ColEnvironments: Msg{
		PT: "AMBIENTES",
		EN: "ENVIRONMENTS",
	},
	SetupShort: Msg{
		PT: "Liga esta pasta a um projeto e ambiente",
		EN: "Link this folder to a project and environment",
	},
	SetupLong: Msg{
		PT: "Grava %s na pasta atual. O arquivo não tem secrets e pode ir para o Git.",
		EN: "Writes %s to the current folder. The file has no secrets and can go into Git.",
	},
	SetupNoProjects: Msg{
		PT: "nenhum projeto ainda; crie um no painel: %s",
		EN: "no projects yet; create one in the dashboard: %s",
	},
	SetupNoEnvironment: Msg{
		PT: "%s não tem o ambiente %q (existem: %s)",
		EN: "%s has no environment %q (available: %s)",
	},
	SetupDone: Msg{
		PT: "%s criado: %s/%s\n",
		EN: "%s created: %s/%s\n",
	},
	PromptProject: Msg{
		PT: "Projeto",
		EN: "Project",
	},
	PromptEnvironment: Msg{
		PT: "Ambiente",
		EN: "Environment",
	},
	ChooseEmpty: Msg{
		PT: "%s: nada para escolher",
		EN: "%s: nothing to choose from",
	},
	ChooseNoTerminal: Msg{
		PT: "sem terminal interativo: informe --project e --env",
		EN: "no interactive terminal: pass --project and --env",
	},
	ProjectFileHeader: Msg{
		PT: "# johnnycat: projeto %s\n",
		EN: "# johnnycat: project %s\n",
	},
	ProjectNotFound: Msg{
		PT: "projeto %q não encontrado",
		EN: "project %q not found",
	},
	ProjectAmbiguous: Msg{
		PT: "mais de um workspace tem o projeto %q; use o id que aparece em `johnnycat projects`",
		EN: "more than one workspace has the project %q; use the id shown by `johnnycat projects`",
	},
	TokenScope: Msg{
		PT: "o token em JOHNNYCAT_TOKEN só vale para %s/%s",
		EN: "the token in JOHNNYCAT_TOKEN is only valid for %s/%s",
	},
	NoProject: Msg{
		PT: "nenhum projeto definido; rode `johnnycat setup` ou informe --project e --env",
		EN: "no project set; run `johnnycat setup` or pass --project and --env",
	},
	NeedEnv: Msg{
		PT: "informe o ambiente com --env",
		EN: "pass the environment with --env",
	},

	RunUse: Msg{
		PT: "run [flags] -- comando [args...]",
		EN: "run [flags] -- command [args...]",
	},
	RunShort: Msg{
		PT: "Roda um comando com os secrets no ambiente",
		EN: "Run a command with the secrets in its environment",
	},
	RunExample: Msg{
		PT: "  johnnycat run -- npm start\n  johnnycat run -e prd -- ./migrate up\n  johnnycat run --command 'echo $API_URL | wc -c'",
		EN: "  johnnycat run -- npm start\n  johnnycat run -e prd -- ./migrate up\n  johnnycat run --command 'echo $API_URL | wc -c'",
	},
	RunNeedCommand: Msg{
		PT: "informe um comando depois de `--` ou use --command, mas não os dois",
		EN: "pass a command after `--` or use --command, but not both",
	},
	FlagCommand: Msg{
		PT: "linha de comando para o shell, com pipes e variáveis",
		EN: "command line for the shell, with pipes and variables",
	},
	FlagPreserveEnv: Msg{
		PT: "mantém o valor já definido no ambiente quando houver conflito",
		EN: "keep the value already set in the environment when there is a conflict",
	},

	SecretsShort: Msg{
		PT: "Lista e altera secrets",
		EN: "List and change secrets",
	},
	FlagShow: Msg{
		PT: "mostra os valores",
		EN: "show the values",
	},
	ColName: Msg{
		PT: "NOME",
		EN: "NAME",
	},
	ColValue: Msg{
		PT: "VALOR",
		EN: "VALUE",
	},
	ColVersion: Msg{
		PT: "VERSÃO",
		EN: "VERSION",
	},
	ColChangedBy: Msg{
		PT: "ALTERADO POR",
		EN: "CHANGED BY",
	},
	ColChangedAt: Msg{
		PT: "EM",
		EN: "AT",
	},
	// Formato de data do pacote time.
	DateLayout: Msg{
		PT: "02/01/2006 15:04",
		EN: "2006-01-02 15:04",
	},
	GetUse: Msg{
		PT: "get NOME",
		EN: "get NAME",
	},
	GetShort: Msg{
		PT: "Escreve o valor de um secret na saída padrão",
		EN: "Write the value of a secret to standard output",
	},
	SetUse: Msg{
		PT: "set NOME | NOME=valor...",
		EN: "set NAME | NAME=value...",
	},
	SetShort: Msg{
		PT: "Grava um ou mais secrets",
		EN: "Set one or more secrets",
	},
	SetLong: Msg{
		PT: "Com só o NOME, o valor é pedido sem aparecer na tela, ou lido da entrada padrão.\nPrefira essa forma: NOME=valor fica no histórico do shell.",
		EN: "With only NAME, the value is asked for without showing on screen, or read from standard input.\nPrefer this form: NAME=value stays in the shell history.",
	},
	SetExample: Msg{
		PT: "  johnnycat secrets set API_KEY\n  johnnycat secrets set TLS_KEY < chave.pem\n  johnnycat secrets set PORT=8080 LOG_LEVEL=debug",
		EN: "  johnnycat secrets set API_KEY\n  johnnycat secrets set TLS_KEY < key.pem\n  johnnycat secrets set PORT=8080 LOG_LEVEL=debug",
	},
	SetBadFormat: Msg{
		PT: "%q não está no formato NOME=valor",
		EN: "%q is not in the NAME=value format",
	},
	ValuePrompt: Msg{
		PT: "Valor de %s: ",
		EN: "Value for %s: ",
	},
	EmptyStdin: Msg{
		PT: "a entrada padrão veio vazia; passe o valor por ela (comando | johnnycat secrets set %s) ou use %s= para gravar vazio",
		EN: "standard input was empty; pipe the value in (command | johnnycat secrets set %s) or use %s= to set an empty value",
	},
	DeleteUse: Msg{
		PT: "delete NOME...",
		EN: "delete NAME...",
	},
	DeleteShort: Msg{
		PT: "Remove secrets (o histórico fica no painel)",
		EN: "Remove secrets (the history stays in the dashboard)",
	},
	ImportUse: Msg{
		PT: "import ARQUIVO",
		EN: "import FILE",
	},
	ImportShort: Msg{
		PT: "Grava todas as variáveis de um arquivo .env",
		EN: "Set every variable from a .env file",
	},
	ImportEmpty: Msg{
		PT: "%s não tem variáveis",
		EN: "%s has no variables",
	},
	ConfirmHelp: Msg{
		PT: "Remover sempre pede confirmação; gravar pede em ambientes de produção (prd, prod...).\nSem terminal interativo, como em scripts e agentes, é preciso passar --yes.",
		EN: "Removing always asks for confirmation. Setting asks in production environments (prd, prod...).\nWithout an interactive terminal, as in scripts and agents, you must pass --yes.",
	},
	FlagYes: Msg{
		PT: "não pede confirmação",
		EN: "skip the confirmation",
	},
	AndMore: Msg{
		PT: "%s e mais %d",
		EN: "%s and %d more",
	},
	// Lista de nomes, projeto, ambiente.
	ConfirmSetPrompt: Msg{
		PT: "Gravar %s em %s/%s? [s/N]: ",
		EN: "Set %s in %s/%s? [y/N]: ",
	},
	ConfirmDeletePrompt: Msg{
		PT: "Remover %s de %s/%s? [s/N]: ",
		EN: "Remove %s from %s/%s? [y/N]: ",
	},
	ConfirmSetRequired: Msg{
		PT: "gravar %s em %s/%s exige confirmação: repita o comando com --yes",
		EN: "setting %s in %s/%s needs confirmation: run the command again with --yes",
	},
	ConfirmDeleteRequired: Msg{
		PT: "remover %s de %s/%s exige confirmação: repita o comando com --yes",
		EN: "removing %s from %s/%s needs confirmation: run the command again with --yes",
	},
	CancelledNothingChanged: Msg{
		PT: "cancelado, nada foi alterado",
		EN: "canceled, nothing was changed",
	},
	// Ambiente, lista de nomes.
	Changed: Msg{
		PT: "Gravado em %s: %s\n",
		EN: "Set in %s: %s\n",
	},
	Deleted: Msg{
		PT: "Removido de %s: %s\n",
		EN: "Removed from %s: %s\n",
	},
	NothingChanged: Msg{
		PT: "Nada mudou.",
		EN: "Nothing changed.",
	},
	DownloadShort: Msg{
		PT: "Exporta os secrets do ambiente",
		EN: "Export the secrets of the environment",
	},
	FlagOutput: Msg{
		PT: "arquivo de destino (padrão: saída padrão)",
		EN: "destination file (default: standard output)",
	},
	BadFormat: Msg{
		PT: "formato inválido; use um destes: %s",
		EN: "invalid format; use one of: %s",
	},
	Downloaded: Msg{
		PT: "%d secrets em %s. Não coloque esse arquivo no Git.\n",
		EN: "%d secrets in %s. Keep this file out of Git.\n",
	},
	DockerLineBreak: Msg{
		PT: "%s tem quebra de linha, que o formato docker não aceita",
		EN: "%s has a line break, which the docker format does not accept",
	},

	InvalidHost: Msg{
		PT: "endereço inválido: %q",
		EN: "invalid address: %q",
	},
	NotHTTPS: Msg{
		PT: "%s não usa HTTPS; HTTP só é aceito em localhost",
		EN: "%s does not use HTTPS; HTTP is only accepted on localhost",
	},
	Unreachable: Msg{
		PT: "não foi possível falar com %s: %w",
		EN: "could not reach %s: %w",
	},
	BadStatus: Msg{
		PT: "%s respondeu com status %d",
		EN: "%s responded with status %d",
	},
	BadResponse: Msg{
		PT: "resposta inesperada de %s: %w",
		EN: "unexpected response from %s: %w",
	},

	EnvMissingEquals: Msg{
		PT: "linha %d: falta o sinal de igual",
		EN: "line %d: missing equals sign",
	},
	EnvBadName: Msg{
		PT: "linha %d: nome de variável inválido",
		EN: "line %d: invalid variable name",
	},
	EnvUnclosedQuote: Msg{
		PT: "linha %d: aspas não fechadas",
		EN: "line %d: unclosed quote",
	},
	EnvTextAfterQuote: Msg{
		PT: "linha %d: texto depois das aspas",
		EN: "line %d: text after the closing quote",
	},
}
