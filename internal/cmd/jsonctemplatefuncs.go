package cmd

import (
	"encoding/json"

	"github.com/tailscale/hujson"
)

// A jsonPatchOperation is a JSON Patch operation as defined in RFC 6902.
type jsonPatchOperation struct {
	Op    string `json:"op,omitempty"`
	Path  string `json:"path,omitempty"`
	Value any    `json:"value,omitempty"`
}

func (c *Config) formatJsoncTemplateFunc(value hujson.Value) string {
	value.Format()
	return value.String()
}

func (c *Config) parseJsoncTemplateFunc(s string) hujson.Value {
	return mustValue(hujson.Parse([]byte(s)))
}

func (c *Config) patchJsoncTemplateFunc(patch string, value hujson.Value) hujson.Value {
	clonedValue := value.Clone()
	must(clonedValue.Patch([]byte(patch)))
	return clonedValue
}

func (c *Config) addValueAtPathJsoncTemplateFunc(path string, addValue any, value hujson.Value) hujson.Value {
	return mustValue(patchJsonc(value, &jsonPatchOperation{
		Op:    "add",
		Path:  path,
		Value: addValue,
	}))
}

func (c *Config) removeValueAtPathJsoncTemplateFunc(path string, value hujson.Value) hujson.Value {
	return mustValue(patchJsonc(value, &jsonPatchOperation{
		Op:   "remove",
		Path: path,
	}))
}

func (c *Config) replaceValueAtPathJsoncTemplateFunc(path string, replaceValue any, value hujson.Value) hujson.Value {
	return mustValue(patchJsonc(value, &jsonPatchOperation{
		Op:    "replace",
		Path:  path,
		Value: replaceValue,
	}))
}

func patchJsonc(value hujson.Value, operations ...*jsonPatchOperation) (hujson.Value, error) {
	patch, err := json.Marshal(operations)
	if err != nil {
		return hujson.Value{}, err
	}
	clonedValue := value.Clone()
	must(clonedValue.Patch(patch))
	return clonedValue, nil
}
