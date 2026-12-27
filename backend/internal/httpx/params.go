package httpx

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"tgtg-sales/internal/apperr"
)

// IDParam đọc tham số {name} trên đường dẫn thành số nguyên dương.
func IDParam(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id <= 0 {
		return 0, apperr.BadRequest("INVALID_ID", "Mã bản ghi không hợp lệ")
	}
	return id, nil
}

// Page: tham số phân trang ?page=1&page_size=20 (page_size tối đa 100).
type Page struct {
	Page int `json:"page"`
	Size int `json:"page_size"`
}

func (p Page) Offset() int { return (p.Page - 1) * p.Size }

func PageParams(r *http.Request) Page {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("page_size"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	return Page{Page: page, Size: size}
}

// Paged: kết quả 1 trang dữ liệu.
type Paged[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}
