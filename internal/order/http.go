package order

import (
	"errors"
	"net/http"

	"github.com/learning/seller-analytics-platform/internal/platform/httpx"
)

type HTTPHandler struct{ service *Service }

func NewHTTPHandler(service *Service) *HTTPHandler { return &HTTPHandler{service: service} }

type createRequest struct {
	SellerID string `json:"seller_id"`
	Items    []Item `json:"items"`
}

func (h *HTTPHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	o, err := h.service.Create(r.Context(), req.SellerID, req.Items)
	if errors.Is(err, ErrInvalidOrder) {
		httpx.Fail(w, 400, "validation_error", "seller_id and valid items are required")
		return
	}
	if err != nil {
		httpx.Fail(w, 500, "internal_error", "cannot create order")
		return
	}
	httpx.JSON(w, 201, o)
}
func (h *HTTPHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	o, err := h.service.Cancel(r.Context(), r.PathValue("orderID"))
	if errors.Is(err, httpx.ErrNotFound) {
		httpx.Fail(w, 404, "not_found", "order not found or already cancelled")
		return
	}
	if err != nil {
		httpx.Fail(w, 500, "internal_error", "cannot cancel order")
		return
	}
	httpx.JSON(w, 200, o)
}
