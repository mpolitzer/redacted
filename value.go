package redacted

import (
	"errors"

	"go.yaml.in/yaml/v4"
)

type Value[T any] struct {
	Literal Literal[T]
	File    File[T]
}

func NewLiteralValue[T any](v T) Value[T] {
	return Value[T]{Literal: NewLiteral(v)}
}

// NewFileValue returns a Value holding the contents of path.
func NewFileValue[T any](path string) (Value[T], error) {
	var v Value[T]
	if err := v.File.load(path); err != nil {
		return v, err
	}
	return v, nil
}

// Value returns the file contents if this Value references a file,
// otherwise the literal value.
func (e Value[T]) Value() T {
	if e.File.Path() != "" {
		return e.File.Value()
	}
	return e.Literal.Value()
}

func (e Value[T]) String() string {
	return "[REDACTED]"
}

func (e Value[T]) MarshalYAML() (any, error) {
	if e.File.Path() != "" {
		return struct {
			File string `yaml:"file"`
		}{e.File.Path()}, nil
	}
	return e.Literal.MarshalYAML()
}

func (e *Value[T]) UnmarshalYAML(node *yaml.Node) error {
	*e = Value[T]{} // drop any prior state; re-unmarshal must replace
	if node.Kind == yaml.ScalarNode {
		return node.Decode(&e.Literal)
	}
	if node.Kind != yaml.MappingNode || len(node.Content) != 2 || node.Content[0].Value != "file" {
		return errors.New("redacted.Value: expected scalar or {file: path}")
	}
	return node.Content[1].Decode(&e.File)
}
