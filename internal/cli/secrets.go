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
	return &cobra.Command{
		Use: "set NOME | NOME=valor...", Short: "Grava um ou mais secrets",
		Long:    "Com só o NOME, o valor é pedido sem aparecer na tela, ou lido da entrada padrão.\nPrefira essa forma: NOME=valor fica no histórico do shell.",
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
			return a.update(cmd, set, nil)
		},
	}
}

func (a *app) readValue(name string) (string, error) {
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		fmt.Fprintf(a.err, "Valor de %s: ", name)
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(a.err)
		return string(b), err
	}
	b, err := io.ReadAll(a.in)
	// `echo valor |` acrescenta uma quebra que não faz parte do valor.
	return strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r"), err
}

func (a *app) deleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete NOME...", Short: "Remove secrets (o histórico fica no painel)", Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return a.update(cmd, nil, args) },
	}
}

func (a *app) importCmd() *cobra.Command {
	return &cobra.Command{
		Use: "import ARQUIVO", Short: "Grava todas as variáveis de um arquivo .env", Args: cobra.ExactArgs(1),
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
			return a.update(cmd, set, nil)
		},
	}
}

func (a *app) update(cmd *cobra.Command, set map[string]string, del []string) error {
	c, t, err := a.connect(cmd.Context())
	if err != nil {
		return err
	}
	ch, err := c.Update(cmd.Context(), t, set, del)
	if err != nil {
		return err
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
