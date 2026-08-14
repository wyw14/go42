package importer

import (
	"example.com/go42/invoice"
	"fmt"
)

var transitions = map[string]map[string]bool{
	"new":    {"ready": true},
	"ready":  {"done": true, "failed": true},
	"failed": {"ready": true},
}

func Transition(e *invoice.InvoiceRow, next string) error {
	if !transitions[e.State][next] {
		return fmt.Errorf("transition %s to %s: %w", e.State, next, invoice.ErrInvalid)
	}
	e.State = next
	return nil
}

func ResolveEnabled(explicit *bool, fallback bool) bool {
	if explicit != nil {
		return *explicit
	}
	return fallback
}
