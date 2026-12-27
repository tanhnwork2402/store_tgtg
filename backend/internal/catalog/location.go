package catalog

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
)

var (
	ErrLocationNotFound = notFound("LOCATION_NOT_FOUND", "địa điểm")

	errLocationCodeMsg = "Mã này đã được dùng cho đơn vị khác"
	errLocationCode    = apperr.Validation(apperr.Fields{"code": errLocationCodeMsg})
)

var locationRes = resource{
	model: &Location{}, label: "địa điểm", notFound: ErrLocationNotFound,
	canDelete: func(ctx context.Context, gdb *gorm.DB, id int64) error {
		if err := inUse(gdb, "LOCATION_HAS_CHILDREN", "Địa điểm còn %d đơn vị trực thuộc, hãy chuyển hoặc xoá chúng trước",
			"locations", "parent_id = ?", id); err != nil {
			return err
		}
		return inUse(gdb, "LOCATION_HAS_USERS", "Còn %d người dùng thuộc địa điểm này, hãy chuyển họ sang đơn vị khác trước",
			"users", "location_id = ?", id)
	},
}

func (s *Service) Locations(ctx context.Context, activeOnly bool) ([]Location, error) {
	out := []Location{}
	q := activeFilter(s.db.WithContext(ctx).Scopes(db.NotDeleted), "locations", activeOnly)
	return out, q.Order("type, code").Find(&out).Error
}

type LocationInput struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	ParentID *int64 `json:"parent_id"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`
}

func (s *Service) checkLocation(ctx context.Context, id int64, in *LocationInput) error {
	in.Code = clean(in.Code)
	in.Name, in.Address, in.Phone = clean(in.Name), clean(in.Address), strings.TrimSpace(in.Phone)
	f := apperr.Fields{}
	// Mã nhập tự do (chốt 2026-12-10), chỉ cần không trùng với đơn vị chưa xoá (không phân biệt hoa thường);
	// mã của đơn vị đã xoá được dùng lại. DB có unique index lower(code) WHERE NOT is_deleted chặn thêm khi 2 người lưu cùng lúc.
	checkLen(f, "code", in.Code, "Mã", 20, true)
	if f["code"] == "" {
		var taken bool
		if err := s.db.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM locations WHERE lower(code) = lower(?) AND id <> ? AND NOT is_deleted)`,
			in.Code, id).Scan(&taken).Error; err != nil {
			return err
		}
		f.Check(taken, "code", errLocationCodeMsg)
	}
	checkLen(f, "name", in.Name, "Tên địa điểm", 150, true)
	f.Check(in.Type != LocationCenter && in.Type != LocationBranch, "type", "Chọn loại: trung tâm hoặc chi nhánh")
	checkLen(f, "address", in.Address, "Địa chỉ", 255, false)
	checkPhone(f, in.Phone)
	if in.ParentID != nil {
		if err := s.checkParent(ctx, "locations", id, *in.ParentID, f, "parent_id", "Đơn vị cấp trên"); err != nil {
			return err
		}
	}
	return f.Err()
}

// checkParent: cha phải tồn tại, chưa xoá, và không phải chính nó / con cháu của nó (tránh vòng lặp trong cây).
func (s *Service) checkParent(ctx context.Context, table string, id, parentID int64, f apperr.Fields, field, label string) error {
	ok, err := exists(s.db.WithContext(ctx), table, parentID, false)
	if err != nil {
		return err
	}
	if !ok {
		f[field] = label + " không tồn tại"
		return nil
	}
	if id == 0 {
		return nil
	}
	var loop bool
	err = s.db.WithContext(ctx).Raw(`WITH RECURSIVE up AS (
			SELECT id, parent_id FROM `+table+` WHERE id = ?
			UNION ALL SELECT t.id, t.parent_id FROM `+table+` t JOIN up ON t.id = up.parent_id)
		SELECT EXISTS (SELECT 1 FROM up WHERE id = ?)`, parentID, id).Scan(&loop).Error
	if err != nil {
		return err
	}
	f.Check(loop, field, label+" không được là chính nó hoặc đơn vị cấp dưới của nó")
	return nil
}

func (s *Service) CreateLocation(ctx context.Context, actor *auth.Principal, in LocationInput) (*Location, error) {
	if err := s.checkLocation(ctx, 0, &in); err != nil {
		return nil, err
	}
	l := Location{Code: in.Code, Name: in.Name, Type: in.Type, ParentID: in.ParentID,
		Address: strPtr(in.Address), Phone: strPtr(in.Phone), Meta: Meta{IsActive: true, CreatedBy: &actor.User.ID}}
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error { return tx.Create(&l).Error })
	if isUnique(err) {
		return nil, errLocationCode
	}
	return &l, err
}

func (s *Service) UpdateLocation(ctx context.Context, actor *auth.Principal, id int64, in LocationInput) (*Location, error) {
	if err := s.checkLocation(ctx, id, &in); err != nil {
		return nil, err
	}
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		r := tx.Model(&Location{}).Where("id = ? AND NOT is_deleted", id).Updates(map[string]any{
			"code": in.Code, "name": in.Name, "type": in.Type, "parent_id": in.ParentID, "address": strPtr(in.Address), "phone": strPtr(in.Phone),
		})
		if r.Error == nil && r.RowsAffected == 0 {
			return ErrLocationNotFound
		}
		return r.Error
	})
	if isUnique(err) {
		return nil, errLocationCode
	}
	if err != nil {
		return nil, err
	}
	var l Location
	return &l, s.db.WithContext(ctx).Take(&l, id).Error
}

// LocationExists: dùng cho module khác (gán người dùng vào đơn vị).
func LocationExists(ctx context.Context, gdb *gorm.DB, id int64) (bool, error) {
	ok, err := exists(gdb.WithContext(ctx), "locations", id, false)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return ok, err
}
