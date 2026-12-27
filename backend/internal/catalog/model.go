// Package catalog: các danh mục dùng khi lập phiếu (giai đoạn 4): địa điểm, nhà cung cấp, loại hàng,
// quy cách đơn vị, hàng hoá + lịch sử giá, quan hệ với người TGTG.
// Mỗi danh mục 1 file (location.go, supplier.go...); phần dùng chung (ẩn/hiện, xoá mềm) ở common.go.
package catalog

import "time"

// Meta: các cột chung của mọi bảng danh mục. Nhúng (embed) vào struct => GORM và JSON coi như cột của struct đó.
type Meta struct {
	IsActive     bool       `json:"is_active"`
	CreatedAt    time.Time  `gorm:"<-:create" json:"created_at"`
	CreatedBy    *int64     `gorm:"<-:create" json:"-"`
	UpdatedAt    time.Time  `json:"updated_at"`
	UpdatedBy    *int64     `json:"-"`
	IsDeleted    bool       `json:"-"`
	DeletedAt    *time.Time `json:"-"`
	DeletedBy    *int64     `json:"-"`
	DeleteReason *string    `json:"-"`
}

// Loại địa điểm (enum location_type).
const (
	LocationCenter = "CENTER"
	LocationBranch = "BRANCH"
)

type Location struct {
	ID       int64   `gorm:"primaryKey" json:"id"`
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	ParentID *int64  `json:"parent_id"`
	Address  *string `json:"address"`
	Phone    *string `json:"phone"`
	Meta
}

func (Location) TableName() string { return "locations" }

type Supplier struct {
	ID        int64   `gorm:"primaryKey" json:"id"`
	Code      *string `json:"code"`
	Name      string  `json:"name"`
	Address   *string `json:"address"`
	Phone     *string `json:"phone"`
	Note      *string `json:"note"`
	SortOrder int     `json:"sort_order"` // thứ tự in trên báo cáo
	Meta
	ProductCount int `gorm:"-:migration;->" json:"product_count"` // chỉ đọc: số hàng lấy nơi này làm nơi mua mặc định
}

func (Supplier) TableName() string { return "suppliers" }

// Loại phiếu (enum order_type).
const (
	OrderGeneral    = "GENERAL"
	OrderCookedFood = "COOKED_FOOD"
)

// SystemCategoryCodes: 4 nhóm hàng seed sẵn (trigger DB chặn xoá / ẩn / chuyển nhóm).
var SystemCategoryCodes = []string{"TONG_HOP", "SINH_HOAT", "THUC_PHAM", "THUC_PHAM_CHIN"}

type Category struct {
	ID        int64  `gorm:"primaryKey" json:"id"`
	ParentID  *int64 `json:"parent_id"`
	Code      string `gorm:"<-:create" json:"code"`
	Name      string `json:"name"`
	OrderType string `json:"order_type"`
	SortOrder int    `json:"sort_order"`
	Meta
	ProductCount int  `gorm:"-:migration;->" json:"product_count"`
	IsSystem     bool `gorm:"-" json:"is_system"`
	IsLeaf       bool `gorm:"-" json:"is_leaf"` // chỉ nhóm lá mới gắn được hàng hoá
}

func (Category) TableName() string { return "product_categories" }

type Unit struct {
	ID             int64   `gorm:"primaryKey" json:"id"`
	SmallUnit      string  `json:"small_unit"`
	LargeUnit      *string `json:"large_unit"`
	ConversionRate int     `json:"conversion_rate"`
	DisplayName    string  `json:"display_name"`
	Meta
	ProductCount int `gorm:"-:migration;->" json:"product_count"`
}

func (Unit) TableName() string { return "units" }

type Product struct {
	ID                int64   `gorm:"primaryKey" json:"id"`
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	CategoryID        int64   `json:"category_id"`
	UnitID            int64   `json:"unit_id"`
	UnitPrice         int64   `json:"unit_price"` // đồng, theo ĐƠN VỊ NHỎ
	DefaultSupplierID *int64  `json:"default_supplier_id"`
	Description       *string `json:"description"`
	SortOrder         int     `json:"sort_order"` // thứ tự in trên báo cáo, bảng giá
	Meta
}

func (Product) TableName() string { return "products" }

// ProductItem: hàng hoá kèm tên loại hàng, quy cách, nơi mua (cho danh sách và màn hình lập phiếu).
type ProductItem struct {
	Product
	CategoryName   string  `json:"category_name"`
	OrderType      string  `json:"order_type"`
	UnitName       string  `json:"unit_name"`
	SmallUnit      string  `json:"small_unit"`
	LargeUnit      *string `json:"large_unit"`
	ConversionRate int     `json:"conversion_rate"`
	SupplierName   *string `json:"supplier_name"`
}

type PriceChange struct {
	ID            int64     `json:"id"`
	OldPrice      *int64    `json:"old_price"`
	NewPrice      int64     `json:"new_price"`
	Reason        *string   `json:"reason"`
	ChangedAt     time.Time `json:"changed_at"`
	ChangedByName *string   `json:"changed_by_name"`
}

type Relationship struct {
	ID        int64  `gorm:"primaryKey" json:"id"`
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
	Meta
}

func (Relationship) TableName() string { return "relationship_types" }
