package importer

import (
	"context"
	"example.com/go42/invoice"
)

func Process(ctx context.Context, values []invoice.InvoiceRow, deliver func(invoice.InvoiceRow) error) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if _, ok := seen[value.ID]; ok {
			continue
		}
		seen[value.ID] = struct{}{}
		if err := invoice.Validate(value); err != nil {
			return err
		}
		if err := deliver(value.Clone()); err != nil {
			return err
		}
	}
	return nil
}
