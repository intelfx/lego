package hook

import (
	"maps"
	"time"

	"github.com/go-acme/lego/v5/cmd/internal/storage"
)

type Option func(m *Manager)

// Noop is a no-op option.
func Noop(m *Manager) {}

// WithPre adds a pre-hook.
func WithPre(cmd string, args []string, timeout time.Duration) Option {
	return func(m *Manager) {
		m.pre = appendCommand(m.pre, cmd, args, timeout)
	}
}

// WithDeploy adds a deploy-hook.
func WithDeploy(cmd string, args []string, timeout time.Duration) Option {
	return func(m *Manager) {
		m.deploy = appendCommand(m.deploy, cmd, args, timeout)
	}
}

// WithPost adds a post-hook.
func WithPost(cmd string, args []string, timeout time.Duration) Option {
	return func(m *Manager) {
		m.post = appendCommand(m.post, cmd, args, timeout)
	}
}

// WithPreActions adds pre-hook actions.
func WithPreActions(actions ...*Action) Option {
	return func(m *Manager) {
		m.pre = append(m.pre, actions...)
	}
}

// WithDeployActions adds deploy-hook actions.
func WithDeployActions(actions ...*Action) Option {
	return func(m *Manager) {
		m.deploy = append(m.deploy, actions...)
	}
}

// WithPostActions adds post-hook actions.
func WithPostActions(actions ...*Action) Option {
	return func(m *Manager) {
		m.post = append(m.post, actions...)
	}
}

// WithVars adds variables passed to all the actions.
func WithVars(vars map[string]string) Option {
	return func(m *Manager) {
		if len(vars) == 0 {
			return
		}

		if m.vars == nil {
			m.vars = make(map[string]string)
		}

		maps.Copy(m.vars, vars)
	}
}

// WithAccountMetadata initializes the metadata with the account data.
func WithAccountMetadata(account *storage.Account) Option {
	return func(m *Manager) {
		if account == nil {
			return
		}

		addAccountMetadata(&m.metadata, account)
	}
}

// appendCommand appends a command to the actions.
func appendCommand(actions []*Action, cmd string, args []string, timeout time.Duration) []*Action {
	if cmd == "" {
		return actions
	}

	return append(actions, &Action{
		Argv:    append([]string{cmd}, args...),
		Timeout: timeout,
	})
}
