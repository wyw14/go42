package invoice

import "errors"

var ErrInvalid = errors.New("invalid invoicefeed value")

func Validate(e InvoiceRow) error {
	if e.ID == "" {
		return ErrInvalid
	}
	if e.Priority <= 0 {
		return ErrInvalid
	}
	return nil
}
