package catalog

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
)

var (
	ErrUnitNotFound = notFound("UNIT_NOT_FOUND", "quy cách đơn vị")
	errUnitDup      = apperr.Conflict("UNIT_DUPLICATE", "Quy cách này đã có trong danh mục")
)

var unitRes = resource{
	model: &Unit{}, label: "quy cách đơn vị", notFound: ErrUnitNotFound,
	canDelete: func(ctx context.Context, gdb *gorm.DB, id int64) error {
		return inUse(gdb, "UNIT_IN_USE", "Còn %d mặt hàng dùng quy cách này", "products", "unit_id = ?", id)
	},
}

func (s *Service) Units(ctx context.Context, activeOnly bool) ([]Unit, error) {
	out := []Unit{}
	q := s.db.WithContext(ctx).Table("units").Where("NOT units.is_deleted").
		Select(`units.*, (SELECT count(*) FROM products p WHERE p.unit_id = units.id AND NOT p.is_deleted) AS product_count`)
	return out, activeFilter(q, "units", activeOnly).Order("lower(units.small_unit), units.conversion_rate").Find(&out).Error
}

type UnitInput struct {
	SmallUnit      string `json:"small_unit"`
	LargeUnit      string `json:"large_unit"`
	ConversionRate int    `json:"conversion_rate"`
}

func (in *UnitInput) check() error {
	in.SmallUnit, in.LargeUnit = clean(in.SmallUnit), clean(in.LargeUnit)
	f := apperr.Fields{}
	checkLen(f, "small_unit", in.SmallUnit, "Đơn vị nhỏ", 30, true)
	checkLen(f, "large_unit", in.LargeUnit, "Đơn vị lớn", 30, false)
	if in.LargeUnit == "" {
		in.ConversionRate = 1
	} else {
		f.Check(in.ConversionRate < 2 || in.ConversionRate > 100000, "conversion_rate", "Số lượng quy đổi từ 2 đến 100.000")
		f.Check(in.LargeUnit != "" && in.LargeUnit == in.SmallUnit, "large_unit", "Đơn vị lớn phải khác đơn vị nhỏ")
	}
	return f.Err()
}

func (in UnitInput) model() (*string, string) {
	large := strPtr(in.LargeUnit)
	return large, UnitDisplayName(in.SmallUnit, large, in.ConversionRate)
}

func (s *Service) CreateUnit(ctx context.Context, actor *auth.Principal, in UnitInput) (*Unit, error) {
	if err := in.check(); err != nil {
		return nil, err
	}
	large, name := in.model()
	v := Unit{SmallUnit: in.SmallUnit, LargeUnit: large, ConversionRate: in.ConversionRate, DisplayName: name,
		Meta: Meta{IsActive: true, CreatedBy: &actor.User.ID}}
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error { return tx.Create(&v).Error })
	if isUnique(err) {
		return nil, errUnitDup
	}
	return &v, err
}

// UpdateUnit: quy cách đã có hàng dùng thì không đổi được tỷ lệ quy đổi (sẽ làm sai số lượng hiển thị) -
// chỉ sửa được tên gọi đơn vị (ví dụ sửa lỗi chính tả). Muốn tỷ lệ khác thì tạo quy cách mới.
func (s *Service) UpdateUnit(ctx context.Context, actor *auth.Principal, id int64, in UnitInput) (*Unit, error) {
	if err := in.check(); err != nil {
		return nil, err
	}
	var cur Unit
	err := s.db.WithContext(ctx).Scopes(db.NotDeleted).Take(&cur, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUnitNotFound
	}
	if err != nil {
		return nil, err
	}
	if cur.ConversionRate != in.ConversionRate || (cur.LargeUnit == nil) != (in.LargeUnit == "") {
		if err := inUse(s.db.WithContext(ctx), "UNIT_IN_USE",
			"Quy cách đang dùng cho %d mặt hàng nên không đổi được tỷ lệ quy đổi. Hãy tạo quy cách mới",
			"products", "unit_id = ?", id); err != nil {
			return nil, err
		}
	}
	large, name := in.model()
	err = db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		return tx.Model(&Unit{}).Where("id = ?", id).Updates(map[string]any{
			"small_unit": in.SmallUnit, "large_unit": large, "conversion_rate": in.ConversionRate, "display_name": name,
		}).Error
	})
	if isUnique(err) {
		return nil, errUnitDup
	}
	if err != nil {
		return nil, err
	}
	var v Unit
	return &v, s.db.WithContext(ctx).Take(&v, id).Error
}
