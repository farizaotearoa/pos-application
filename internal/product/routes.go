package product

import "net/http"

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /products", h.CreateProduct)
	mux.HandleFunc("PUT /products", h.UpdateProduct)
	mux.HandleFunc("DELETE /products", h.DeleteProduct)
	mux.HandleFunc("GET /products", h.ListProducts)

	return mux
}
