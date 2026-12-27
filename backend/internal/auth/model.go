package auth

import "time"

// Session ánh xạ bảng user_sessions: 1 dòng = 1 lần đăng nhập trên 1 trình duyệt.
type Session struct {
	ID         int64 `gorm:"primaryKey"`
	UserID     int64
	TokenHash  string
	IPAddress  *string
	UserAgent  *string
	CreatedAt  time.Time `gorm:"<-:create"`
	LastSeenAt time.Time
	ExpiresAt  time.Time
	RevokedAt  *time.Time
}

func (Session) TableName() string { return "user_sessions" }

// LoginAttempt ánh xạ bảng login_history (chỉ INSERT).
type LoginAttempt struct {
	ID                int64 `gorm:"primaryKey"`
	UserID            *int64
	UsernameAttempted string
	Success           bool
	FailureReason     *string
	IPAddress         *string
	UserAgent         *string
	CreatedAt         time.Time `gorm:"<-:create"`
}

func (LoginAttempt) TableName() string { return "login_history" }

// Trạng thái yêu cầu đặt lại mật khẩu (enum reset_request_status).
const (
	ResetPending  = "PENDING"
	ResetDone     = "DONE"
	ResetRejected = "REJECTED"
)

// ResetRequest ánh xạ bảng password_reset_requests.
type ResetRequest struct {
	ID          int64 `gorm:"primaryKey"`
	UserID      int64
	RequestNote *string
	Status      string
	HandledBy   *int64
	HandledAt   *time.Time
	HandleNote  *string
	CreatedAt   time.Time `gorm:"<-:create"`
}

func (ResetRequest) TableName() string { return "password_reset_requests" }

// Lý do đăng nhập thất bại (cột login_history.failure_reason).
const (
	FailUnknownUser   = "UNKNOWN_USER"
	FailWrongPassword = "WRONG_PASSWORD"
	FailLocked        = "LOCKED"
	FailPending       = "PENDING"
	FailDisabled      = "DISABLED"
)
