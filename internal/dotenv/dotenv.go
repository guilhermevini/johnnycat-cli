// Package dotenv reads and writes .env files.
package dotenv

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/guilhermevini/johnnycat-cli/internal/i18n"
)

var nameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Parse accepts comments, `export`, single quotes (literal) and double quotes
// (with escapes), both of which may span several lines. It does not expand variables.
func Parse(src string) (map[string]string, error) {
	src = strings.ReplaceAll(strings.TrimPrefix(src, "\ufeff"), "\r\n", "\n")
	out := map[string]string{}
	line := 1
	for src != "" {
		start := line
		cur, rest, _ := strings.Cut(src, "\n")
		trimmed := strings.TrimSpace(cur)
		if trimmed == "" || trimmed[0] == '#' {
			src = rest
			line++
			continue
		}
		name, _, ok := strings.Cut(cur, "=")
		if !ok {
			return nil, i18n.T.EnvMissingEquals.Errorf(start)
		}
		valueAt := len(name) + 1
		name = strings.TrimSpace(name)
		if after, found := strings.CutPrefix(name, "export "); found {
			name = strings.TrimSpace(after)
		}
		if !nameRe.MatchString(name) {
			return nil, i18n.T.EnvBadName.Errorf(start)
		}
		v := strings.TrimLeft(src[valueAt:], " \t")
		if v == "" || (v[0] != '"' && v[0] != '\'') {
			raw, rest, _ := strings.Cut(v, "\n")
			if i := strings.Index(raw, " #"); i >= 0 {
				raw = raw[:i]
			}
			if strings.HasPrefix(raw, "#") {
				raw = ""
			}
			out[name] = strings.TrimSpace(raw)
			src = rest
			line++
			continue
		}
		value, n, ok := quoted(v)
		if !ok {
			return nil, i18n.T.EnvUnclosedQuote.Errorf(start)
		}
		line += strings.Count(v[:n], "\n")
		tail, rest, _ := strings.Cut(v[n:], "\n")
		if t := strings.TrimSpace(tail); t != "" && t[0] != '#' {
			return nil, i18n.T.EnvTextAfterQuote.Errorf(line)
		}
		out[name] = value
		src = rest
		line++
	}
	return out, nil
}

// quoted reads a quoted value and returns how many bytes it consumed.
func quoted(s string) (string, int, bool) {
	q := s[0]
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		switch {
		case s[i] == q:
			return b.String(), i + 1, true
		case q == '"' && s[i] == '\\' && i+1 < len(s):
			i++
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case '"', '\\', '$', '`':
				b.WriteByte(s[i])
			default:
				b.WriteByte('\\')
				b.WriteByte(s[i])
			}
		default:
			b.WriteByte(s[i])
		}
	}
	return "", 0, false
}

var escaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`, "$", `\$`, "`", "\\`")

// Format writes in alphabetical order, always in double quotes.
func Format(vars map[string]string) string {
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(vars)) {
		fmt.Fprintf(&b, "%s=\"%s\"\n", k, escaper.Replace(vars[k]))
	}
	return b.String()
}
