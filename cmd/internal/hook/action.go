package hook

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-acme/lego/v5/cmd/internal/hook/tmpl"
)

// shell is the shell used to run the script actions.
const shell = "/bin/sh"

// Action represents a hook action.
type Action struct {
	// Name identifies the action in the errors.
	Name string

	// Argv is the command and its arguments.
	Argv []string

	// Script is a shell script, run instead of Argv if not empty.
	Script string

	// Templated enables the template rendering of Argv or Script.
	Templated bool

	// DefaultVars are the default variables of this action, overridden by the variables of the Manager.
	DefaultVars map[string]string

	// Vars are the variables of this action, overriding the variables of the Manager.
	Vars map[string]string

	Timeout time.Duration

	// Defer is called instead of running the action, if not nil.
	Defer func() error
}

// templateData is the data available in the action templates.
type templateData struct {
	Account AccountMetadata
	Cert    CertificateMetadata
	Vars    map[string]string
}

func newTemplateData(meta *Metadata, vars map[string]string) *templateData {
	data := &templateData{Vars: vars}

	if meta.Account != nil {
		data.Account = *meta.Account
	}

	if meta.Cert != nil {
		data.Cert = *meta.Cert
	}

	return data
}

// command returns the command line of the action.
func (a *Action) command(data *templateData) ([]string, error) {
	if a.Script == "" {
		return a.render(a.Argv, data)
	}

	body, err := a.render([]string{a.Script}, data)
	if err != nil {
		return nil, err
	}

	// The action name is passed as $0, so it is used in the shell error messages.
	return []string{shell, "-c", body[0], a.Name}, nil
}

func (a *Action) render(texts []string, data *templateData) ([]string, error) {
	if !a.Templated {
		return texts, nil
	}

	rendered := make([]string, len(texts))

	for i, text := range texts {
		t, err := tmpl.Parse(a.Name, text)
		if err != nil {
			return nil, fmt.Errorf("parse template: %w", err)
		}

		var b strings.Builder

		err = t.Execute(&b, data)
		if err != nil {
			return nil, fmt.Errorf("render template: %w", err)
		}

		rendered[i] = b.String()
	}

	return rendered, nil
}
