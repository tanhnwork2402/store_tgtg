package catalog

import (
	"context"

	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
)

var (
	ErrRelationshipNotFound = notFound("RELATIONSHIP_NOT_FOUND", "quan hệ")
	errRelationshipName     = apperr.Conflict("RELATIONSHIP_NAME_TAKEN", "Tên quan hệ đã tồn tại")
)

var relationshipRes = resource{model: &Relationship{}, label: "quan hệ", notFound: ErrRelationshipNotFound}

func (s *Service) Relationships(ctx context.Context, activeOnly bool) ([]Relationship, error) {
	out := []Relationship{}
	q := activeFilter(s.db.WithContext(ctx).Scopes(db.NotDeleted), "relationship_types", activeOnly)
	return out, q.Order("sort_order, id").Find(&out).Error
}

type RelationshipInput struct {
	Name      string `json:"name"`
	SortOrder int    `json:"sort_order"`
}

func (in *RelationshipInput) check() error {
	in.Name = clean(in.Name)
	f := apperr.Fields{}
	checkLen(f, "name", in.Name, "Tên quan hệ", 50, true)
	f.Check(in.SortOrder < 0 || in.SortOrder > 100000, "sort_order", "Thứ tự không hợp lệ")
	return f.Err()
}

func (s *Service) CreateRelationship(ctx context.Context, actor *auth.Principal, in RelationshipInput) (*Relationship, error) {
	if err := in.check(); err != nil {
		return nil, err
	}
	v := Relationship{Name: in.Name, SortOrder: in.SortOrder, Meta: Meta{IsActive: true, CreatedBy: &actor.User.ID}}
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error { return tx.Create(&v).Error })
	if isUnique(err) {
		return nil, errRelationshipName
	}
	return &v, err
}

func (s *Service) UpdateRelationship(ctx context.Context, actor *auth.Principal, id int64, in RelationshipInput) (*Relationship, error) {
	if err := in.check(); err != nil {
		return nil, err
	}
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		r := tx.Model(&Relationship{}).Where("id = ? AND NOT is_deleted", id).
			Updates(map[string]any{"name": in.Name, "sort_order": in.SortOrder})
		if r.Error == nil && r.RowsAffected == 0 {
			return ErrRelationshipNotFound
		}
		return r.Error
	})
	if isUnique(err) {
		return nil, errRelationshipName
	}
	if err != nil {
		return nil, err
	}
	var v Relationship
	return &v, s.db.WithContext(ctx).Take(&v, id).Error
}
