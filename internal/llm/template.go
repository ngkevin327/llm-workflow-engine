package llm

import (
	"bytes"
	"fmt"
	"text/template"
)

// Render executes a named prompt template with data variables.
func Render(name, body string, data map[string]string) (string, error) {
	tpl, err := template.New(name).Parse(body)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}
	return buf.String(), nil
}
