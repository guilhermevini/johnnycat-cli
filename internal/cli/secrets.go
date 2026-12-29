package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"

	"github.com/guilhermevini/johnnycat-cli/internal/api"
	"github.com/guilhermevini/johnnycat-cli/internal/dotenv"
)

func (a *app) table(rows [][]string) error {
	w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
	for _, r := range rows {
		fmt.Fprintln(w, strings.Join(r, "\t"))
	}
	return w.Flush()
}

func (a *app) secretsCmd() *cobra.Command {
	var show bool
	list := func(cmd *cobra.Command, _ []string) error {
		c, t, err := a.connect(cmd.Context())
		if err != nil {
			return err
		}
		ss, err := c.Secrets(cmd.Context(), t, show)
		if err != nil {
			return err
		}
		if a.json {
			list := make([]map[string]any, 0, len(ss))
			for _, s := range ss {
				m := map[string]any{"name": s.Name, "version": s.Version, "updated_by": s.UpdatedBy, "updated_at": s.UpdatedAt}
				if show {
					m["value"] = s.Value
				}
				list = append(list, m)
			}
			return a.printJSON(map[string]any{"project_id": t.ProjectID, "environment": t.Name, "secrets": list})
		}
		head := []string{"NOME", "VERSÃO", "ALTERADO POR", "EM"}
		if show {
			head = slices.Insert(head, 1, "VALOR")
		}
		rows := [][]string{head}
		for _, s := range ss {
			row := []string{s.Name, fmt.Sprint(s.Version), s.UpdatedBy, s.UpdatedAt.Local().Format("02/01/2006 15:04")}
			if show {
				// %q evita que quebras de linha e escapes de terminal bagunçem a tabela.
				row = slices.Insert(row, 1, fmt.Sprintf("%q", s.Value))
			}
			rows = append(rows, row)
		}
		return a.table(rows)
	}
	root := &cobra.Command{Use: "secrets", Short: "Lista e altera secrets", Args: cobra.NoArgs, RunE: list}
	root.Flags().BoolVar(&show, "show", false, "mostra os valores")
	a.jsonFlag(root)
	root.AddCommand(a.getCmd(), a.setCmd(), a.deleteCmd(), a.importCmd(), a.downloadCmd())
	return root
}

func (a *app) getCmd() *cobra.Command {
	return &cobra.Command{
		Use: "get NOME", Short: "Escreve o valor de um secret na saída padrão", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, t, err := a.connect(cmd.Context())
			if err != nil {
				return err
			}
			s, err := c.Secret(cmd.Context(), t, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(a.out, s.Value)
			return nil
		},
	}
}

func (a *app) setCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "set NOME | NOME=valor...", Short: "Grava um ou mais secrets",
		Long:    "Com só o NOME, o valor é pedido sem aparecer na tela, ou lido da entrada padrão.\nPrefira essa forma: NOME=valor fica no histórico do shell.\n\n" + confirmHelp,
		Example: "  johnnycat secrets set API_KEY\n  johnnycat secrets set TLS_KEY < chave.pem\n  johnnycat secrets set PORT=8080 LOG_LEVEL=debug",
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			set := map[string]string{}
			if len(args) == 1 && !strings.Contains(args[0], "=") {
				v, err := a.readValue(args[0])
				if err != nil {
					return err
				}
				set[args[0]] = v
			} else {
				for _, arg := range args {
					k, v, ok := strings.Cut(arg, "=")
					if !ok {
						return fmt.Errorf("%q não está no formato NOME=valor", arg)
					}
					set[k] = v
				}
			}
			return a.update(cmd, set, nil, yes)
		},
	}
	return a.confirmFlags(cmd, &yes)
}

func (a *app) readValue(name string) (string, error) {
	if a.interactive() {
		fmt.Fprintf(a.err, "Valor de %s: ", name)
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(a.err)
		return string(b), err
	}
	b, err := io.ReadAll(a.in)
	if err != nil {
		return "", err
	}
	// `echo valor |` acrescenta uma quebra que não faz parte do valor.
	v := strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r")
	if v == "" {
		// Um agente ou script com a entrada fechada gravaria vazio sem querer.
		return "", fmt.Errorf("a entrada padrão veio vazia; passe o valor por ela (comando | johnnycat secrets set %s) ou use %s= para gravar vazio", name, name)
	}
	return v, nil
}

func (a *app) deleteCmd() *cobra.Command {
	var yes bool
	return a.confirmFlags(&cobra.Command{
		Use: "delete NOME...", Short: "Remove secrets (o histórico fica no painel)", Long: confirmHelp, Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return a.update(cmd, nil, args, yes) },
	}, &yes)
}

func (a *app) importCmd() *cobra.Command {
	var yes bool
	return a.confirmFlags(&cobra.Command{
		Use: "import ARQUIVO", Short: "Grava todas as variáveis de um arquivo .env", Long: confirmHelp, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			set, err := dotenv.Parse(string(b))
			if err != nil {
				return fmt.Errorf("%s: %w", args[0], err)
			}
			if len(set) == 0 {
				return fmt.Errorf("%s não tem variáveis", args[0])
			}
			return a.update(cmd, set, nil, yes)
		},
	}, &yes)
}

const confirmHelp = "Remover sempre pede confirmação; gravar pede em ambientes de produção (prd, prod...).\nSem terminal interativo, como em scripts e agentes, é preciso passar --yes."

func (a *app) confirmFlags(cmd *cobra.Command, yes *bool) *cobra.Command {
	cmd.Flags().BoolVarP(yes, "yes", "y", false, "não pede confirmação")
	return a.jsonFlag(cmd)
}

// isProd segue a regra do painel: prd, prod, production...
func isProd(env string) bool { return strings.HasPrefix(env, "prd") || strings.HasPrefix(env, "prod") }

// confirm protege contra engano de quem opera o terminal. Quem não pode
// alterar continua barrado pela API.
func (a *app) confirm(cmd *cobra.Command, c *api.Client, t api.Env, set map[string]string, del []string) error {
	verb, prep, names := "Gravar", "em", slices.Sorted(maps.Keys(set))
	if len(del) > 0 {
		verb, prep, names = "Remover", "de", del
	} else if !isProd(t.Name) {
		return nil
	}
	project := t.Project
	if project == "" {
		project = t.ProjectID
		if ps, err := c.Projects(cmd.Context()); err == nil {
			for _, p := range ps {
				if p.ID == t.ProjectID {
					project = p.Slug
				}
			}
		}
	}
	list := strings.Join(names, ", ")
	if len(names) > 8 {
		list = fmt.Sprintf("%s e mais %d", strings.Join(names[:8], ", "), len(names)-8)
	}
	what := fmt.Sprintf("%s %s %s %s/%s", verb, list, prep, project, t.Name)
	if a.json || !a.interactive() {
		return fmt.Errorf("%s exige confirmação: repita o comando com --yes", strings.ToLower(what[:1])+what[1:])
	}
	fmt.Fprintf(a.err, "%s? [s/N]: ", what)
	line, _ := a.in.ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "s", "sim", "y", "yes":
		return nil
	}
	return errors.New("cancelado, nada foi alterado")
}

func (a *app) update(cmd *cobra.Command, set map[string]string, del []string, yes bool) error {
	c, t, err := a.connect(cmd.Context())
	if err != nil {
		return err
	}
	if !yes {
		if err := a.confirm(cmd, c, t, set, del); err != nil {
			return err
		}
	}
	ch, err := c.Update(cmd.Context(), t, set, del)
	if err != nil {
		return err
	}
	if a.json {
		defer a.printJSON(map[string]any{
			"project_id": t.ProjectID, "environment": t.Name,
			"changed": append([]string{}, ch.Changed...), "deleted": append([]string{}, ch.Deleted...),
		})
	}
	if len(ch.Changed) > 0 {
		fmt.Fprintf(a.err, "Gravado em %s: %s\n", t.Name, strings.Join(ch.Changed, ", "))
	}
	if len(ch.Deleted) > 0 {
		fmt.Fprintf(a.err, "Removido de %s: %s\n", t.Name, strings.Join(ch.Deleted, ", "))
	}
	if len(ch.Changed)+len(ch.Deleted) == 0 {
		fmt.Fprintln(a.err, "Nada mudou.")
	}
	return nil
}

func (a *app) downloadCmd() *cobra.Command {
	var format, output string
	cmd := &cobra.Command{
		Use: "download", Short: "Exporta os secrets do ambiente", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !slices.Contains(formats, format) {
				return errors.New("formato inválido; use um destes: " + strings.Join(formats, ", "))
			}
			vars, err := a.values(cmd.Context())
			if err != nil {
				return err
			}
			text, err := render(format, vars)
			if err != nil {
				return err
			}
			if output == "" {
				_, err = io.WriteString(a.out, text)
				return err
			}
			if err := writePrivate(output, text); err != nil {
				return err
			}
			fmt.Fprintf(a.err, "%d secrets em %s. Não coloque esse arquivo no Git.\n", len(vars), output)
			return nil
		},
	}
	cmd.Flags().StringVarP(&format, "format", "f", "env", strings.Join(formats, ", "))
	cmd.Flags().StringVarP(&output, "output", "o", "", "arquivo de destino (padrão: saída padrão)")
	return cmd
}

// writePrivate garante 0600 mesmo quando o arquivo já existia mais aberto.
func writePrivate(path, text string) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".johnnycat-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

var formats = []string{"env", "docker", "json", "yaml"}

func render(format string, vars map[string]string) (string, error) {
	switch format {
	case "json":
		var b strings.Builder
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false) // mantém & < > legíveis nas URLs
		enc.SetIndent("", "  ")
		err := enc.Encode(vars)
		return b.String(), err
	case "yaml":
		b, err := yaml.Marshal(vars)
		return string(b), err
	case "docker":
		// `docker --env-file` não entende aspas nem valores com várias linhas.
		var b strings.Builder
		for _, k := range slices.Sorted(maps.Keys(vars)) {
			if strings.ContainsAny(vars[k], "\r\n") {
				return "", fmt.Errorf("%s tem quebra de linha, que o formato docker não aceita", k)
			}
			fmt.Fprintf(&b, "%s=%s\n", k, vars[k])
		}
		return b.String(), nil
	}
	return dotenv.Format(vars), nil
}
