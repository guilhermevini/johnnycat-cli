// Package jsonenv turns a JSON document, such as an appsettings.json, into
// secret names and values. The dashboard has a twin of this reader with the
// same test cases (testdata/cases.json).
package jsonenv

import (
	"encoding/json"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/guilhermevini/johnnycat-cli/internal/i18n"
)

// MaxName is the longest secret name the server accepts.
const MaxName = 128

// Kind tells the refusals apart.
type Kind string

const (
	Syntax    Kind = "syntax"    // not JSON, even with comments and trailing commas
	Root      Kind = "root"      // the document is not an object
	Key       Kind = "key"       // a key has a character outside A-Z a-z 0-9 _
	Digit     Kind = "digit"     // the name would start with a digit
	Long      Kind = "long"      // the name would pass MaxName
	Collision Kind = "collision" // two paths give the same name
)

// Error is a refusal. Path and Other are display paths: the keys and list
// indexes down to the value, joined with a colon.
type Error struct {
	Kind  Kind
	Path  string // Key, Digit, Long: where it is; Collision: the later path
	Other string // Collision: the earlier path
	Name  string // Digit, Long, Collision: the name the path would get
	Line  int    // Syntax
}

func (e *Error) Error() string {
	t := &i18n.T
	switch e.Kind {
	case Root:
		return t.JSONRoot.String()
	case Key:
		return t.JSONBadKey.Sprintf(e.Path)
	case Digit:
		return t.JSONDigit.Sprintf(e.Path, e.Name)
	case Long:
		return t.JSONLong.Sprintf(e.Path, len(e.Name), MaxName)
	case Collision:
		return t.JSONCollision.Sprintf(e.Other, e.Path, e.Name)
	}
	return t.JSONSyntax.Sprintf(e.Line)
}

var keyRe = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// Parse reads a JSON object, flat or nested. The path of each value becomes
// its name: levels joined with "__", the index for lists, all in upper case.
// Text keeps its value; numbers and booleans keep the spelling of the file.
// null, empty text, empty objects and empty lists produce nothing and are
// returned in skipped, as display paths, in document order.
//
// Comments and a trailing comma are accepted, as .NET does. The first problem
// in document order is returned as an *Error, and then nothing else is.
func Parse(src string) (vars map[string]string, skipped []string, err error) {
	src, err = strip(strings.TrimPrefix(src, "\ufeff"))
	if err != nil {
		return nil, nil, err
	}
	p := &parser{dec: json.NewDecoder(strings.NewReader(src)), src: src, vars: map[string]string{}, from: map[string]string{}}
	p.dec.UseNumber() // keeps 1.50 and long numbers as they were written
	tok, err := p.dec.Token()
	if err != nil {
		return nil, nil, p.syntax()
	}
	if tok != json.Delim('{') {
		return nil, nil, &Error{Kind: Root}
	}
	if err := p.object(nil); err != nil {
		return nil, nil, err
	}
	if _, err := p.dec.Token(); err != io.EOF {
		return nil, nil, p.syntax()
	}
	return p.vars, p.skipped, nil
}

// strip blanks out comments and trailing commas, outside strings. It keeps the
// length and the line breaks, so the positions still match the file.
func strip(src string) (string, error) {
	b := []byte(src)
	inString := false
	last := byte(0) // last byte that is not space or comment
	comma := -1     // a comma that is trailing if a closing bracket comes next
	for i := 0; i < len(b); i++ {
		c := b[i]
		if inString {
			if c == '\\' {
				i++
			} else if c == '"' {
				inString = false
			}
			continue
		}
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
		case c == '/' && i+1 < len(b) && b[i+1] == '/':
			for ; i < len(b) && b[i] != '\n'; i++ {
				b[i] = ' '
			}
		case c == '/' && i+1 < len(b) && b[i+1] == '*':
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return "", &Error{Kind: Syntax, Line: 1 + strings.Count(src[:i], "\n")}
			}
			for end += i + 4; i < end; i++ {
				if b[i] != '\n' {
					b[i] = ' '
				}
			}
			i--
		case c == ',':
			// Only a comma after a value can be a trailing one: [,] is still an error.
			comma = -1
			if last != 0 && last != '{' && last != '[' && last != ',' {
				comma = i
			}
			last = c
		case c == '}' || c == ']':
			if comma >= 0 {
				b[comma] = ' '
			}
			comma, last = -1, c
		default:
			inString = c == '"'
			comma, last = -1, c
		}
	}
	return string(b), nil
}

type parser struct {
	dec     *json.Decoder
	src     string
	vars    map[string]string
	from    map[string]string // name -> display path that produced it
	skipped []string
}

func (p *parser) syntax() error {
	off := min(int(p.dec.InputOffset()), len(p.src))
	return &Error{Kind: Syntax, Line: 1 + strings.Count(p.src[:off], "\n")}
}

func display(path []string) string { return strings.Join(path, ":") }

// object reads the members after the opening brace, up to the closing one.
func (p *parser) object(path []string) error {
	for p.dec.More() {
		tok, err := p.dec.Token()
		key, ok := tok.(string)
		if err != nil || !ok {
			return p.syntax()
		}
		sub := append(path[:len(path):len(path)], key)
		if !keyRe.MatchString(key) {
			return &Error{Kind: Key, Path: display(sub)}
		}
		if err := p.value(sub); err != nil {
			return err
		}
	}
	return p.close()
}

func (p *parser) list(path []string) error {
	for i := 0; p.dec.More(); i++ {
		if err := p.value(append(path[:len(path):len(path)], strconv.Itoa(i))); err != nil {
			return err
		}
	}
	return p.close()
}

// close reads the closing bracket; the decoder checks that it is the right one.
func (p *parser) close() error {
	if _, err := p.dec.Token(); err != nil {
		return p.syntax()
	}
	return nil
}

func (p *parser) value(path []string) error {
	tok, err := p.dec.Token()
	if err != nil {
		return p.syntax()
	}
	switch v := tok.(type) {
	case json.Delim:
		if !p.dec.More() { // empty, or broken: close tells which
			if err := p.close(); err != nil {
				return err
			}
			return p.skip(path)
		}
		if v == '{' {
			return p.object(path)
		}
		return p.list(path)
	case string:
		if v == "" {
			return p.skip(path)
		}
		return p.produce(path, v)
	case json.Number:
		return p.produce(path, v.String())
	case bool:
		return p.produce(path, strconv.FormatBool(v))
	}
	return p.skip(path) // null
}

func (p *parser) skip(path []string) error {
	p.skipped = append(p.skipped, display(path))
	return nil
}

func (p *parser) produce(path []string, value string) error {
	name := strings.ToUpper(strings.Join(path, "__"))
	at := display(path)
	switch other, taken := p.from[name]; {
	case name[0] >= '0' && name[0] <= '9':
		return &Error{Kind: Digit, Path: at, Name: name}
	case len(name) > MaxName:
		return &Error{Kind: Long, Path: at, Name: name}
	case taken:
		return &Error{Kind: Collision, Path: at, Other: other, Name: name}
	}
	p.from[name] = at
	p.vars[name] = value
	return nil
}
