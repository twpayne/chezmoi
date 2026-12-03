package cmd

import (
	"github.com/tailscale/hujson"
)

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
