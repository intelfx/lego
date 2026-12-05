package hook

import (
	"strings"
	"time"

	"github.com/go-acme/lego/v5/cmd/internal/storage"
)

type Option func(m *Manager)

// Noop is a no-op option.
func Noop(m *Manager) {}

// WithPre adds a pre-hook.
func WithPre(cmd string, timeout time.Duration) Option {
	return func(m *Manager) {
		m.pre = appendCommand(m.pre, cmd, timeout)
	}
}

// WithDeploy adds a deploy-hook.
func WithDeploy(cmd string, timeout time.Duration) Option {
	return func(m *Manager) {
		m.deploy = appendCommand(m.deploy, cmd, timeout)
	}
}

// WithPost adds a post-hook.
func WithPost(cmd string, timeout time.Duration) Option {
	return func(m *Manager) {
		m.post = appendCommand(m.post, cmd, timeout)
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

// appendCommand appends a command (arguments separated by whitespace) to the actions.
func appendCommand(actions []*Action, cmd string, timeout time.Duration) []*Action {
	argv := strings.Fields(cmd)
	if len(argv) == 0 {
		return actions
	}

	return append(actions, &Action{
		Argv:    argv,
		Timeout: timeout,
	})
}
