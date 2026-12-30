package system

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/httpx"
)

// vnZone: múi giờ Việt Nam (UTC+7, không đổi giờ mùa hè). Lọc "từ ngày / đến ngày" tính theo giờ VN.
var vnZone = time.FixedZone("ICT", 7*3600)

// AuditFilter: bộ lọc nhật ký. Chuỗi rỗng / 0 = không lọc.
type AuditFilter struct {
	From, To   string // YYYY-MM-DD theo giờ VN
	UserID     int64
	Action     string
	EntityType string
	EntityID   int64
	Query      string // tìm trong mô tả, tên đăng nhập, tên bản ghi
	Page       httpx.Page
}

// AuditItem: 1 dòng nhật ký trong danh sách (không kèm dữ liệu cũ/mới cho nhẹ).
type AuditItem struct {
	ID          int64     `json:"id"`
	OccurredAt  time.Time `json:"occurred_at"`
	UserID      *int64    `json:"user_id"`
	Username    *string   `json:"username"`
	FullName    *string   `json:"full_name"`
	Action      string    `json:"action"`
	EntityType  *string   `json:"entity_type"`
	EntityID    *int64    `json:"entity_id"`
	EntityLabel *string   `json:"entity_label"`
	// TrashState: "deleted" = dòng này là thao tác xoá mềm (vào thùng rác), "restored" = khôi phục; null = khác.
	TrashState    *string  `json:"trash_state"`
	ChangedFields []string `json:"changed_fields" gorm:"serializer:json"`
	Description   *string  `json:"description"`
	IPAddress     *string  `json:"ip_address"`
}

// AuditDetail: chi tiết 1 dòng, kèm dữ liệu trước / sau khi thay đổi.
type AuditDetail struct {
	AuditItem
	UserAgent *string         `json:"user_agent"`
	OldData   json.RawMessage `json:"old_data"`
	NewData   json.RawMessage `json:"new_data"`
}

// entityLabelSQL: tên dễ đọc của bản ghi bị tác động, lấy từ dữ liệu mới (hoặc cũ) trong nhật ký.
const entityLabelSQL = `COALESCE(
	a.new_data->>'order_no', a.new_data->>'username', a.new_data->>'name', a.new_data->>'display_name',
	a.new_data->>'full_name', a.new_data->>'key', a.new_data->>'code', a.old_data->>'name')`

// changed_fields là text[]: chuyển sang JSON để GORM đọc thẳng vào []string.
const auditSelect = `a.id, a.occurred_at, a.user_id, a.username, u.full_name, a.action, a.entity_type, a.entity_id,
	` + entityLabelSQL + ` AS entity_label,
	CASE WHEN a.action = 'UPDATE' AND 'is_deleted' = ANY(a.changed_fields)
		THEN CASE WHEN (a.new_data->>'is_deleted')::boolean THEN 'deleted' ELSE 'restored' END END AS trash_state,
	COALESCE(to_json(a.changed_fields), '[]'::json) AS changed_fields,
	a.description, host(a.ip_address) AS ip_address`

var errBadDate = errors.New("bad date")

// dayStart đổi "YYYY-MM-DD" thành 0 giờ ngày đó theo giờ VN.
func dayStart(s string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01-02", s, vnZone)
	if err != nil {
		return time.Time{}, errBadDate
	}
	return t, nil
}

func (s *Service) auditQuery(ctx context.Context, f AuditFilter) (*gorm.DB, error) {
	q := s.db.WithContext(ctx).Table("audit_logs a").Joins("LEFT JOIN users u ON u.id = a.user_id")
	fields := apperr.Fields{}
	if f.From != "" {
		t, err := dayStart(f.From)
		fields.Check(err != nil, "from", "Ngày không hợp lệ")
		q = q.Where("a.occurred_at >= ?", t)
	}
	if f.To != "" {
		t, err := dayStart(f.To)
		fields.Check(err != nil, "to", "Ngày không hợp lệ")
		q = q.Where("a.occurred_at < ?", t.AddDate(0, 0, 1))
	}
	if err := fields.Err(); err != nil {
		return nil, err
	}
	if f.UserID > 0 {
		q = q.Where("a.user_id = ?", f.UserID)
	}
	if f.Action != "" {
		q = q.Where("a.action = ?", f.Action)
	}
	if f.EntityType != "" {
		q = q.Where("a.entity_type = ?", f.EntityType)
	}
	if f.EntityID > 0 {
		q = q.Where("a.entity_id = ?", f.EntityID)
	}
	if t := strings.TrimSpace(f.Query); t != "" {
		// Tìm không dấu, không phân biệt hoa thường. Ký tự % _ trong chuỗi tìm được thoát để không thành ký tự đại diện.
		like := "%" + escapeLike(t) + "%"
		q = q.Where(`immutable_unaccent(lower(COALESCE(a.description, '') || ' ' || COALESCE(a.username, '') || ' ' || COALESCE(`+entityLabelSQL+`, '')))
			LIKE immutable_unaccent(lower(?))`, like)
	}
	return q, nil
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// AuditLogs: danh sách nhật ký, mới nhất trước.
func (s *Service) AuditLogs(ctx context.Context, f AuditFilter) (*httpx.Paged[AuditItem], error) {
	q, err := s.auditQuery(ctx, f)
	if err != nil {
		return nil, err
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}
	items := []AuditItem{}
	err = q.Select(auditSelect).Order("a.occurred_at DESC, a.id DESC").
		Offset(f.Page.Offset()).Limit(f.Page.Size).Scan(&items).Error
	return &httpx.Paged[AuditItem]{Items: items, Total: total, Page: f.Page.Page, PageSize: f.Page.Size}, err
}

// AuditLog: chi tiết 1 dòng nhật ký.
func (s *Service) AuditLog(ctx context.Context, id int64) (*AuditDetail, error) {
	var out AuditDetail
	res := s.db.WithContext(ctx).Table("audit_logs a").Joins("LEFT JOIN users u ON u.id = a.user_id").
		Select(auditSelect+", a.user_agent, a.old_data, a.new_data").Where("a.id = ?", id).Scan(&out)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, apperr.NotFound("AUDIT_NOT_FOUND", "Không tìm thấy dòng nhật ký")
	}
	return &out, nil
}

// AuditOptions: các giá trị có trong nhật ký để làm ô chọn bộ lọc (hành động, loại bản ghi).
type AuditOptions struct {
	Actions     []string `json:"actions"`
	EntityTypes []string `json:"entity_types"`
}

func (s *Service) AuditOptions(ctx context.Context) (*AuditOptions, error) {
	out := &AuditOptions{Actions: []string{}, EntityTypes: []string{}}
	g := s.db.WithContext(ctx)
	if err := g.Raw(`SELECT DISTINCT action FROM audit_logs ORDER BY 1`).Scan(&out.Actions).Error; err != nil {
		return nil, err
	}
	err := g.Raw(`SELECT DISTINCT entity_type FROM audit_logs WHERE entity_type IS NOT NULL ORDER BY 1`).Scan(&out.EntityTypes).Error
	return out, err
}
