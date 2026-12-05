// Package tmpl contains the template engine used to render the hook commands.
package tmpl

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/Masterminds/sprig/v3"
)

// FuncMap returns the functions available in the hook templates.
func FuncMap() template.FuncMap {
	funcs := sprig.TxtFuncMap()
	funcs["shq"] = ShellQuote

	return funcs
}

// Parse parses a hook template.
// Referencing a missing map key (e.g. an undefined variable) is an execution error.
func Parse(name, text string) (*template.Template, error) {
	return template.New(name).
		Funcs(FuncMap()).
		Option("missingkey=error").
		Parse(text)
}

// ShellQuote quotes a value for a POSIX shell.
// The elements of a list are quoted separately and joined with spaces.
func ShellQuote(value any) string {
	switch v := value.(type) {
	case []string:
		return quoteAll(v)

	case []any:
		elems := make([]string, len(v))
		for i, e := range v {
			elems[i] = fmt.Sprint(e)
		}

		return quoteAll(elems)

	default:
		return quote(fmt.Sprint(v))
	}
}

func quoteAll(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = quote(v)
	}

	return strings.Join(quoted, " ")
}

func quote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
