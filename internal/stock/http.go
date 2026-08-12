package stock

import (
	"errors"
	"github.com/learning/seller-analytics-platform/internal/platform/httpx"
	"net/http"
)

type HTTPHandler struct{ service *Service }

func NewHTTPHandler(s *Service) *HTTPHandler { return &HTTPHandler{service: s} }

type setRequest struct {
	SellerID    string `json:"seller_id"`
	ProductID   string `json:"product_id"`
	WarehouseID string `json:"warehouse_id"`
	Quantity    int64  `json:"quantity"`
}

func (h *HTTPHandler) Set(w http.ResponseWriter, r *http.Request) {
	var req setRequest
	if !httpx.Decode(w, r, &req) {
		return
	}
	result, err := h.service.Set(r.Context(), Stock{SellerID: req.SellerID, ProductID: req.ProductID, WarehouseID: req.WarehouseID, Quantity: req.Quantity})
	if errors.Is(err, ErrInvalidStock) {
		httpx.Fail(w, 400, "validation_error", "valid seller, product, warehouse and quantity are required")
		return
	}
	if err != nil {
		httpx.Fail(w, 500, "internal_error", "cannot update stock")
		return
	}
	httpx.JSON(w, 200, result)
}
