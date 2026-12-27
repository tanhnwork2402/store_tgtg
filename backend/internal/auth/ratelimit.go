package auth

import (
	"sync"
	"time"
)

// RateLimiter giới hạn số lần gọi theo khoá (ví dụ "login:<ip>") trong 1 khoảng thời gian.
// Lưu trong bộ nhớ: đủ dùng vì hệ thống chạy 1 máy, 1 tiến trình.
// Dùng để chống dò mật khẩu / spam đăng ký, bổ sung cho cơ chế khoá tài khoản.
type RateLimiter struct {
	limit  int
	window time.Duration
	now    func() time.Time

	mu      sync.Mutex
	buckets map[string]*bucket
	sweptAt time.Time
}

type bucket struct {
	count   int
	resetAt time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{limit: limit, window: window, now: time.Now, buckets: map[string]*bucket{}}
}

// Allow trả về true nếu còn lượt cho key, đồng thời trừ 1 lượt.
func (l *RateLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweep(now)
	b, ok := l.buckets[key]
	if !ok || now.After(b.resetAt) {
		l.buckets[key] = &bucket{count: 1, resetAt: now.Add(l.window)}
		return true
	}
	if b.count >= l.limit {
		return false
	}
	b.count++
	return true
}

// sweep dọn các khoá đã hết hạn (tối đa 1 lần mỗi window) để map không phình mãi.
func (l *RateLimiter) sweep(now time.Time) {
	if now.Sub(l.sweptAt) < l.window {
		return
	}
	for k, b := range l.buckets {
		if now.After(b.resetAt) {
			delete(l.buckets, k) // xoá phần tử map trong bộ nhớ, không liên quan dữ liệu DB
		}
	}
	l.sweptAt = now
}
