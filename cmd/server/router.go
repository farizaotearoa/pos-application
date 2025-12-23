package main

import (
	"net/http"
	"pos-application/internal/invoice"
	"pos-application/internal/product"
)

func NewRouter(
	invoiceHandler *invoice.Handler,
	productHandler *product.Handler,
) http.Handler {
	root := http.NewServeMux()

	//root.Handle("/", invoiceHandler.Routes())
	root.Handle("/", productHandler.Routes())

	return root
}
