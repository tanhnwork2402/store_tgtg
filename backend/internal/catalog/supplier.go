package catalog

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
)

var ErrSupplierNotFound = notFound("SUPPLIER_NOT_FOUND", "nhà cung cấp")

var supplierRes = resource{
	model: &Supplier{}, label: "nhà cung cấp", notFound: ErrSupplierNotFound,
	canDelete: func(ctx context.Context, gdb *gorm.DB, id int64) error {
		return inUse(gdb, "SUPPLIER_IN_USE", "Nhà cung cấp đang là nơi mua mặc định của %d mặt hàng, hãy đổi nơi mua của các mặt hàng đó trước",
			"products", "default_supplier_id = ?", id)
	},
}

func (s *Service) Suppliers(ctx context.Context, activeOnly bool) ([]Supplier, error) {
	out := []Supplier{}
	q := s.db.WithContext(ctx).Table("suppliers").Where("NOT suppliers.is_deleted").
		Select(`suppliers.*, (SELECT count(*) FROM products p WHERE p.default_supplier_id = suppliers.id AND NOT p.is_deleted) AS product_count`)
	return out, activeFilter(q, "suppliers", activeOnly).Order("suppliers.sort_order, suppliers.name").Find(&out).Error
}

type SupplierInput struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Address   string `json:"address"`
	Phone     string `json:"phone"`
	Note      string `json:"note"`
	SortOrder int    `json:"sort_order"`
}

func (in *SupplierInput) check() error {
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	in.Name, in.Address, in.Phone, in.Note = clean(in.Name), clean(in.Address), strings.TrimSpace(in.Phone), strings.TrimSpace(in.Note)
	f := apperr.Fields{}
	checkLen(f, "code", in.Code, "Mã", 20, false)
	checkLen(f, "name", in.Name, "Tên cửa hàng", 200, true)
	checkLen(f, "address", in.Address, "Địa chỉ", 255, true)
	checkLen(f, "note", in.Note, "Ghi chú", 1000, false)
	checkSortOrder(f, in.SortOrder)
	if in.Phone == "" {
		f["phone"] = "Vui lòng nhập số điện thoại"
	} else {
		checkPhone(f, in.Phone)
	}
	return f.Err()
}

var errSupplierCode = apperr.Conflict("SUPPLIER_CODE_TAKEN", "Mã nhà cung cấp đã tồn tại (kể cả nhà cung cấp đã xoá)")

func (s *Service) CreateSupplier(ctx context.Context, actor *auth.Principal, in SupplierInput) (*Supplier, error) {
	if err := in.check(); err != nil {
		return nil, err
	}
	v := Supplier{Code: strPtr(in.Code), Name: in.Name, Address: strPtr(in.Address), Phone: strPtr(in.Phone),
		Note: strPtr(in.Note), SortOrder: in.SortOrder, Meta: Meta{IsActive: true, CreatedBy: &actor.User.ID}}
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error { return tx.Create(&v).Error })
	if isUnique(err) {
		return nil, errSupplierCode
	}
	return &v, err
}

func (s *Service) UpdateSupplier(ctx context.Context, actor *auth.Principal, id int64, in SupplierInput) (*Supplier, error) {
	if err := in.check(); err != nil {
		return nil, err
	}
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		r := tx.Model(&Supplier{}).Where("id = ? AND NOT is_deleted", id).Updates(map[string]any{
			"code": strPtr(in.Code), "name": in.Name, "address": strPtr(in.Address), "phone": strPtr(in.Phone), "note": strPtr(in.Note),
			"sort_order": in.SortOrder,
		})
		if r.Error == nil && r.RowsAffected == 0 {
			return ErrSupplierNotFound
		}
		return r.Error
	})
	if isUnique(err) {
		return nil, errSupplierCode
	}
	if err != nil {
		return nil, err
	}
	var v Supplier
	return &v, s.db.WithContext(ctx).Take(&v, id).Error
}
