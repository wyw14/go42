package main

import (
	"context"
	"example.com/go42/importer"
	"example.com/go42/invoice"
	"fmt"
	"time"
)

func main() {
	v := invoice.InvoiceRow{ID: "demo", State: "new", UpdatedAt: time.Now()}
	err := importer.Process(context.Background(), []invoice.InvoiceRow{v}, func(got invoice.InvoiceRow) error { fmt.Println(got.ID); return nil })
	if err != nil {
		panic(err)
	}
}
