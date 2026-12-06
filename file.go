package redacted

import (
	"errors"
	"os"

	"go.yaml.in/yaml/v4"
)

// File holds a path and its contents in value or "" for the zero File.
type File[T any] struct {
	path  string
	value T
}

func (f File[T]) Path() string {
	return f.path
}

func (f File[T]) Value() T {
	return f.value
}

func (f File[T]) String() string {
	return "[REDACTED]"
}

func (f File[T]) MarshalYAML() (any, error) {
	return f.path, nil
}

func (f *File[T]) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		*f = File[T]{} // drop any prior state; re-unmarshal must replace
		return errors.New("redacted.File: expected scalar")
	}
	return f.load(node.Value)
}

func (f *File[T]) load(path string) error {
	*f = File[T]{} // drop any prior state
	bytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	f.path = path
	if b, ok := any(&f.value).(*[]byte); ok {
		*b = bytes // raw contents, regardless of format
		return nil
	}
	return yaml.Unmarshal(bytes, &f.value)
}
