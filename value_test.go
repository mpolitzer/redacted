package redacted

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.yaml.in/yaml/v4"
)

type eitherConf struct {
	Foo Value[string] `yaml:"foo"`
}

func TestEitherLiteral(t *testing.T) {
	var c eitherConf
	assert.NoError(t, yaml.Unmarshal([]byte("foo: literal"), &c))
	assert.Equal(t, "literal", c.Foo.Value())
	assert.Equal(t, "[REDACTED]", c.Foo.String())

	out, err := yaml.Marshal(c)
	assert.NoError(t, err)
	assert.Contains(t, string(out), "[REDACTED]")
	assert.NotContains(t, string(out), "literal")
}

func TestEitherFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.yml")
	assert.NoError(t, os.WriteFile(path, []byte("secret-value"), 0o600))

	var c eitherConf
	assert.NoError(t, yaml.Unmarshal([]byte("foo:\n  file: "+path), &c))
	assert.Equal(t, path, c.Foo.File.Path())
	assert.Equal(t, "secret-value", c.Foo.Value())

	out, err := yaml.Marshal(c)
	assert.NoError(t, err)
	assert.Equal(t, "foo:\n    file: "+path+"\n", string(out))
	assert.NotContains(t, string(out), "secret-value")
}

func TestFmtDoesNotLeak(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.yml")
	assert.NoError(t, os.WriteFile(path, []byte("secret-value"), 0o600))

	var lit, fil eitherConf
	assert.NoError(t, yaml.Unmarshal([]byte("foo: literal"), &lit))
	assert.NotContains(t, fmt.Sprintf("%v %+v", lit, lit.Foo), "literal")

	assert.NoError(t, yaml.Unmarshal([]byte("foo:\n  file: "+path), &fil))
	assert.NotContains(t, fmt.Sprintf("%v %+v", fil, fil.Foo), "secret-value")
}

func TestUnmarshalReplacesState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.yml")
	assert.NoError(t, os.WriteFile(path, []byte("secret-value"), 0o600))

	// Re-unmarshal from file to literal: stale file contents must not survive.
	var c eitherConf
	assert.NoError(t, yaml.Unmarshal([]byte("foo:\n  file: "+path), &c))
	assert.NoError(t, yaml.Unmarshal([]byte("foo: newliteral"), &c))
	assert.Equal(t, "newliteral", c.Foo.Value())
	assert.Equal(t, "", c.Foo.File.Path())
}

func TestZeroValue(t *testing.T) {
	var c eitherConf
	assert.Equal(t, "", c.Foo.Value())
	assert.Equal(t, "", c.Foo.File.Path())

	out, err := yaml.Marshal(c)
	assert.NoError(t, err)
	assert.Equal(t, "foo: '[REDACTED]'\n", string(out))
}

func TestNewLiteralValue(t *testing.T) {
	v := NewLiteralValue("secret")
	assert.Equal(t, "secret", v.Value())

	out, err := v.MarshalYAML()
	assert.NoError(t, err)
	assert.Equal(t, "[REDACTED]", out)
}

func TestNewFileValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.yml")
	assert.NoError(t, os.WriteFile(path, []byte("secret-value"), 0o600))

	v, err := NewFileValue[string](path)
	assert.NoError(t, err)
	assert.Equal(t, path, v.File.Path())
	assert.Equal(t, "secret-value", v.Value(), "contents are read on construction")

	out, err := yaml.Marshal(v)
	assert.NoError(t, err)
	assert.Equal(t, "file: "+path+"\n", string(out))
	assert.NotContains(t, string(out), "secret-value")

	_, err = NewFileValue[string](filepath.Join(t.TempDir(), "nonexistent.yml"))
	assert.Error(t, err)
}

func TestEitherErrors(t *testing.T) {
	var c eitherConf
	assert.Error(t, yaml.Unmarshal([]byte("foo: [a, b]"), &c), "sequence")
	assert.Error(t, yaml.Unmarshal([]byte("foo:\n  other: x"), &c), "missing file key")
	assert.Error(t, yaml.Unmarshal([]byte("foo:\n  file: {a: b}"), &c), "non-scalar path")
}
