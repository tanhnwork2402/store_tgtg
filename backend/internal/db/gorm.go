package db

import (
	"context"
	"errors"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrHardDelete trả về khi code gọi Delete() của GORM. Hệ thống không bao giờ xoá cứng (quy tắc 1):
// dùng SoftDelete, hoặc đặt is_active = false, hoặc đổi status.
var ErrHardDelete = errors.New("không được xoá cứng dữ liệu: hãy dùng db.SoftDelete / is_active / status")

// ErrNotFoundOrDeleted: không tìm thấy bản ghi cần xoá mềm (sai id hoặc đã xoá rồi).
var ErrNotFoundOrDeleted = errors.New("không tìm thấy bản ghi hoặc bản ghi đã bị xoá")

// RegisterCallbacks gắn các callback toàn cục vào GORM.
// Callback = hàm GORM tự gọi ở một bước của câu lệnh; ở đây chặn mọi lệnh Delete()
// TRƯỚC khi SQL được gửi xuống DB. (DB cũng chặn bằng trigger + REVOKE, đây là lớp thứ 3.)
func RegisterCallbacks(gdb *gorm.DB) error {
	return gdb.Callback().Delete().Before("gorm:delete").Register("tgtg:block_hard_delete", func(tx *gorm.DB) {
		_ = tx.AddError(ErrHardDelete)
	})
}

// WithTx chạy fn trong 1 transaction và gắn userID của người thao tác vào phiên DB
// (tương đương SET LOCAL app.user_id) để trigger audit_logs biết ai làm (quy tắc 6).
// userID = 0 nghĩa là hệ thống tự làm (không có người dùng).
//
// fn trả về error => transaction tự ROLLBACK; trả về nil => COMMIT.
func WithTx(ctx context.Context, gdb *gorm.DB, userID int64, fn func(tx *gorm.DB) error) error {
	return gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		uid := ""
		if userID > 0 {
			uid = strconv.FormatInt(userID, 10)
		}
		// SET LOCAL không nhận tham số ($1), nên dùng set_config(..., true):
		// tham số thứ 3 = true nghĩa là chỉ có hiệu lực tới hết transaction này.
		if err := tx.Exec(`SELECT set_config('app.user_id', ?, true)`, uid).Error; err != nil {
			return err
		}
		return fn(tx)
	})
}

// NotDeleted là scope dùng chung: lọc bỏ bản ghi đã xoá mềm. Mọi truy vấn danh sách phải dùng:
//
//	db.Scopes(db.NotDeleted).Find(&items)
//
// Dùng clause.CurrentTable để khi JOIN nhiều bảng vẫn lọc đúng cột của bảng chính.
func NotDeleted(tx *gorm.DB) *gorm.DB {
	return tx.Where(clause.Eq{
		Column: clause.Column{Table: clause.CurrentTable, Name: "is_deleted"},
		Value:  false,
	})
}

// SoftDelete đánh dấu xoá mềm 1 bản ghi (is_deleted = true + ai/lúc nào/lý do).
// model chỉ để GORM biết tên bảng, ví dụ &user.User{}.
// Dùng map thay cho struct vì Updates(struct) của GORM BỎ QUA giá trị rỗng (false, 0, "").
func SoftDelete(tx *gorm.DB, model any, id, byUserID int64, reason string) error {
	res := tx.Model(model).
		Where("id = ? AND is_deleted = ?", id, false).
		Updates(map[string]any{
			"is_deleted":    true,
			"deleted_at":    time.Now(),
			"deleted_by":    nullableID(byUserID),
			"delete_reason": reason,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFoundOrDeleted
	}
	return nil
}

// Restore khôi phục bản ghi đã xoá mềm (từ thùng rác).
func Restore(tx *gorm.DB, model any, id int64) error {
	return restore(tx.Model(model), id)
}

// RestoreTable giống Restore nhưng chỉ định bảng bằng tên (dùng cho thùng rác chung nhiều bảng).
func RestoreTable(tx *gorm.DB, table string, id int64) error {
	return restore(tx.Table(table), id)
}

func restore(q *gorm.DB, id int64) error {
	res := q.
		Where("id = ? AND is_deleted = ?", id, true).
		Updates(map[string]any{
			"is_deleted":    false,
			"deleted_at":    nil,
			"deleted_by":    nil,
			"delete_reason": nil,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func nullableID(id int64) any {
	if id <= 0 {
		return nil
	}
	return id
}
