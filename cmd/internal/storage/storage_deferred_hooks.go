package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const deferredHooksFileName = "deferred-hooks.jsonl"

// maxDeferredHooksSize is the maximum size of the deferred hooks file.
const maxDeferredHooksSize = 1 << 20

// DeferredHook is a reference to a hook script of a certificate, which is run later by another process.
type DeferredHook struct {
	Certificate string `json:"certificate"`
	Stage       string `json:"stage"`
	Index       int    `json:"index"`
	HookScript  string `json:"hookScript"`
}

// DeferredHooksStorage is a storage for the deferred hooks.
//
// filePath:
//
//	./.lego/deferred-hooks.jsonl
//	     │      └── deferred hooks file (one JSON object per line)
//	     └── "path" option
type DeferredHooksStorage struct {
	filePath string
}

// NewDeferredHooksStorage creates a new DeferredHooksStorage.
func NewDeferredHooksStorage(basePath string) *DeferredHooksStorage {
	return &DeferredHooksStorage{
		filePath: filepath.Join(basePath, deferredHooksFileName),
	}
}

// Append appends a deferred hook to the file.
func (s *DeferredHooksStorage) Append(hook *DeferredHook) error {
	line, err := json.Marshal(hook)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(s.filePath, os.O_WRONLY|os.O_APPEND|os.O_CREATE, filePerm)
	if err != nil {
		return err
	}

	_, err = file.Write(append(line, '\n'))

	return errors.Join(err, file.Close())
}

// Take reads and removes the file, and returns the deferred hooks.
// The file may be written by a less privileged process:
// it must be a regular file, its size is limited, and each line is decoded strictly.
// The errors of the invalid lines are returned with the deferred hooks of the valid lines.
func (s *DeferredHooksStorage) Take() ([]*DeferredHook, error) {
	data, err := s.read()
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("read the deferred hooks: %w", err)
	}

	err = os.Remove(s.filePath)
	if err != nil {
		return nil, fmt.Errorf("remove the deferred hooks: %w", err)
	}

	return decodeDeferredHooks(data)
}

// Peek reads the file, and returns the deferred hooks, like Take, but does not remove the file.
func (s *DeferredHooksStorage) Peek() ([]*DeferredHook, error) {
	data, err := s.read()
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("read the deferred hooks: %w", err)
	}

	return decodeDeferredHooks(data)
}

func decodeDeferredHooks(data []byte) ([]*DeferredHook, error) {
	var (
		hooks []*DeferredHook
		errs  []error
	)

	for i, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}

		hook, err := decodeDeferredHook(line)
		if err != nil {
			errs = append(errs, fmt.Errorf("deferred hooks: line %d: %w", i+1, err))

			continue
		}

		hooks = append(hooks, hook)
	}

	return hooks, errors.Join(errs...)
}

func (s *DeferredHooksStorage) read() ([]byte, error) {
	info, err := os.Lstat(s.filePath)
	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%q is not a regular file", s.filePath)
	}

	file, err := os.Open(s.filePath)
	if err != nil {
		return nil, err
	}

	defer func() { _ = file.Close() }()

	openedInfo, err := file.Stat()
	if err != nil {
		return nil, err
	}

	// The file can be replaced between Lstat and Open.
	if !os.SameFile(info, openedInfo) {
		return nil, fmt.Errorf("%q was replaced while being opened", s.filePath)
	}

	data, err := io.ReadAll(io.LimitReader(file, maxDeferredHooksSize+1))
	if err != nil {
		return nil, err
	}

	if len(data) > maxDeferredHooksSize {
		return nil, fmt.Errorf("%q is larger than %d bytes", s.filePath, maxDeferredHooksSize)
	}

	return data, nil
}

func decodeDeferredHook(line []byte) (*DeferredHook, error) {
	decoder := json.NewDecoder(bytes.NewReader(line))
	decoder.DisallowUnknownFields()

	hook := new(DeferredHook)

	err := decoder.Decode(hook)
	if err != nil {
		return nil, err
	}

	_, err = decoder.Token()
	if !errors.Is(err, io.EOF) {
		return nil, errors.New("unexpected data after the object")
	}

	return hook, nil
}
