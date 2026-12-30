// Package audit ghi sự kiện nghiệp vụ vào audit_logs (đăng nhập, đăng xuất, đổi mật khẩu, xuất file, in...).
// Thay đổi dữ liệu bảng (INSERT/UPDATE) đã được trigger audit_row_change tự ghi, không cần gọi ở đây.
package audit

import (
	"gorm.io/gorm"
)

// Mã hành động (cột audit_logs.action).
const (
	ActionLogin          = "LOGIN"
	ActionLogout         = "LOGOUT"
	ActionChangePassword = "CHANGE_PASSWORD"

	// Quản lý người dùng (giai đoạn 3)
	ActionApproveUser   = "APPROVE_USER"
	ActionRejectUser    = "REJECT_USER"
	ActionLockUser      = "LOCK_USER"
	ActionUnlockUser    = "UNLOCK_USER"
	ActionResetPassword = "RESET_PASSWORD"
	ActionDeleteUser    = "DELETE_USER"

	ActionPrint  = "PRINT"  // in phiếu
	ActionExport = "EXPORT" // xuất báo cáo / phiếu ra PDF, Excel

	ActionRestore = "RESTORE" // khôi phục bản ghi từ thùng rác (giai đoạn 7)
)

type Entry struct {
	UserID      int64 // 0 = không xác định
	Username    string
	Action      string
	EntityType  string
	EntityID    int64
	Description string
	IP          string
	UserAgent   string
}

// Log ghi 1 dòng nhật ký. Truyền tx để nhật ký nằm cùng transaction với thao tác:
// thao tác lỗi => rollback => không có dòng nhật ký "ma".
func Log(tx *gorm.DB, e Entry) error {
	return tx.Exec(`INSERT INTO audit_logs
		(user_id, username, action, entity_type, entity_id, description, ip_address, user_agent)
		VALUES (NULLIF(?::bigint, 0), NULLIF(?, ''), ?, NULLIF(?, ''), NULLIF(?::bigint, 0), NULLIF(?, ''), NULLIF(?, '')::inet, NULLIF(?, ''))`,
		e.UserID, e.Username, e.Action, e.EntityType, e.EntityID,
		Truncate(e.Description, 500), e.IP, Truncate(e.UserAgent, 500)).Error
}

// Truncate cắt chuỗi tối đa n ký tự (tính theo ký tự Unicode, không cắt đôi chữ có dấu).
func Truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
