package analytics

import (
	"errors"
	"github.com/learning/seller-analytics-platform/internal/platform/httpx"
	"net/http"
	"strconv"
	"time"
)

type HTTPHandler struct{ service *Service }

func NewHTTPHandler(s *Service) *HTTPHandler { return &HTTPHandler{service: s} }
func period(r *http.Request) (time.Time, time.Time, error) {
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)
	var err error
	if v := r.URL.Query().Get("from"); v != "" {
		from, err = time.Parse("2006-01-02", v)
		if err != nil {
			return from, to, err
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		to, err = time.Parse("2006-01-02", v)
		if err != nil {
			return from, to, err
		}
		to = to.Add(24*time.Hour - time.Nanosecond)
	}
	return from, to, nil
}
func (h *HTTPHandler) Summary(w http.ResponseWriter, r *http.Request) {
	from, to, err := period(r)
	if err != nil {
		httpx.Fail(w, 400, "validation_error", "dates must use YYYY-MM-DD")
		return
	}
	v, err := h.service.Summary(r.Context(), r.PathValue("sellerID"), from, to)
	if errors.Is(err, ErrInvalidRange) {
		httpx.Fail(w, 400, "validation_error", "invalid seller or period")
		return
	}
	if err != nil {
		httpx.Fail(w, 500, "internal_error", "cannot load summary")
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *HTTPHandler) Sales(w http.ResponseWriter, r *http.Request) {
	from, to, err := period(r)
	if err != nil {
		httpx.Fail(w, 400, "validation_error", "dates must use YYYY-MM-DD")
		return
	}
	v, err := h.service.Sales(r.Context(), r.PathValue("sellerID"), from, to)
	if errors.Is(err, ErrInvalidRange) {
		httpx.Fail(w, 400, "validation_error", "invalid seller or period")
		return
	}
	if err != nil {
		httpx.Fail(w, 500, "internal_error", "cannot load sales")
		return
	}
	httpx.JSON(w, 200, map[string]any{"items": v})
}
func (h *HTTPHandler) Stocks(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		limit, _ = strconv.Atoi(v)
	}
	cursor := time.Now().UTC().Add(time.Nanosecond)
	if v := r.URL.Query().Get("cursor"); v != "" {
		var err error
		cursor, err = time.Parse(time.RFC3339Nano, v)
		if err != nil {
			httpx.Fail(w, 400, "validation_error", "cursor must be an RFC3339 timestamp")
			return
		}
	}
	page, err := h.service.Stocks(r.Context(), r.PathValue("sellerID"), cursor, limit)
	if errors.Is(err, ErrInvalidRange) {
		httpx.Fail(w, 400, "validation_error", "limit must be between 1 and 200")
		return
	}
	if err != nil {
		httpx.Fail(w, 500, "internal_error", "cannot load stocks")
		return
	}
	httpx.JSON(w, 200, page)
}
