package product

import (
	"log/slog"
	"math"
	"net/http"
	"pos-application/internal/shared"
	"pos-application/internal/shared/response"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	service *Service
	log     *slog.Logger
}

func NewHandler(db *pgxpool.Pool,
	log *slog.Logger,
) *Handler {
	repo := NewRepository(db)
	svc := NewService(repo, log)
	return &Handler{
		service: svc,
		log:     log,
	}
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		shared.WriteJSON(w, http.StatusBadRequest,
			response.NewResponse(response.CodeInvalidRequest, nil))
		return
	}
	if err := req.Validate(); err != nil {
		shared.WriteJSON(w, http.StatusBadRequest,
			response.NewResponse(response.CodeInvalidRequest, err))
		return
	}

	prod, err := h.service.CreateProduct(
		r.Context(),
		req,
	)

	if err != nil {
		shared.WriteJSON(w, http.StatusInternalServerError,
			response.NewResponse(response.CodeInternalError, nil))
		return
	}

	shared.WriteJSON(
		w,
		http.StatusCreated,
		response.NewResponse(response.CodeSuccess, map[string]any{
			"id": prod.ID,
		}),
	)
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	var req UpdateProductRequest
	if err := shared.DecodeJSON(r, &req); err != nil {
		shared.WriteJSON(w, http.StatusBadRequest,
			response.NewResponse(response.CodeInvalidRequest, nil))
		return
	}

	if req.ID == 0 {
		shared.WriteJSON(w, http.StatusBadRequest,
			response.NewResponse(response.CodeInvalidRequest, "id is required"))
		return
	}

	if req.Name == nil && req.Description == nil && req.Price == nil {
		shared.WriteJSON(w, http.StatusBadRequest,
			response.NewResponse(response.CodeInvalidRequest, "no fields to update"))
		return
	}

	err := h.service.UpdateProduct(r.Context(), req)
	if err != nil {
		shared.WriteJSON(w, http.StatusBadRequest,
			response.NewResponse(response.CodeInternalError, err))
		return
	}

	shared.WriteJSON(w, http.StatusOK,
		response.NewResponse(response.CodeSuccess, nil))
}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id == 0 {
		shared.WriteJSON(w, http.StatusBadRequest,
			response.NewResponse(response.CodeInvalidRequest, "invalid id"))
		return
	}

	err = h.service.DeleteProduct(r.Context(), id)
	if err != nil {
		shared.WriteJSON(w, http.StatusBadRequest,
			response.NewResponse(response.CodeInternalError, err))
		return
	}

	shared.WriteJSON(w, http.StatusOK,
		response.NewResponse(response.CodeSuccess, nil))
}

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	req := parseListProductRequest(r)

	products, total, err := h.service.ListProducts(
		r.Context(),
		req.Page,
		req.Limit,
		req.Order,
	)
	if err != nil {
		h.log.Error("list products failed", "err", err)
		shared.WriteJSON(w, http.StatusInternalServerError,
			response.NewResponse(response.CodeInternalError, nil))
		return
	}

	resp := map[string]any{
		"items": products,
		"meta": map[string]any{
			"page":       req.Page,
			"limit":      req.Limit,
			"total":      total,
			"total_page": int(math.Ceil(float64(total) / float64(req.Limit))),
		},
	}

	shared.WriteJSON(w, http.StatusOK,
		response.NewResponse(response.CodeSuccess, resp))
}

func parseListProductRequest(r *http.Request) ListProductRequest {
	q := r.URL.Query()

	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	order := q.Get("order")

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if order == "" {
		order = "asc"
	}

	return ListProductRequest{
		Page:  page,
		Limit: limit,
		Order: order,
	}
}
