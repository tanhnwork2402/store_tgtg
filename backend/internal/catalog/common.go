package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
)

type Service struct{ db *gorm.DB }

func NewService(gdb *gorm.DB) *Service { return &Service{db: gdb} }

// resource mô tả 1 loại danh mục cho các thao tác dùng chung (ẩn/hiện, xoá mềm).
type resource struct {
	model    any    // &Location{} ... chỉ để GORM biết tên bảng
	label    string // tên hiển thị trong thông báo lỗi: "địa điểm"
	notFound error
	// canDelete: kiểm tra trước khi xoá mềm (ví dụ còn hàng hoá dùng quy cách này). nil = luôn được.
	canDelete func(ctx context.Context, gdb *gorm.DB, id int64) error
}

func notFound(code, label string) error {
	return apperr.NotFound(code, "Không tìm thấy "+label)
}

// SetActive ẩn (false) / hiện (true) 1 bản ghi. Bản ghi bị ẩn vẫn xem được ở trang quản lý,
// nhưng không hiện trong danh sách chọn khi lập phiếu.
func (s *Service) SetActive(ctx context.Context, actor *auth.Principal, res resource, id int64, active bool) error {
	return db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		r := tx.Model(res.model).Where("id = ? AND NOT is_deleted", id).Update("is_active", active)
		if r.Error != nil {
			return r.Error
		}
		if r.RowsAffected == 0 {
			return res.notFound
		}
		return nil
	})
}

// Delete xoá mềm (vào thùng rác, khôi phục được) kèm lý do.
func (s *Service) Delete(ctx context.Context, actor *auth.Principal, res resource, id int64, reason string) error {
	reason, err := checkReason(reason)
	if err != nil {
		return err
	}
	if res.canDelete != nil {
		if err := res.canDelete(ctx, s.db.WithContext(ctx), id); err != nil {
			return err
		}
	}
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		return db.SoftDelete(tx, res.model, id, actor.User.ID, reason)
	})
	if errors.Is(err, db.ErrNotFoundOrDeleted) {
		return res.notFound
	}
	return err
}

// countWhere đếm bản ghi chưa xoá của bảng thoả điều kiện.
func countWhere(gdb *gorm.DB, table, where string, args ...any) (int64, error) {
	var n int64
	err := gdb.Table(table).Where("NOT is_deleted").Where(where, args...).Count(&n).Error
	return n, err
}

// inUse trả lỗi 409 nếu còn bản ghi khác đang dùng (ví dụ "Còn 3 mặt hàng dùng quy cách này").
func inUse(gdb *gorm.DB, code, msgFormat, table, where string, args ...any) error {
	n, err := countWhere(gdb, table, where, args...)
	if err != nil {
		return err
	}
	if n > 0 {
		return apperr.Conflict(code, fmt.Sprintf(msgFormat, n))
	}
	return nil
}

// exists: bản ghi id còn dùng được (chưa xoá; activeOnly = phải đang hiện).
func exists(gdb *gorm.DB, table string, id int64, activeOnly bool) (bool, error) {
	q := gdb.Table(table).Where("id = ? AND NOT is_deleted", id)
	if activeOnly {
		q = q.Where("is_active")
	}
	var n int64
	err := q.Count(&n).Error
	return n > 0, err
}

// ---------------------------------------------------------------- kiểm tra dữ liệu nhập

// clean bỏ khoảng trắng thừa: "  Mì   tôm " => "Mì tôm".
func clean(s string) string { return strings.Join(strings.Fields(s), " ") }

func checkLen(f apperr.Fields, field, value, label string, max int, required bool) {
	if required && value == "" {
		f[field] = "Vui lòng nhập " + strings.ToLower(label)
		return
	}
	if utf8.RuneCountInString(value) > max {
		f[field] = fmt.Sprintf("%s tối đa %d ký tự", label, max)
	}
}

// checkSortOrder: thứ tự in trên báo cáo, 0..99999 (số nhỏ in trước, trùng thì theo tên).
func checkSortOrder(f apperr.Fields, v int) {
	f.Check(v < 0 || v > 99999, "sort_order", "Thứ tự in từ 0 đến 99999")
}

func checkPhone(f apperr.Fields, phone string) {
	f.Check(phone != "" && !auth.IsPhone(phone), "phone", "Số điện thoại không hợp lệ")
}

func checkReason(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	f := apperr.Fields{}
	f.Check(reason == "", "reason", "Vui lòng nhập lý do")
	f.Check(utf8.RuneCountInString(reason) > 255, "reason", "Lý do tối đa 255 ký tự")
	return reason, f.Err()
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// activeFilter: ?active=1 => chỉ bản ghi đang hiện (dùng cho danh sách chọn khi lập phiếu).
func activeFilter(q *gorm.DB, table string, activeOnly bool) *gorm.DB {
	if activeOnly {
		return q.Where(table + ".is_active")
	}
	return q
}
