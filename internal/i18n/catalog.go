package i18n

// T has all the texts the person reads. A new text goes in here in both
// languages; the package test fails if one of them is missing or if the
// formatting verbs differ.
//
// Command names, flags, JSON keys and export formats are not texts: they stay
// in the code and are the same in both languages.
var T = struct {
	// General
	ErrorLine, ExitCode, HintLogin, HintNotFound, NotSignedIn, Cancelled Msg
	WhoamiFromOIDC, OIDCNotActions, OIDCRequestFailed                    Msg
	HintFolderToken                                                      Msg
	RootShort, FlagHost, FlagProject, FlagEnv, FlagJSON                  Msg

	// login, logout, whoami
	LoginShort, LoginApprove, LoginCancelled, LoginNoKeyring, LoginDone Msg
	LogoutShort, LogoutNotSignedIn, LogoutNotRevoked, LogoutDone        Msg
	WhoamiShort, WhoamiService, WhoamiFromEnv, WhoamiFromFolder         Msg
	WhoamiExpires                                                       Msg
	LogoutFolder                                                        Msg
	FlagSetupToken, TokenPrompt, TokenEmpty, TokenNotService            Msg
	TokenStored                                                         Msg

	// projects, setup
	ProjectsShort, ColProject, ColWorkspace, ColEnvironments   Msg
	SetupShort, SetupLong, SetupNoProjects, SetupNoEnvironment Msg
	SetupDone, PromptProject, PromptEnvironment                Msg
	ChooseEmpty, ChooseNoTerminal                              Msg

	// secrets verify, secrets copy
	VerifyUse, VerifyShort, VerifyLong, VerifyExample, FlagIgnoreExtra Msg
	FlagVerifyFormat                                                   Msg
	VerifyOnlyInFile, VerifyEqual, VerifySummary, VerifyStdin          Msg
	CopyUse, CopyShort, CopyLong, CopyExample, FlagCopyTo, CopyNeedTo  Msg
	CopySame, CopyMissing, Copied, CopyUnchanged                       Msg

	// projects create, tokens
	ProjectsCreateUse, ProjectsCreateShort, FlagWorkspace, NeedLogin   Msg
	NoWorkspaces, WorkspaceNotFound, WorkspaceAmbiguous, NeedWorkspace Msg
	PromptWorkspace, ProjectCreated, NeedProject                       Msg
	TokensShort, TokensLong, ColEnvironment, ColAccess                 Msg
	ColExpires, ColLastUsed, AccessRead, AccessWrite, Never            Msg
	DoesNotExpire, NoTokens                                            Msg
	TokensCreateUse, TokensCreateShort, TokensCreateLong               Msg
	FlagTokenWrite, FlagTokenExpires, FlagTokenStore, FlagTokenCopy    Msg
	FlagTokenOutput, FlagTokenReveal, TokenNeedDestination             Msg
	TokenOneDestination, TokenBadExpires, NoClipboard, TokenFileExists Msg
	TokenCreatePrompt, TokenCreateRequired, TokenCreated               Msg
	TokenExpiresOn, TokenNeverExpires, TokenInClipboard, TokenInFile   Msg
	TokenNotDelivered, TokenLeftBehind                                 Msg
	TokensRevokeUse, TokensRevokeShort, TokenNotFound, TokenAmbiguous  Msg
	TokenRevokePrompt, TokenRevokeRequired, TokenRevoked               Msg

	// init
	InitShort, InitLong, FlagFrom, FlagInitYes, InitNeedFlags Msg
	InitLinked, InitNoFile, InitImportPrompt, InitImportLater Msg
	InitTracked, InitIgnorePrompt, InitIgnored                Msg
	InitDeletePrompt, InitDeleted, InitDeleteHint, InitNext   Msg

	// Project and environment in use
	ProjectFileHeader, ProjectNotFound, ProjectAmbiguous, TokenScope Msg
	NoProject, NeedEnv                                               Msg

	// run
	RunUse, RunShort, RunLong, RunExample, RunNeedCommand              Msg
	FlagMount, FlagMountFormat, MountExists                            Msg
	MountUnsupported, MountFormatAlone                                 Msg
	FlagNested, NestedAlone, NestedFormat, NestedConflict              Msg
	FlagFallback, FlagNoFallback, FlagFallbackOnly, FlagFallbackMaxAge Msg
	FallbackUsing, FallbackNone, FallbackUnreadable, FallbackExpired   Msg
	FallbackNotSaved                                                   Msg
	FallbackBecause                                                    Msg
	FlagCommand, FlagPreserveEnv                                       Msg

	// secrets
	SecretsShort, FlagShow, ColName, ColValue, ColVersion              Msg
	ColChangedBy, ColChangedAt, DateLayout                             Msg
	ColOrigin, OriginOwn, OriginInherited, DiffInherited               Msg
	GetUse, GetShort                                                   Msg
	SetUse, SetShort, SetLong, SetExample, SetBadFormat                Msg
	ValuePrompt, EmptyStdin                                            Msg
	DeleteUse, DeleteShort                                             Msg
	ImportUse, ImportShort, ImportLong, ImportEmpty                    Msg
	FlagImportFormat, ImportSkipped                                    Msg
	DiffUse, DiffShort, DiffLong, DiffExample, FlagNamesOnly           Msg
	DiffSame, DiffOnlyIn, DiffValue, DiffNone, DiffNoneNames           Msg
	ConfirmHelp, FlagYes, AndMore                                      Msg
	ConfirmSetPrompt, ConfirmDeletePrompt                              Msg
	ConfirmSetRequired, ConfirmDeleteRequired, CancelledNothingChanged Msg
	Changed, Deleted, NothingChanged                                   Msg
	DownloadShort, FlagOutput, BadFormat, Downloaded, DockerLineBreak  Msg

	// API client
	InvalidHost, NotHTTPS, Unreachable, BadStatus, BadResponse Msg

	// .env file
	EnvMissingEquals, EnvBadName, EnvUnclosedQuote, EnvTextAfterQuote Msg

	// JSON file
	JSONSyntax, JSONRoot, JSONBadKey, JSONDigit, JSONLong, JSONCollision Msg

	// update
	UpdateShort, UpdateLong, FlagUpdateCheck, FlagUpdateVersion     Msg
	UpdateCurrent, UpdateAvailable, UpdateDownloading, UpdateDone   Msg
	UpdateBadURL, UpdateBadVersion, UpdateDev, UpdateNoLatest       Msg
	UpdateDownloadFailed, UpdateNoSum, UpdateBadSum, UpdateNoBinary Msg
	UpdateNoPermission, UpdateBroken                                Msg
}{
	ErrorLine: Msg{
		PT: "erro: %v",
		EN: "error: %v",
	},
	ExitCode: Msg{
		PT: "código de saída %d",
		EN: "exit code %d",
	},
	HintFolderToken: Msg{
		PT: "O token guardado para esta pasta foi recusado. Guarde outro com `johnnycat setup --token`.",
		EN: "The token stored for this folder was refused. Store another one with `johnnycat setup --token`.",
	},
	WhoamiFromEnv: Msg{
		PT: "Token: variável JOHNNYCAT_TOKEN.",
		EN: "Token: JOHNNYCAT_TOKEN variable.",
	},
	WhoamiFromFolder: Msg{
		PT: "Token: guardado para a pasta %s.",
		EN: "Token: stored for the folder %s.",
	},
	LogoutFolder: Msg{
		PT: "Token da pasta %s removido desta máquina. Ele continua valendo até ser revogado no painel.",
		EN: "Token for the folder %s removed from this machine. It stays valid until it is revoked in the dashboard.",
	},
	FlagSetupToken: Msg{
		PT: "guarda um service token para esta pasta; o valor é pedido sem aparecer na tela, ou lido da entrada padrão",
		EN: "store a service token for this folder; the value is asked for without showing it, or read from standard input",
	},
	TokenPrompt: Msg{
		PT: "Service token: ",
		EN: "Service token: ",
	},
	TokenEmpty: Msg{
		PT: "nenhum token informado; passe o valor pela entrada padrão, nunca como argumento",
		EN: "no token given; pass the value through standard input, never as an argument",
	},
	TokenNotService: Msg{
		PT: "esse token é de login de pessoa; para a sua conta use `johnnycat login`. Aqui vai um service token, criado no painel",
		EN: "that token belongs to a person's login; for your account use `johnnycat login`. This takes a service token, created in the dashboard",
	},
	TokenStored: Msg{
		PT: "Service token %q guardado para a pasta %s. Nesta pasta, `johnnycat run` funciona sem JOHNNYCAT_TOKEN.",
		EN: "Service token %q stored for the folder %s. In this folder, `johnnycat run` works without JOHNNYCAT_TOKEN.",
	},
	HintLogin: Msg{
		PT: "Rode `johnnycat login`.",
		EN: "Run `johnnycat login`.",
	},
	HintNotFound: Msg{
		PT: "Confira o projeto, o ambiente e o nome. `johnnycat projects` lista o que você acessa.",
		EN: "Check the project, the environment and the name. `johnnycat projects` lists what you can access.",
	},
	WhoamiFromOIDC: Msg{
		PT: "Token: trocado pelo token OIDC desta execução do GitHub Actions (JOHNNYCAT_IDENTITY).",
		EN: "Token: traded for the OIDC token of this GitHub Actions run (JOHNNYCAT_IDENTITY).",
	},
	OIDCNotActions: Msg{
		PT: "JOHNNYCAT_IDENTITY está definida, mas esta execução não pode pedir um token OIDC; dê ao job `permissions: id-token: write`",
		EN: "JOHNNYCAT_IDENTITY is set, but this run cannot request an OIDC token; give the job `permissions: id-token: write`",
	},
	OIDCRequestFailed: Msg{
		PT: "o GitHub Actions não emitiu o token OIDC: %v",
		EN: "GitHub Actions did not issue the OIDC token: %v",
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
	WhoamiExpires: Msg{
		PT: "vence em %s (faltam %d dias)\n",
		EN: "expires on %s (%d days left)\n",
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
		PT: `Grava %s na pasta atual. O arquivo não tem secrets e pode ir para o Git.

Em um servidor, --token guarda um service token para esta pasta: daí em diante os comandos rodados nela
funcionam sem JOHNNYCAT_TOKEN. O token fica no cofre do sistema ou, sem cofre, em um arquivo que só o seu
usuário lê; nunca no arquivo da pasta. Passe o valor pela entrada padrão, nunca como argumento:

  johnnycat setup --token < /caminho/do/token

A variável JOHNNYCAT_TOKEN, quando existe, vale mais que o token guardado. ` + "`johnnycat logout`" + ` nessa pasta o remove.`,
		EN: `Writes %s to the current folder. The file has no secrets and can go into Git.

On a server, --token stores a service token for this folder: from then on the commands run in it work
without JOHNNYCAT_TOKEN. The token goes to the system keychain or, with none, to a file that only your
user can read; never to the folder's file. Pass the value through standard input, never as an argument:

  johnnycat setup --token < /path/to/token

The JOHNNYCAT_TOKEN variable, when set, wins over the stored token. ` + "`johnnycat logout`" + ` in that folder removes it.`,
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
	VerifyUse: Msg{
		PT: "verify ARQUIVO",
		EN: "verify FILE",
	},
	VerifyShort: Msg{
		PT: "Confere um .env ou JSON contra o ambiente, sem mostrar valores",
		EN: "Check a .env or JSON file against the environment, without showing values",
	},
	VerifyLong: Msg{
		PT: "Compara as variáveis de um arquivo com o que o ambiente entrega e diz, por nome, o que\ntem valor diferente e o que só existe de um lado. Nenhum valor é mostrado.\n\nSai com código 1 quando há diferença. `-` lê da entrada padrão. Com --ignore-extra, os\nnomes que só existem no arquivo não contam: serve para conferir as variáveis de um\nprocesso ou de um contêiner, que tem outras além dos secrets. Para isso, leia\n/proc/PID/environ, ou a saída de `env -0`: as variáveis vêm separadas por NUL e são\nreconhecidas sozinhas. A saída de `env` puro não serve, porque um valor com várias\nlinhas se confunde com outras variáveis.",
		EN: "Compares the variables of a file with what the environment delivers and says, by name,\nwhat has a different value and what exists on one side only. No value is shown.\n\nExits with code 1 when there is a difference. `-` reads standard input. With --ignore-extra,\nnames that exist only in the file do not count: it is for checking the variables of a\nprocess or a container, which has others besides the secrets. For that, read\n/proc/PID/environ, or the output of `env -0`: the variables come separated by NUL and are\nrecognized on their own. The output of plain `env` will not do, because a value of several\nlines gets mixed up with other variables.",
	},
	VerifyExample: Msg{
		PT: "  johnnycat secrets verify .env -e prd\n  johnnycat secrets verify appsettings.json -e prd\n  docker compose exec -T api cat /proc/1/environ | johnnycat secrets verify - --ignore-extra",
		EN: "  johnnycat secrets verify .env -e prd\n  johnnycat secrets verify appsettings.json -e prd\n  docker compose exec -T api cat /proc/1/environ | johnnycat secrets verify - --ignore-extra",
	},
	FlagVerifyFormat: Msg{
		PT: "formato: env, json ou environ, que são as variáveis de um processo separadas por NUL (padrão: pela extensão ou pelo conteúdo)",
		EN: "format: env, json or environ, which is the variables of a process separated by NUL (default: from the extension or the content)",
	},
	FlagIgnoreExtra: Msg{
		PT: "desconsidera os nomes que só existem no arquivo",
		EN: "leave out the names that exist only in the file",
	},
	VerifyOnlyInFile: Msg{
		PT: "só em %s",
		EN: "only in %s",
	},
	VerifyEqual: Msg{
		PT: "%s e %s têm os mesmos nomes com os mesmos valores (%d).",
		EN: "%s and %s have the same names with the same values (%d).",
	},
	VerifySummary: Msg{
		PT: "%d iguais, %d com valor diferente, %d só em %s, %d só em %s.",
		EN: "%d equal, %d with a different value, %d only in %s, %d only in %s.",
	},
	VerifyStdin: Msg{
		PT: "a entrada padrão",
		EN: "standard input",
	},
	CopyUse: Msg{
		PT: "copy NOME... --to DESTINO",
		EN: "copy NAME... --to DESTINATION",
	},
	CopyShort: Msg{
		PT: "Copia secrets para outro ambiente, sem mostrar valores",
		EN: "Copy secrets to another environment, without showing values",
	},
	CopyLong: Msg{
		PT: "Copia os secrets informados do ambiente atual para outro, com o mesmo nome. O destino é\nPROJETO/AMBIENTE, ou só AMBIENTE para outro ambiente do mesmo projeto. Nenhum valor é\nmostrado. Se algum nome não existe na origem, nada é gravado.\n\nPara um valor usado por vários serviços, prefira a herança entre ambientes: o valor fica\nem um lugar só.",
		EN: "Copies the given secrets from the current environment to another, under the same name. The\ndestination is PROJECT/ENVIRONMENT, or just ENVIRONMENT for another environment of the same\nproject. No value is shown. If a name does not exist in the source, nothing is written.\n\nFor a value used by several services, prefer inheritance between environments: the value\nlives in one place.",
	},
	CopyExample: Msg{
		PT: "  johnnycat secrets copy REDIS_URL -p api -e dev --to worker/dev\n  johnnycat secrets copy STRIPE_KEY WEBHOOK_SECRET -e stg --to prd",
		EN: "  johnnycat secrets copy REDIS_URL -p api -e dev --to worker/dev\n  johnnycat secrets copy STRIPE_KEY WEBHOOK_SECRET -e stg --to prd",
	},
	FlagCopyTo: Msg{
		PT: "destino: PROJETO/AMBIENTE, ou AMBIENTE do mesmo projeto",
		EN: "destination: PROJECT/ENVIRONMENT, or ENVIRONMENT of the same project",
	},
	CopyNeedTo: Msg{
		PT: "informe o destino com --to PROJETO/AMBIENTE",
		EN: "pass the destination with --to PROJECT/ENVIRONMENT",
	},
	CopySame: Msg{
		PT: "a origem e o destino são o mesmo ambiente (%s)",
		EN: "the source and the destination are the same environment (%s)",
	},
	CopyMissing: Msg{
		PT: "nada foi gravado: %s não tem %s",
		EN: "nothing was written: %s has no %s",
	},
	Copied: Msg{
		PT: "Copiado de %s para %s: %s\n",
		EN: "Copied from %s to %s: %s\n",
	},
	CopyUnchanged: Msg{
		PT: "%s já tinha os mesmos valores: nada mudou.",
		EN: "%s already had the same values: nothing changed.",
	},
	ProjectsCreateUse: Msg{
		PT: "create NOME",
		EN: "create NAME",
	},
	ProjectsCreateShort: Msg{
		PT: "Cria um projeto, com os ambientes dev, stg e prd",
		EN: "Create a project, with the dev, stg and prd environments",
	},
	FlagWorkspace: Msg{
		PT: "workspace do projeto, pelo nome ou pelo id; necessário quando você está em mais de um",
		EN: "workspace of the project, by name or id; needed when you are in more than one",
	},
	NeedLogin: Msg{
		PT: "esse comando é para o login de uma pessoa, e um service token está em uso. Rode `johnnycat login`",
		EN: "this command takes a person's login, and a service token is in use. Run `johnnycat login`",
	},
	NoWorkspaces: Msg{
		PT: "você não está em nenhum workspace; crie um no painel",
		EN: "you are in no workspace; create one in the dashboard",
	},
	WorkspaceNotFound: Msg{
		PT: "workspace %q não encontrado (você está em: %s)",
		EN: "workspace %q not found (you are in: %s)",
	},
	WorkspaceAmbiguous: Msg{
		PT: "mais de um workspace se chama %q; informe o id em --workspace",
		EN: "more than one workspace is named %q; pass the id in --workspace",
	},
	NeedWorkspace: Msg{
		PT: "você está em mais de um workspace: informe --workspace (%s)",
		EN: "you are in more than one workspace: pass --workspace (%s)",
	},
	PromptWorkspace: Msg{
		PT: "Workspace",
		EN: "Workspace",
	},
	ProjectCreated: Msg{
		PT: "Projeto %s criado em %s, com os ambientes %s.",
		EN: "Project %s created in %s, with the environments %s.",
	},
	NeedProject: Msg{
		PT: "informe o projeto com --project, ou rode numa pasta ligada com `johnnycat setup`",
		EN: "pass the project with --project, or run it in a folder linked with `johnnycat setup`",
	},
	TokensShort: Msg{
		PT: "Lista, cria e revoga os service tokens de um projeto",
		EN: "List, create and revoke the service tokens of a project",
	},
	TokensLong: Msg{
		PT: "Lista os service tokens do projeto, sem os valores. Pede o login de quem administra o workspace.",
		EN: "Lists the service tokens of the project, without the values. Needs the login of a workspace admin.",
	},
	ColEnvironment: Msg{
		PT: "AMBIENTE",
		EN: "ENVIRONMENT",
	},
	ColAccess: Msg{
		PT: "PERMISSÃO",
		EN: "ACCESS",
	},
	ColExpires: Msg{
		PT: "VENCE",
		EN: "EXPIRES",
	},
	ColLastUsed: Msg{
		PT: "ÚLTIMO USO",
		EN: "LAST USED",
	},
	AccessRead: Msg{
		PT: "leitura",
		EN: "read",
	},
	AccessWrite: Msg{
		PT: "leitura e escrita",
		EN: "read and write",
	},
	Never: Msg{
		PT: "nunca",
		EN: "never",
	},
	DoesNotExpire: Msg{
		PT: "não vence",
		EN: "does not expire",
	},
	NoTokens: Msg{
		PT: "Nenhum service token em %s.",
		EN: "No service tokens in %s.",
	},
	TokensCreateUse: Msg{
		PT: "create NOME",
		EN: "create NAME",
	},
	TokensCreateShort: Msg{
		PT: "Cria um service token e entrega o valor sem mostrá-lo",
		EN: "Create a service token and deliver the value without showing it",
	},
	TokensCreateLong: Msg{
		PT: "Cria um service token de um ambiente. O valor só existe neste momento, e o comando\nnão o mostra: escolha para onde ele vai.\n\n  --store     guarda para esta pasta, como `johnnycat setup --token`\n  --copy      manda para a área de transferência\n  -o ARQUIVO  grava num arquivo novo, que só o seu usuário lê\n  --reveal    imprime o valor, para encaminhar a outro comando:\n              johnnycat tokens create ci -e prd --yes --reveal | gh secret set JOHNNYCAT_TOKEN\n\nO token é só de leitura, a menos de --write, e vence em 90 dias, a menos de --expires.\nEm um ambiente de produção o comando pede confirmação; sem terminal, use --yes.",
		EN: "Creates a service token for one environment. The value exists only at this moment, and\nthe command does not show it: choose where it goes.\n\n  --store     store it for this folder, like `johnnycat setup --token`\n  --copy      send it to the clipboard\n  -o FILE     write it to a new file that only your user reads\n  --reveal    print the value, to pipe into another command:\n              johnnycat tokens create ci -e prd --yes --reveal | gh secret set JOHNNYCAT_TOKEN\n\nThe token is read-only unless --write is given, and expires in 90 days unless --expires is given.\nIn a production environment the command asks for confirmation; without a terminal, use --yes.",
	},
	FlagTokenWrite: Msg{
		PT: "o token também grava secrets",
		EN: "the token also writes secrets",
	},
	FlagTokenExpires: Msg{
		PT: "validade em dias: 7, 30, 90, 365 ou never",
		EN: "validity in days: 7, 30, 90, 365 or never",
	},
	FlagTokenStore: Msg{
		PT: "guarda o token para esta pasta e liga a pasta ao projeto e ao ambiente",
		EN: "store the token for this folder and link the folder to the project and environment",
	},
	FlagTokenCopy: Msg{
		PT: "manda o token para a área de transferência",
		EN: "send the token to the clipboard",
	},
	FlagTokenOutput: Msg{
		PT: "grava o token num arquivo novo, que só o seu usuário lê",
		EN: "write the token to a new file that only your user reads",
	},
	FlagTokenReveal: Msg{
		PT: "imprime o valor do token na saída padrão",
		EN: "print the value of the token to standard output",
	},
	TokenNeedDestination: Msg{
		PT: "nada foi criado: diga para onde o valor vai, com --store (esta pasta), --copy (área de transferência), -o ARQUIVO ou --reveal (imprime)",
		EN: "nothing was created: say where the value goes, with --store (this folder), --copy (clipboard), -o FILE or --reveal (print)",
	},
	TokenOneDestination: Msg{
		PT: "nada foi criado: use só um entre --store, --copy, -o e --reveal",
		EN: "nothing was created: use only one of --store, --copy, -o and --reveal",
	},
	TokenBadExpires: Msg{
		PT: "validade %q não aceita: use 7, 30, 90, 365 ou never",
		EN: "validity %q not accepted: use 7, 30, 90, 365 or never",
	},
	NoClipboard: Msg{
		PT: "nada foi criado: não achei um programa de área de transferência nesta máquina. Use --store ou -o ARQUIVO",
		EN: "nothing was created: no clipboard program was found on this machine. Use --store or -o FILE",
	},
	TokenFileExists: Msg{
		PT: "nada foi criado: %s já existe, e não é sobrescrito",
		EN: "nothing was created: %s already exists, and is not overwritten",
	},
	TokenCreatePrompt: Msg{
		PT: "Criar o service token %q de %s/%s, que é produção, com permissão de %s? [s/N] ",
		EN: "Create the service token %q for %s/%s, which is production, with %s access? [y/N] ",
	},
	TokenCreateRequired: Msg{
		PT: "criar um service token de %s/%s, que é produção, exige confirmação: repita o comando com --yes",
		EN: "creating a service token for %s/%s, which is production, needs confirmation: run the command again with --yes",
	},
	TokenCreated: Msg{
		PT: "Service token %q criado para %s/%s, com permissão de %s; %s.",
		EN: "Service token %q created for %s/%s, with %s access; %s.",
	},
	TokenExpiresOn: Msg{
		PT: "vence em %s",
		EN: "expires on %s",
	},
	TokenNeverExpires: Msg{
		PT: "não vence",
		EN: "does not expire",
	},
	TokenInClipboard: Msg{
		PT: "O valor está na área de transferência, e não aparece de novo. Cole onde ele vai ser usado e depois copie outra coisa por cima.",
		EN: "The value is in the clipboard, and is not shown again. Paste it where it will be used, then copy something else over it.",
	},
	TokenInFile: Msg{
		PT: "O valor está em %s, que só o seu usuário lê. Apague o arquivo depois de levar o token ao destino.",
		EN: "The value is in %s, which only your user reads. Delete the file once the token is where it belongs.",
	},
	TokenNotDelivered: Msg{
		PT: "o token foi criado, mas não pôde ser entregue (%v); ele foi revogado, e nada ficou para trás",
		EN: "the token was created but could not be delivered (%v); it was revoked, and nothing was left behind",
	},
	TokenLeftBehind: Msg{
		PT: "o token %q foi criado, mas não pôde ser entregue (%v), e o valor se perdeu. Revogue com `johnnycat tokens revoke %s`",
		EN: "the token %q was created but could not be delivered (%v), and the value is lost. Revoke it with `johnnycat tokens revoke %s`",
	},
	TokensRevokeUse: Msg{
		PT: "revoke NOME",
		EN: "revoke NAME",
	},
	TokensRevokeShort: Msg{
		PT: "Revoga um service token, pelo nome ou pelo id",
		EN: "Revoke a service token, by name or id",
	},
	TokenNotFound: Msg{
		PT: "nenhum service token %q em %s. `johnnycat tokens` lista os que existem",
		EN: "no service token %q in %s. `johnnycat tokens` lists the ones that exist",
	},
	TokenAmbiguous: Msg{
		PT: "mais de um service token se chama %q; nenhum foi revogado. Informe o id, ou o ambiente com -e: %s",
		EN: "more than one service token is named %q; none was revoked. Pass the id, or the environment with -e: %s",
	},
	TokenRevokePrompt: Msg{
		PT: "Revogar o service token %q de %s/%s? Quem usa esse token deixa de ler os secrets na hora. [s/N] ",
		EN: "Revoke the service token %q of %s/%s? Whatever uses it stops reading the secrets right away. [y/N] ",
	},
	TokenRevokeRequired: Msg{
		PT: "revogar o service token %q de %s/%s exige confirmação: repita o comando com --yes",
		EN: "revoking the service token %q of %s/%s needs confirmation: run the command again with --yes",
	},
	TokenRevoked: Msg{
		PT: "Service token %q de %s/%s revogado.",
		EN: "Service token %q of %s/%s revoked.",
	},

	InitShort: Msg{
		PT: "Liga esta pasta e importa o .env dela",
		EN: "Link this folder and import its .env",
	},
	InitLong: Msg{
		PT: "Liga a pasta a um projeto e ambiente, como o setup, e importa o .env (ou o arquivo de --from, que pode ser JSON).\nDepois confere o .gitignore e oferece apagar o arquivo importado; a resposta padrão para apagar é não.\nUma pasta já ligada é reaproveitada quando --project e --env não são informados.\n\nSem terminal interativo, como em scripts e agentes, é preciso passar --yes e também --project e --env,\na não ser que a pasta já esteja ligada. Sem terminal o arquivo nunca é apagado.",
		EN: "Links the folder to a project and environment, like setup, and imports .env (or the file given with --from, which can be JSON).\nThen it checks .gitignore and offers to delete the imported file; the default answer for deleting is no.\nA folder that is already linked is reused when --project and --env are not given.\n\nWithout an interactive terminal, as in scripts and agents, you must pass --yes and also --project and --env,\nunless the folder is already linked. Without a terminal the file is never deleted.",
	},
	FlagFrom: Msg{
		PT: "arquivo a importar no lugar de .env (.env ou JSON)",
		EN: "file to import instead of .env (.env or JSON)",
	},
	FlagInitYes: Msg{
		PT: "importa e ajusta o .gitignore sem perguntar; nunca apaga o arquivo",
		EN: "import and fix .gitignore without asking; never deletes the file",
	},
	// List of flags.
	InitNeedFlags: Msg{
		PT: "init não tem como perguntar aqui (sem terminal interativo, ou com --json): informe %s",
		EN: "init cannot ask here (no interactive terminal, or --json): pass %s",
	},
	// File, project, environment.
	InitLinked: Msg{
		PT: "Pasta já ligada por %s: %s/%s\n",
		EN: "Folder already linked by %s: %s/%s\n",
	},
	InitNoFile: Msg{
		PT: "Nenhum %s nesta pasta. Para importar depois: johnnycat secrets import ARQUIVO\n",
		EN: "No %s in this folder. To import later: johnnycat secrets import FILE\n",
	},
	// Count, file, project, environment.
	InitImportPrompt: Msg{
		PT: "Importar %d secrets de %s para %s/%s? [S/n]: ",
		EN: "Import %d secrets from %s into %s/%s? [Y/n]: ",
	},
	InitImportLater: Msg{
		PT: "Nada foi importado. Para importar depois: johnnycat secrets import %s\n",
		EN: "Nothing was imported. To import later: johnnycat secrets import %s\n",
	},
	InitTracked: Msg{
		PT: "Aviso: %s está versionado no Git. Os valores estão no histórico: troque esses secrets.\nPara tirar o arquivo do Git sem apagá-lo: git rm --cached %s\n",
		EN: "Warning: %s is tracked by Git. The values are in the history: rotate these secrets.\nTo take the file out of Git without deleting it: git rm --cached %s\n",
	},
	InitIgnorePrompt: Msg{
		PT: "%s não está no .gitignore. Acrescentar? [S/n]: ",
		EN: "%s is not in .gitignore. Add it? [Y/n]: ",
	},
	InitIgnored: Msg{
		PT: "%s acrescentado ao .gitignore.\n",
		EN: "%s added to .gitignore.\n",
	},
	InitDeletePrompt: Msg{
		PT: "Apagar %s? Ele não vai para a lixeira. [s/N]: ",
		EN: "Delete %s? It does not go to the trash. [y/N]: ",
	},
	InitDeleted: Msg{
		PT: "%s apagado.\n",
		EN: "%s deleted.\n",
	},
	InitDeleteHint: Msg{
		PT: "%s continua no lugar. Para apagar: rm %s\n",
		EN: "%s is still in place. To delete it: rm %s\n",
	},
	InitNext: Msg{
		PT: "Próximo passo: johnnycat run -- <comando>\n",
		EN: "Next step: johnnycat run -- <command>\n",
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
		PT: "o service token em uso só vale para %s/%s",
		EN: "the service token in use is only valid for %s/%s",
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
	RunLong: Msg{
		PT: `Roda um comando com os secrets do ambiente nas variáveis de ambiente dele.

Para programas que só leem configuração de arquivo, --mount entrega os secrets por um arquivo que só existe
enquanto o comando roda. No Linux e no macOS ele é um pipe nomeado: o conteúdo não é gravado em disco, e o
arquivo é removido quando o comando termina. Com --mount os valores vão só para o arquivo, não para as
variáveis de ambiente. Um arquivo que já existe nesse caminho nunca é sobrescrito.`,
		EN: `Runs a command with the environment's secrets in its environment variables.

For programs that only read configuration from a file, --mount hands the secrets over through a file that
exists only while the command runs. On Linux and macOS it is a named pipe: the content is not written to
disk, and the file is removed when the command ends. With --mount the values go only to the file, not to
the environment variables. A file that already exists at that path is never overwritten.`,
	},
	RunExample: Msg{
		PT: "  johnnycat run -- npm start\n  johnnycat run -e prd -- ./migrate up\n  johnnycat run --command 'echo $API_URL | wc -c'\n  johnnycat run --mount config.json -- ./app",
		EN: "  johnnycat run -- npm start\n  johnnycat run -e prd -- ./migrate up\n  johnnycat run --command 'echo $API_URL | wc -c'\n  johnnycat run --mount config.json -- ./app",
	},
	FlagFallback: Msg{
		PT: "já é o padrão; aceito por compatibilidade",
		EN: "already the default; accepted for compatibility",
	},
	FlagNoFallback: Msg{
		PT: "não guarda nem usa a cópia cifrada",
		EN: "neither keep nor use the encrypted copy",
	},
	FlagFallbackOnly: Msg{
		PT: "usa só a cópia cifrada, sem falar com o servidor",
		EN: "use only the encrypted copy, without talking to the server",
	},
	FlagFallbackMaxAge: Msg{
		PT: "idade máxima da cópia para ela ser usada",
		EN: "how old the copy can be and still be used",
	},
	FallbackBecause: Msg{
		PT: "O servidor não respondeu: %v",
		EN: "The server did not answer: %v",
	},
	FallbackUsing: Msg{
		PT: "Aviso: usando a cópia dos secrets gravada em %s. Esta leitura não aparece na auditoria.",
		EN: "Warning: using the copy of the secrets saved on %s. This read does not show in the audit log.",
	},
	FallbackNone: Msg{
		PT: "ainda não há cópia dos secrets nesta máquina; rode uma vez com o servidor acessível",
		EN: "there is no copy of the secrets on this machine yet; run once with the server reachable",
	},
	FallbackUnreadable: Msg{
		PT: "a cópia dos secrets nesta máquina está danificada ou é de outro token, e foi apagada",
		EN: "the copy of the secrets on this machine is damaged or belongs to another token, and was deleted",
	},
	FallbackExpired: Msg{
		PT: "a cópia dos secrets nesta máquina é de %s, mais antiga que o permitido, e foi apagada",
		EN: "the copy of the secrets on this machine is from %s, older than allowed, and was deleted",
	},
	FallbackNotSaved: Msg{
		PT: "Aviso: a cópia cifrada dos secrets não foi gravada: %v",
		EN: "Warning: the encrypted copy of the secrets was not saved: %v",
	},
	FlagMount: Msg{
		PT: "entrega os secrets por um arquivo temporário neste caminho, em vez de variáveis de ambiente",
		EN: "hand the secrets over through a temporary file at this path, instead of environment variables",
	},
	FlagMountFormat: Msg{
		PT: "formato do arquivo de --mount: %s (padrão: pela extensão, ou env)",
		EN: "format of the --mount file: %s (default: from the extension, or env)",
	},
	FlagNested: Msg{
		PT: "com json ou yaml, divide cada nome em __ e escreve a estrutura aninhada",
		EN: "with json or yaml, splits each name at __ and writes the nested structure",
	},
	NestedAlone: Msg{
		PT: "--nested só vale junto com --mount",
		EN: "--nested only works together with --mount",
	},
	NestedFormat: Msg{
		PT: "--nested vale com os formatos json e yaml",
		EN: "--nested works with the json and yaml formats",
	},
	NestedConflict: Msg{
		PT: "%s e %s não cabem na mesma estrutura: um é um valor e o outro fica dentro dele",
		EN: "%s and %s do not fit in the same structure: one is a value and the other goes inside it",
	},
	MountExists: Msg{
		PT: "%s já existe; --mount não sobrescreve arquivos. Escolha outro caminho ou remova o arquivo",
		EN: "%s already exists; --mount does not overwrite files. Choose another path or remove the file",
	},
	MountUnsupported: Msg{
		PT: "--mount não funciona no Windows; use `johnnycat secrets download -o ARQUIVO` e apague o arquivo depois",
		EN: "--mount does not work on Windows; use `johnnycat secrets download -o FILE` and delete the file afterwards",
	},
	MountFormatAlone: Msg{
		PT: "--mount-format só vale junto com --mount",
		EN: "--mount-format only applies together with --mount",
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

	DiffUse: Msg{
		PT: "diff [AMBIENTE] OUTRO",
		EN: "diff [ENVIRONMENT] OTHER",
	},
	DiffShort: Msg{
		PT: "Compara dois ambientes sem mostrar valores",
		EN: "Compare two environments without showing values",
	},
	DiffLong: Msg{
		PT: `Mostra os nomes que só existem em um dos dois ambientes e os que têm valor diferente. Nenhum valor é exibido.
Com um ambiente só, compara o ambiente da pasta com ele.

Sai com código 1 quando há diferença e 0 quando não há. Valores diferentes entre ambientes costumam ser o normal:
com --names-only só os nomes contam, e a comparação não entra na auditoria.

Comparar valores exige login de pessoa: um service token alcança um ambiente só.`,
		EN: `Shows the names that exist in only one of the two environments and the ones whose value differs. No value is shown.
With a single environment, the folder's environment is compared with it.

Exits with code 1 when there is a difference and 0 when there is none. Different values between environments are
usually the normal case: with --names-only only the names count, and the comparison stays out of the audit log.

Comparing values takes a person's login: a service token reaches a single environment.`,
	},
	DiffExample: Msg{
		PT: `  johnnycat secrets diff stg prd
  johnnycat secrets diff prd --names-only   # o ambiente da pasta tem tudo que o prd tem?`,
		EN: `  johnnycat secrets diff stg prd
  johnnycat secrets diff prd --names-only   # does the folder's environment have all that prd has?`,
	},
	FlagNamesOnly: Msg{
		PT: "considera só os nomes, sem comparar valores",
		EN: "consider only the names, without comparing values",
	},
	DiffSame: Msg{
		PT: "escolha dois ambientes diferentes",
		EN: "choose two different environments",
	},
	DiffOnlyIn: Msg{
		PT: "só em %s",
		EN: "only in %s",
	},
	DiffValue: Msg{
		PT: "valor diferente",
		EN: "different value",
	},
	DiffNone: Msg{
		PT: "%s e %s têm os mesmos secrets com os mesmos valores (%d).",
		EN: "%s and %s have the same secrets with the same values (%d).",
	},
	DiffNoneNames: Msg{
		PT: "%s e %s têm os mesmos nomes (%d).",
		EN: "%s and %s have the same names (%d).",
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
	ColOrigin: Msg{
		PT: "ORIGEM",
		EN: "ORIGIN",
	},
	OriginOwn: Msg{
		PT: "próprio",
		EN: "own",
	},
	OriginInherited: Msg{
		PT: "herdado de %s",
		EN: "inherited from %s",
	},
	DiffInherited: Msg{
		PT: "em %s, herdado de %s",
		EN: "in %s, inherited from %s",
	},
	ColChangedAt: Msg{
		PT: "EM",
		EN: "AT",
	},
	// Date layout of the time package.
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
		PT: "Grava todas as variáveis de um arquivo .env ou JSON",
		EN: "Set every variable from a .env or JSON file",
	},
	ImportLong: Msg{
		PT: "Em um JSON, como o appsettings.json, o caminho de cada valor vira o nome: níveis unidos por __,\no índice no caso de listas, tudo em maiúsculas.\n\n  {\"Logging\": {\"LogLevel\": {\"Default\": \"Warning\"}}}  vira  LOGGING__LOGLEVEL__DEFAULT=Warning\n\nComentários e vírgula sobrando são aceitos. null, texto vazio, objeto vazio e lista vazia são pulados.\nNada é gravado se uma chave tiver caractere fora de letras, números e _, ou se dois caminhos derem o mesmo nome.\nO arquivo entra inteiro: para escolher as chaves, importe pelo painel.",
		EN: "In a JSON file, such as appsettings.json, the path of each value becomes the name: levels joined with __,\nthe index for lists, all in upper case.\n\n  {\"Logging\": {\"LogLevel\": {\"Default\": \"Warning\"}}}  becomes  LOGGING__LOGLEVEL__DEFAULT=Warning\n\nComments and a trailing comma are accepted. null, empty text, empty objects and empty lists are skipped.\nNothing is set if a key has a character other than letters, digits and _, or if two paths give the same name.\nThe whole file goes in: to choose the keys, import through the dashboard.",
	},
	FlagImportFormat: Msg{
		PT: "formato do arquivo: env ou json (padrão: pela extensão ou pelo conteúdo)",
		EN: "file format: env or json (default: from the extension or the content)",
	},
	// Count, list of paths.
	ImportSkipped: Msg{
		PT: "Pulados por estarem vazios (%d): %s\n",
		EN: "Skipped because they are empty (%d): %s\n",
	},
	ImportEmpty: Msg{
		PT: "%s não tem variáveis",
		EN: "%s has no variables",
	},
	ConfirmHelp: Msg{
		PT: "Remover sempre pede confirmação; gravar pede em ambientes marcados como produção no painel.\nSem terminal interativo, como em scripts e agentes, é preciso passar --yes.",
		EN: "Removing always asks for confirmation. Setting asks in environments marked as production in the dashboard.\nWithout an interactive terminal, as in scripts and agents, you must pass --yes.",
	},
	FlagYes: Msg{
		PT: "não pede confirmação",
		EN: "skip the confirmation",
	},
	AndMore: Msg{
		PT: "%s e mais %d",
		EN: "%s and %d more",
	},
	// List of names, project, environment.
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
	// Environment, list of names.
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

	JSONSyntax: Msg{
		PT: "JSON inválido na linha %d",
		EN: "invalid JSON on line %d",
	},
	JSONRoot: Msg{
		PT: "o JSON precisa ser um objeto, como {\"NOME\": \"valor\"}",
		EN: "the JSON must be an object, such as {\"NAME\": \"value\"}",
	},
	// Path in the file.
	JSONBadKey: Msg{
		PT: "chave %q: só letras, números e _ podem virar nome de secret; corrija no arquivo",
		EN: "key %q: only letters, digits and _ can become a secret name; fix it in the file",
	},
	// Path, name.
	JSONDigit: Msg{
		PT: "%q viraria o nome %s, que começa com número",
		EN: "%q would become the name %s, which starts with a digit",
	},
	// Path, length, limit.
	JSONLong: Msg{
		PT: "%q viraria um nome com %d caracteres; o limite é %d",
		EN: "%q would become a name with %d characters; the limit is %d",
	},
	// Earlier path, later path, name.
	JSONCollision: Msg{
		PT: "%q e %q virariam o mesmo nome, %s",
		EN: "%q and %q would become the same name, %s",
	},

	UpdateShort: Msg{
		PT: "Atualiza o johnnycat para a versão mais recente",
		EN: "Update johnnycat to the latest version",
	},
	UpdateLong: Msg{
		PT: "Baixa a versão mais recente das Releases, confere a soma SHA-256 e troca o binário em uso.\nNada é trocado se a soma não conferir ou se o binário novo não rodar. O comando não chama sudo.",
		EN: "Download the latest version from the Releases, check its SHA-256 sum and replace the binary in use.\nNothing is replaced if the sum does not match or if the new binary does not run. The command never calls sudo.",
	},
	FlagUpdateCheck: Msg{
		PT: "só diz se há versão nova, sem baixar nem trocar nada",
		EN: "only tell whether there is a new version, without downloading or replacing anything",
	},
	FlagUpdateVersion: Msg{
		PT: "versão a instalar, como 0.5.2, inclusive uma anterior (padrão: a mais recente)",
		EN: "version to install, such as 0.5.2, an earlier one included (default: the latest)",
	},
	UpdateCurrent: Msg{
		PT: "johnnycat %s já é a versão mais recente.",
		EN: "johnnycat %s is already the latest version.",
	},
	UpdateAvailable: Msg{
		PT: "Versão instalada: %s. Mais recente: %s. Rode `johnnycat update` para atualizar.",
		EN: "Installed version: %s. Latest: %s. Run `johnnycat update` to update.",
	},
	UpdateDownloading: Msg{
		PT: "Baixando johnnycat %s...",
		EN: "Downloading johnnycat %s...",
	},
	UpdateDone: Msg{
		PT: "johnnycat atualizado de %s para %s em %s",
		EN: "johnnycat updated from %s to %s at %s",
	},
	UpdateBadURL: Msg{
		PT: "JOHNNYCAT_RELEASES_URL precisa começar com https://, e o download não pode sair do HTTPS",
		EN: "JOHNNYCAT_RELEASES_URL must start with https://, and the download cannot leave HTTPS",
	},
	UpdateBadVersion: Msg{
		PT: "versão inválida %q; use o formato 0.5.2",
		EN: "invalid version %q; use the form 0.5.2",
	},
	UpdateDev: Msg{
		PT: "este binário (%s) não veio de uma release; informe a versão com --version",
		EN: "this binary (%s) did not come from a release; give the version with --version",
	},
	UpdateNoLatest: Msg{
		PT: "não foi possível descobrir a versão mais recente em %s: %v",
		EN: "could not find out the latest version at %s: %v",
	},
	UpdateDownloadFailed: Msg{
		PT: "não foi possível baixar %s: %v. Nada foi trocado",
		EN: "could not download %s: %v. Nothing was replaced",
	},
	UpdateNoSum: Msg{
		PT: "checksums.txt não tem a soma de %s; nada foi trocado",
		EN: "checksums.txt does not have the sum for %s; nothing was replaced",
	},
	UpdateBadSum: Msg{
		PT: "a soma SHA-256 de %s não confere; nada foi trocado",
		EN: "the SHA-256 sum of %s does not match; nothing was replaced",
	},
	UpdateNoBinary: Msg{
		PT: "o arquivo %s não tem o binário do johnnycat; nada foi trocado",
		EN: "the file %s does not have the johnnycat binary; nothing was replaced",
	},
	UpdateNoPermission: Msg{
		PT: "sem permissão para escrever em %s. Rode `sudo johnnycat update`, ou reinstale em outra pasta com JOHNNYCAT_INSTALL_DIR",
		EN: "no permission to write to %s. Run `sudo johnnycat update`, or reinstall in another folder with JOHNNYCAT_INSTALL_DIR",
	},
	UpdateBroken: Msg{
		PT: "o binário baixado não rodou nesta máquina; a versão instalada continua a mesma",
		EN: "the downloaded binary did not run on this machine; the installed version stays the same",
	},
}
