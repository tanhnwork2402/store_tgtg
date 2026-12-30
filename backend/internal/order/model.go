// Package order: phiếu bán hàng (giai đoạn 5) - phiếu hàng tổng hợp (TH) và phiếu thực phẩm nấu chín (TPC).
package order

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

const (
	TypeGeneral    = "GENERAL"     // hàng tổng hợp
	TypeCookedFood = "COOKED_FOOD" // thực phẩm nấu chín

	StatusCompleted = "COMPLETED"
	StatusCancelled = "CANCELLED"

	RevCreate = "CREATE"
	RevUpdate = "UPDATE"
	RevCancel = "CANCEL"
)

// Date: ngày không có giờ (cột kiểu date). JSON dạng "2026-12-10".
// Tự viết Scan/Value để GORM đọc/ghi được (Scanner/Valuer là 2 interface của database/sql).
type Date struct{ time.Time }

const dateLayout = "2006-01-02"

func ParseDate(s string) (Date, error) {
	t, err := time.ParseInLocation(dateLayout, s, time.UTC)
	return Date{t}, err
}

func (d Date) String() string { return d.Format(dateLayout) }

func (d Date) MarshalJSON() ([]byte, error) { return json.Marshal(d.String()) }

func (d *Date) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, err := ParseDate(s)
	*d = v
	return err
}

func (d *Date) Scan(v any) error {
	switch t := v.(type) {
	case time.Time:
		d.Time = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	case string:
		p, err := ParseDate(t)
		*d = p
		return err
	case []byte:
		p, err := ParseDate(string(t))
		*d = p
		return err
	default:
		return fmt.Errorf("order.Date: không đọc được %T", v)
	}
	return nil
}

func (d Date) Value() (driver.Value, error) { return d.String(), nil }

// Order: đầu phiếu (bảng orders).
type Order struct {
	ID            int64      `gorm:"primaryKey" json:"id"`
	OrderNo       string     `json:"order_no"`
	OrderType     string     `json:"order_type"`
	LocationID    int64      `json:"location_id"`
	OrderDate     Date       `json:"order_date"`
	Status        string     `json:"status"`
	TotalQuantity int        `json:"total_quantity"`
	TotalAmount   int64      `json:"total_amount"`
	Note          *string    `json:"note"`
	EditableUntil time.Time  `json:"editable_until"`
	Version       int        `json:"version"`
	CancelledAt   *time.Time `json:"cancelled_at"`
	CancelledBy   *int64     `json:"cancelled_by"`
	CancelReason  *string    `json:"cancel_reason"`
	PrintedCount  int        `json:"printed_count"`
	CreatedAt     time.Time  `json:"created_at"`
	CreatedBy     int64      `json:"created_by"`
	UpdatedAt     time.Time  `json:"updated_at"`
	UpdatedBy     *int64     `json:"updated_by"`
}

func (Order) TableName() string { return "orders" }

// Sender: người gửi (bảng order_senders, 1-1 với orders).
type Sender struct {
	OrderID            int64   `gorm:"primaryKey" json:"-"`
	FullName           string  `json:"full_name"`
	BirthDate          *Date   `json:"birth_date"`
	BirthYear          *int    `json:"birth_year"`
	Gender             *string `json:"gender"`
	IDDocType          *string `gorm:"column:id_doc_type" json:"id_doc_type"`
	IDNumber           *string `gorm:"column:id_number" json:"id_number"`
	IDIssueDate        *Date   `gorm:"column:id_issue_date" json:"id_issue_date"`
	IDIssueYear        *int    `gorm:"column:id_issue_year" json:"id_issue_year"`
	IDIssuePlace       *string `gorm:"column:id_issue_place" json:"id_issue_place"`
	PermanentAddress   *string `json:"permanent_address"`
	RelationshipTypeID *int64  `json:"relationship_type_id"`
	RelationshipText   string  `json:"relationship_text"`
}

func (Sender) TableName() string { return "order_senders" }

// Detainee: người nhận = người TGTG (bảng order_detainees, 1-1 với orders).
type Detainee struct {
	OrderID          int64   `gorm:"primaryKey" json:"-"`
	FullName         string  `json:"full_name"`
	Alias            *string `json:"alias"`
	BirthDate        *Date   `json:"birth_date"`
	BirthYear        *int    `json:"birth_year"`
	Gender           *string `json:"gender"`
	PermanentAddress *string `json:"permanent_address"`
	Offense          *string `json:"offense"`
	DetentionNo      *string `json:"detention_no"`
	CellNo           *string `json:"cell_no"`
	Zone             *string `json:"zone"`
}

func (Detainee) TableName() string { return "order_detainees" }

// Item: dòng hàng, lưu BẢN CHỤP tên, đơn vị, đơn giá, nhóm hàng, nơi mua tại lúc bán (quy tắc 4).
type Item struct {
	ID             int64   `gorm:"primaryKey" json:"id"`
	OrderID        int64   `json:"-"`
	LineNo         int     `json:"line_no"`
	ProductID      int64   `json:"product_id"`
	CategoryID     int64   `json:"category_id"`
	ProductName    string  `json:"product_name"`
	SmallUnitName  string  `json:"small_unit_name"`
	LargeUnitName  *string `json:"large_unit_name"`
	ConversionRate int     `json:"conversion_rate"`
	Quantity       int     `json:"quantity"` // theo đơn vị nhỏ
	UnitPrice      int64   `json:"unit_price"`
	// Thành tiền: cột GENERATED trong DB (quantity * unit_price) => GORM chỉ đọc, không ghi.
	LineAmount   int64      `gorm:"->" json:"line_amount"`
	SupplierID   *int64     `json:"supplier_id"`
	SupplierName *string    `json:"supplier_name"`
	CreatedBy    *int64     `json:"-"`
	IsDeleted    bool       `json:"-"`
	DeletedAt    *time.Time `json:"-"`
	DeletedBy    *int64     `json:"-"`

	CategoryName string `gorm:"-:migration;->" json:"category_name"`
}

func (Item) TableName() string { return "order_items" }

// Detail: phiếu đầy đủ (trả về API, in phiếu, lưu bản chụp vào order_revisions).
type Detail struct {
	Order           `gorm:"embedded"`
	LocationCode    string `json:"location_code"`
	LocationName    string `json:"location_name"`
	CreatedByName   string `json:"created_by_name"`
	UpdatedByName   string `json:"updated_by_name"`
	CancelledByName string `json:"cancelled_by_name"`

	Editable bool      `gorm:"-" json:"editable"` // còn trong hạn sửa và chưa huỷ
	Sender   *Sender   `gorm:"-" json:"sender"`
	Detainee *Detainee `gorm:"-" json:"detainee"`
	Items    []Item    `gorm:"-" json:"items"`
}

// ListItem: 1 dòng trong danh sách phiếu.
type ListItem struct {
	ID               int64     `json:"id"`
	OrderNo          string    `json:"order_no"`
	OrderType        string    `json:"order_type"`
	OrderDate        Date      `json:"order_date"`
	Status           string    `json:"status"`
	TotalQuantity    int       `json:"total_quantity"`
	TotalAmount      int64     `json:"total_amount"`
	LocationID       int64     `json:"location_id"`
	LocationCode     string    `json:"location_code"`
	LocationName     string    `json:"location_name"`
	SenderName       string    `json:"sender_name"`
	RelationshipText string    `json:"relationship_text"`
	DetaineeName     string    `json:"detainee_name"`
	DetentionNo      *string   `json:"detention_no"`
	ItemCount        int       `json:"item_count"`
	PrintedCount     int       `json:"printed_count"`
	EditableUntil    time.Time `json:"editable_until"`
	CreatedAt        time.Time `json:"created_at"`
	CreatedBy        int64     `json:"created_by"`
	CreatedByName    string    `json:"created_by_name"`
	Editable         bool      `gorm:"-" json:"editable"`
}

// Revision: 1 phiên bản phiếu (lần tạo / sửa / huỷ).
type Revision struct {
	ID            int64     `json:"id"`
	RevisionNo    int       `json:"revision_no"`
	Action        string    `json:"action"`
	Reason        *string   `json:"reason"`
	ChangedAt     time.Time `json:"changed_at"`
	ChangedBy     int64     `json:"changed_by"`
	ChangedByName string    `json:"changed_by_name"`
	Snapshot      RawJSON   `json:"snapshot"`
}

// RawJSON: chuỗi JSON đọc từ DB (snapshot::text), trả ra API nguyên dạng JSON.
type RawJSON string

func (j RawJSON) MarshalJSON() ([]byte, error) {
	if j == "" {
		return []byte("null"), nil
	}
	return []byte(j), nil
}
