package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeferredHooksStorage_Append(t *testing.T) {
	basePath := t.TempDir()

	store := NewDeferredHooksStorage(basePath)

	err := store.Append(&DeferredHook{Certificate: "a", Stage: "deploy", Index: 1, HookScript: "reload"})
	require.NoError(t, err)

	err = store.Append(&DeferredHook{Certificate: "b", Stage: "deploy", Index: 0, HookScript: "push"})
	require.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(basePath, deferredHooksFileName))
	require.NoError(t, err)

	expected := `{"certificate":"a","stage":"deploy","index":1,"hookScript":"reload"}
{"certificate":"b","stage":"deploy","index":0,"hookScript":"push"}
`

	assert.Equal(t, expected, string(data))
}

func TestDeferredHooksStorage_Take(t *testing.T) {
	basePath := t.TempDir()

	store := NewDeferredHooksStorage(basePath)

	expected := []*DeferredHook{
		{Certificate: "a", Stage: "deploy", Index: 1, HookScript: "reload"},
		{Certificate: "b", Stage: "deploy", Index: 0, HookScript: "push"},
	}

	for _, hook := range expected {
		err := store.Append(hook)
		require.NoError(t, err)
	}

	hooks, err := store.Take()
	require.NoError(t, err)

	assert.Equal(t, expected, hooks)

	assert.NoFileExists(t, filepath.Join(basePath, deferredHooksFileName))

	hooks, err = store.Take()
	require.NoError(t, err)

	assert.Empty(t, hooks)
}

func TestDeferredHooksStorage_Peek(t *testing.T) {
	basePath := t.TempDir()

	store := NewDeferredHooksStorage(basePath)

	hooks, err := store.Peek()
	require.NoError(t, err)

	assert.Empty(t, hooks)

	expected := []*DeferredHook{
		{Certificate: "a", Stage: "deploy", Index: 1, HookScript: "reload"},
	}

	err = store.Append(expected[0])
	require.NoError(t, err)

	for range 2 {
		hooks, err = store.Peek()
		require.NoError(t, err)

		assert.Equal(t, expected, hooks)

		assert.FileExists(t, filepath.Join(basePath, deferredHooksFileName))
	}
}

func TestDeferredHooksStorage_Take_invalidLines(t *testing.T) {
	basePath := t.TempDir()

	content := `{"certificate":"a","stage":"deploy","index":1,"hookScript":"reload"}
not json

{"certificate":"b","stage":"deploy","index":0,"hookScript":"push","argv":["sh"]}
{"certificate":"c","stage":"deploy","index":0,"hookScript":"push"} {"certificate":"d"}
{"certificate":"e","stage":"deploy","index":2,"hookScript":"push"}`

	err := os.WriteFile(filepath.Join(basePath, deferredHooksFileName), []byte(content), 0o600)
	require.NoError(t, err)

	hooks, err := NewDeferredHooksStorage(basePath).Take()
	require.Error(t, err)

	assert.ErrorContains(t, err, "deferred hooks: line 2: ")
	assert.ErrorContains(t, err, `deferred hooks: line 4: json: unknown field "argv"`)
	assert.ErrorContains(t, err, "deferred hooks: line 5: unexpected data after the object")

	expected := []*DeferredHook{
		{Certificate: "a", Stage: "deploy", Index: 1, HookScript: "reload"},
		{Certificate: "e", Stage: "deploy", Index: 2, HookScript: "push"},
	}

	assert.Equal(t, expected, hooks)

	assert.NoFileExists(t, filepath.Join(basePath, deferredHooksFileName))
}

func TestDeferredHooksStorage_Take_symlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows")
	}

	basePath := t.TempDir()

	target := filepath.Join(t.TempDir(), "target")

	err := os.WriteFile(target, []byte(`{"certificate":"a","stage":"deploy","index":1,"hookScript":"reload"}`), 0o600)
	require.NoError(t, err)

	err = os.Symlink(target, filepath.Join(basePath, deferredHooksFileName))
	require.NoError(t, err)

	hooks, err := NewDeferredHooksStorage(basePath).Take()
	require.ErrorContains(t, err, "is not a regular file")

	assert.Empty(t, hooks)

	// The symlink is kept, so the problem can be investigated.
	_, err = os.Lstat(filepath.Join(basePath, deferredHooksFileName))
	require.NoError(t, err)
}

func TestDeferredHooksStorage_Take_tooLarge(t *testing.T) {
	basePath := t.TempDir()

	err := os.WriteFile(filepath.Join(basePath, deferredHooksFileName), bytes.Repeat([]byte("\n"), maxDeferredHooksSize+1), 0o600)
	require.NoError(t, err)

	hooks, err := NewDeferredHooksStorage(basePath).Take()
	require.ErrorContains(t, err, "is larger than")

	assert.Empty(t, hooks)
}
