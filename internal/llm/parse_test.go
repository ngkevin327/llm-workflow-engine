package llm

import (
	"strings"
	"testing"
)

func TestDecodeJSONLimited_rejectsOversized(t *testing.T) {
	big := `{"k":"` + strings.Repeat("x", maxJSONDecodeBytes) + `"}`
	var out map[string]string
	err := DecodeJSONLimited(strings.NewReader(big), &out)
	if err == nil {
		t.Fatal("expected size error")
	}
}

func TestDecodeJSONLimited_acceptsSmall(t *testing.T) {
	var out map[string]string
	if err := DecodeJSONLimited(strings.NewReader(`{"ok":"1"}`), &out); err != nil {
		t.Fatal(err)
	}
}
