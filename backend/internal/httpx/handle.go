package httpx

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// NoBody: dùng làm kiểu body cho Handle khi request không có body JSON.
type NoBody struct{}

// Handle gom phần lặp lại của handler: đọc {id} trên URL (nếu route có), đọc body JSON vào B
// (B = NoBody: không đọc), gọi fn, trả JSON với mã status (fn trả nil => 204 No Content).
//
// [B any] là generic (tham số kiểu): 1 hàm dùng chung cho nhiều kiểu body khác nhau.
func Handle[B any](status int, fn func(r *http.Request, id int64, body *B) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id int64
		if chi.URLParam(r, "id") != "" {
			var err error
			if id, err = IDParam(r, "id"); err != nil {
				Error(w, r, err)
				return
			}
		}
		body := new(B)
		if _, noBody := any(body).(*NoBody); !noBody {
			if err := Decode(w, r, body); err != nil {
				Error(w, r, err)
				return
			}
		}
		out, err := fn(r, id, body)
		if err != nil {
			Error(w, r, err)
			return
		}
		if out == nil {
			NoContent(w)
			return
		}
		JSON(w, status, out)
	}
}
