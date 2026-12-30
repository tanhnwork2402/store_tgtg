package order

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/audit"
	"tgtg-sales/internal/auth"
	"tgtg-sales/internal/db"
)

var (
	ErrNotFound    = apperr.NotFound("ORDER_NOT_FOUND", "Không tìm thấy phiếu")
	errCancelled   = apperr.Conflict("ORDER_CANCELLED", "Phiếu đã huỷ, không thao tác được")
	errNotEditable = apperr.Conflict("ORDER_NOT_EDITABLE", "Phiếu chỉ sửa được trong ngày lập. Muốn thay đổi, hãy huỷ phiếu và lập phiếu mới")
	errVersion     = apperr.Conflict("ORDER_VERSION_CONFLICT", "Phiếu vừa được người khác sửa. Hãy tải lại phiếu rồi sửa tiếp")
)

type Service struct {
	db  *gorm.DB
	now func() time.Time // thay được trong test
}

func NewService(gdb *gorm.DB) *Service { return &Service{db: gdb, now: time.Now} }

// ---------------------------------------------------------------- Đọc

const detailSelect = `o.*, l.code AS location_code, l.name AS location_name,
	cu.full_name AS created_by_name, COALESCE(uu.full_name, '') AS updated_by_name, COALESCE(xu.full_name, '') AS cancelled_by_name`

func (s *Service) load(tx *gorm.DB, id int64) (*Detail, error) {
	var d Detail
	r := tx.Table("orders o").
		Joins("JOIN locations l ON l.id = o.location_id").
		Joins("JOIN users cu ON cu.id = o.created_by").
		Joins("LEFT JOIN users uu ON uu.id = o.updated_by").
		Joins("LEFT JOIN users xu ON xu.id = o.cancelled_by").
		Where("o.id = ?", id).Select(detailSelect).Scan(&d)
	if r.Error != nil {
		return nil, r.Error
	}
	if r.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	d.Sender, d.Detainee = &Sender{}, &Detainee{}
	if err := tx.Where("order_id = ?", id).Take(d.Sender).Error; err != nil {
		return nil, err
	}
	if err := tx.Where("order_id = ?", id).Take(d.Detainee).Error; err != nil {
		return nil, err
	}
	d.Items = []Item{}
	err := tx.Table("order_items i").Select("i.*, c.name AS category_name").
		Joins("JOIN product_categories c ON c.id = i.category_id").
		Where("i.order_id = ? AND NOT i.is_deleted", id).Order("i.line_no").Scan(&d.Items).Error
	d.Editable = d.Status == StatusCompleted && s.now().Before(d.EditableUntil)
	return &d, err
}

func (s *Service) Get(ctx context.Context, id int64) (*Detail, error) {
	return s.load(s.db.WithContext(ctx), id)
}

type Filter struct {
	Query      string
	OrderType  string
	Status     string
	LocationID int64
	From, To   string // YYYY-MM-DD theo ngày mua
	CreatedBy  int64
}

type ListResult struct {
	Items     []ListItem `json:"items"`
	Total     int64      `json:"total"`
	Page      int        `json:"page"`
	PageSize  int        `json:"page_size"`
	SumAmount int64      `json:"sum_amount"` // tổng tiền các phiếu CHƯA HUỶ khớp bộ lọc
}

func (s *Service) List(ctx context.Context, f Filter, page, size int) (*ListResult, error) {
	q := s.db.WithContext(ctx).Table("orders o").
		Joins("JOIN locations l ON l.id = o.location_id").
		Joins("JOIN order_senders se ON se.order_id = o.id").
		Joins("JOIN order_detainees de ON de.order_id = o.id").
		Joins("JOIN users u ON u.id = o.created_by")
	if term := strings.TrimSpace(f.Query); term != "" {
		like := "%" + escapeLike(strings.ToLower(term)) + "%"
		q = q.Where(`(lower(o.order_no) LIKE ? OR immutable_unaccent(lower(se.full_name)) LIKE immutable_unaccent(?)
			OR immutable_unaccent(lower(de.full_name)) LIKE immutable_unaccent(?)
			OR se.id_number = upper(?) OR lower(de.detention_no) = ?)`, like, like, like, term, strings.ToLower(term))
	}
	if f.OrderType != "" {
		q = q.Where("o.order_type = ?", f.OrderType)
	}
	if f.Status != "" {
		q = q.Where("o.status = ?", f.Status)
	}
	if f.LocationID > 0 {
		q = q.Where("o.location_id = ?", f.LocationID)
	}
	if f.From != "" {
		q = q.Where("o.order_date >= ?", f.From)
	}
	if f.To != "" {
		q = q.Where("o.order_date <= ?", f.To)
	}
	if f.CreatedBy > 0 {
		q = q.Where("o.created_by = ?", f.CreatedBy)
	}
	var agg struct {
		Total     int64
		SumAmount int64
	}
	if err := q.Session(&gorm.Session{}).
		Select("count(*) AS total, COALESCE(sum(o.total_amount) FILTER (WHERE o.status = 'COMPLETED'), 0) AS sum_amount").
		Scan(&agg).Error; err != nil {
		return nil, err
	}
	items := []ListItem{}
	err := q.Select(`o.id, o.order_no, o.order_type, o.order_date, o.status, o.total_quantity, o.total_amount,
		o.location_id, l.code AS location_code, l.name AS location_name,
		se.full_name AS sender_name, se.relationship_text, de.full_name AS detainee_name, de.detention_no,
		(SELECT count(*) FROM order_items i WHERE i.order_id = o.id AND NOT i.is_deleted) AS item_count,
		o.printed_count, o.editable_until, o.created_at, o.created_by, u.full_name AS created_by_name`).
		Order("o.created_at DESC, o.id DESC").Limit(size).Offset((page - 1) * size).Scan(&items).Error
	now := s.now()
	for i := range items {
		items[i].Editable = items[i].Status == StatusCompleted && now.Before(items[i].EditableUntil)
	}
	return &ListResult{Items: items, Total: agg.Total, Page: page, PageSize: size, SumAmount: agg.SumAmount}, err
}

func (s *Service) Revisions(ctx context.Context, id int64) ([]Revision, error) {
	out := []Revision{}
	err := s.db.WithContext(ctx).Table("order_revisions r").
		Select("r.id, r.revision_no, r.action, r.reason, r.changed_at, r.changed_by, r.snapshot::text AS snapshot, u.full_name AS changed_by_name").
		Joins("JOIN users u ON u.id = r.changed_by").
		Where("r.order_id = ?", id).Order("r.revision_no").Scan(&out).Error
	return out, err
}

// ---------------------------------------------------------------- Ghi

// productRow: thông tin hàng hoá hiện tại, dùng để chụp vào dòng phiếu.
type productRow struct {
	ID                int64
	Name              string
	UnitPrice         int64
	IsActive          bool
	CategoryID        int64
	OrderType         string
	SmallUnit         string
	LargeUnit         *string
	ConversionRate    int
	DefaultSupplierID *int64
}

func (s *Service) Create(ctx context.Context, actor *auth.Principal, in Input) (*Detail, error) {
	now := s.now()
	f := apperr.Fields{}
	if in.OrderType != TypeGeneral && in.OrderType != TypeCookedFood {
		f["order_type"] = "Loại phiếu không hợp lệ"
	}
	c, vf := Validate(in.OrderType, &in, Today(now))
	for k, v := range vf {
		f[k] = v
	}
	var out *Detail
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		var loc struct {
			Code     string
			IsActive bool
		}
		r := tx.Raw(`SELECT code, is_active FROM locations WHERE id = ? AND NOT is_deleted`, in.LocationID).Scan(&loc)
		if r.Error != nil {
			return r.Error
		}
		if r.RowsAffected == 0 || !loc.IsActive {
			f["location_id"] = "Chọn đơn vị lập phiếu"
		}
		rel, err := s.relationship(tx, in.Sender.RelationshipTypeID, f)
		if err != nil {
			return err
		}
		items, err := s.buildItems(tx, in.OrderType, in.Items, nil, f)
		if err != nil {
			return err
		}
		if err := f.Err(); err != nil {
			return err
		}

		// Số phiếu: lấy trong CÙNG transaction (quy tắc 9). Lỗi => rollback => bộ đếm không bị nhảy số.
		year := c.orderDate.Year()
		var n int
		if err := tx.Raw(`INSERT INTO order_sequences (location_id, order_type, year, last_number) VALUES (?, ?, ?, 1)
			ON CONFLICT (location_id, order_type, year) DO UPDATE SET last_number = order_sequences.last_number + 1
			RETURNING last_number`, in.LocationID, in.OrderType, year).Scan(&n).Error; err != nil {
			return err
		}
		o := Order{
			OrderNo: FormatOrderNo(in.OrderType, loc.Code, year, n), OrderType: in.OrderType, LocationID: in.LocationID,
			OrderDate: c.orderDate, Status: StatusCompleted, Note: strPtr(in.Note),
			EditableUntil: EditableUntil(now), Version: 1, CreatedBy: actor.User.ID,
		}
		o.TotalQuantity, o.TotalAmount = totals(items)
		if err := tx.Create(&o).Error; err != nil {
			return err
		}
		snd := buildSender(o.ID, in.Sender, c, rel)
		det := buildDetainee(o.ID, in.Detainee, c)
		if err := tx.Create(&snd).Error; err != nil {
			return err
		}
		if err := tx.Create(&det).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].OrderID, items[i].LineNo, items[i].CreatedBy = o.ID, i+1, &actor.User.ID
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}
		out, err = s.revise(tx, o.ID, RevCreate, "", actor.User.ID)
		return err
	})
	return out, err
}

func (s *Service) Update(ctx context.Context, actor *auth.Principal, id int64, in Input) (*Detail, error) {
	now := s.now()
	var out *Detail
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		o, err := lockOrder(tx, id)
		if err != nil {
			return err
		}
		switch {
		case o.Status == StatusCancelled:
			return errCancelled
		case !now.Before(o.EditableUntil):
			return errNotEditable
		case in.Version != o.Version:
			return errVersion
		}
		c, f := Validate(o.OrderType, &in, Today(now))
		if f["order_date"] == "" && c.orderDate.Year() != o.OrderDate.Year() {
			f["order_date"] = fmt.Sprintf("Số phiếu theo năm %d: ngày mua phải trong năm %d", o.OrderDate.Year(), o.OrderDate.Year())
		}
		rel, err := s.relationship(tx, in.Sender.RelationshipTypeID, f)
		if err != nil {
			return err
		}
		var old []Item
		if err := tx.Where("order_id = ? AND NOT is_deleted", id).Order("line_no").Find(&old).Error; err != nil {
			return err
		}
		items, err := s.buildItems(tx, o.OrderType, in.Items, old, f)
		if err != nil {
			return err
		}
		if err := f.Err(); err != nil {
			return err
		}

		// Dòng hàng: dòng bị bỏ => xoá mềm; dòng giữ lại => cập nhật số lượng / nơi mua (giữ đơn giá đã chụp);
		// dòng mới => thêm. Đánh lại số dòng theo thứ tự mới (qua 2 bước để không đụng unique (order_id, line_no)).
		kept := map[int64]bool{}
		for _, it := range items {
			if it.ID > 0 {
				kept[it.ID] = true
			}
		}
		for _, it := range old {
			if !kept[it.ID] {
				if err := tx.Model(&Item{}).Where("id = ?", it.ID).Updates(map[string]any{
					"is_deleted": true, "deleted_at": now, "deleted_by": actor.User.ID,
				}).Error; err != nil {
					return err
				}
			}
		}
		if err := tx.Exec(`UPDATE order_items SET line_no = line_no + 1000 WHERE order_id = ? AND NOT is_deleted`, id).Error; err != nil {
			return err
		}
		for i := range items {
			it := &items[i]
			it.LineNo = i + 1
			if it.ID > 0 {
				err = tx.Model(&Item{}).Where("id = ?", it.ID).Updates(map[string]any{
					"line_no": it.LineNo, "quantity": it.Quantity, "supplier_id": it.SupplierID, "supplier_name": it.SupplierName,
				}).Error
			} else {
				it.OrderID, it.CreatedBy = id, &actor.User.ID
				err = tx.Create(it).Error
			}
			if err != nil {
				return err
			}
		}

		tq, ta := totals(items)
		if err := tx.Model(&Order{}).Where("id = ?", id).Updates(map[string]any{
			"order_date": c.orderDate, "note": strPtr(in.Note), "total_quantity": tq, "total_amount": ta,
			"version": gorm.Expr("version + 1"),
		}).Error; err != nil {
			return err
		}
		snd := buildSender(id, in.Sender, c, rel)
		det := buildDetainee(id, in.Detainee, c)
		if err := tx.Select("*").Omit("order_id").Where("order_id = ?", id).Updates(&snd).Error; err != nil {
			return err
		}
		if err := tx.Select("*").Omit("order_id").Where("order_id = ?", id).Updates(&det).Error; err != nil {
			return err
		}
		out, err = s.revise(tx, id, RevUpdate, in.Reason, actor.User.ID)
		return err
	})
	return out, err
}

type CancelInput struct {
	Reason  string `json:"reason"`
	Version int    `json:"version"`
}

// Cancel: huỷ phiếu (bất kỳ lúc nào, kèm lý do). Phiếu huỷ vẫn xem / in được, không tính doanh thu.
func (s *Service) Cancel(ctx context.Context, actor *auth.Principal, id int64, in CancelInput) (*Detail, error) {
	reason := strings.TrimSpace(in.Reason)
	f := apperr.Fields{}
	f.Check(reason == "", "reason", "Vui lòng nhập lý do huỷ")
	maxLen(f, "reason", reason, 255)
	if err := f.Err(); err != nil {
		return nil, err
	}
	var out *Detail
	err := db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		o, err := lockOrder(tx, id)
		if err != nil {
			return err
		}
		if o.Status == StatusCancelled {
			return errCancelled
		}
		if in.Version != 0 && in.Version != o.Version {
			return errVersion
		}
		if err := tx.Model(&Order{}).Where("id = ?", id).Updates(map[string]any{
			"status": StatusCancelled, "cancelled_at": s.now(), "cancelled_by": actor.User.ID, "cancel_reason": reason,
			"version": gorm.Expr("version + 1"),
		}).Error; err != nil {
			return err
		}
		out, err = s.revise(tx, id, RevCancel, reason, actor.User.ID)
		return err
	})
	return out, err
}

// Printed: ghi nhận 1 lần in (tăng printed_count + nhật ký PRINT).
func (s *Service) Printed(ctx context.Context, actor *auth.Principal, id int64, client auth.ClientInfo) error {
	return db.WithTx(ctx, s.db, actor.User.ID, func(tx *gorm.DB) error {
		var no string
		r := tx.Raw(`UPDATE orders SET printed_count = printed_count + 1 WHERE id = ? RETURNING order_no`, id).Scan(&no)
		if r.Error != nil {
			return r.Error
		}
		if r.RowsAffected == 0 {
			return ErrNotFound
		}
		return audit.Log(tx, audit.Entry{
			UserID: actor.User.ID, Username: actor.User.Username, Action: audit.ActionPrint,
			EntityType: "orders", EntityID: id, Description: "In phiếu " + no, IP: client.IP, UserAgent: client.UserAgent,
		})
	})
}

// ---------------------------------------------------------------- Hàm phụ

func lockOrder(tx *gorm.DB, id int64) (*Order, error) {
	var o Order
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&o, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &o, err
}

// revise ghi 1 phiên bản (bản chụp toàn bộ phiếu sau thay đổi) vào order_revisions.
func (s *Service) revise(tx *gorm.DB, id int64, action, reason string, userID int64) (*Detail, error) {
	d, err := s.load(tx, id)
	if err != nil {
		return nil, err
	}
	snap, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	err = tx.Exec(`INSERT INTO order_revisions (order_id, revision_no, action, snapshot, reason, changed_by)
		VALUES (?, (SELECT COALESCE(max(revision_no), 0) + 1 FROM order_revisions WHERE order_id = ?), ?, ?, NULLIF(?, ''), ?)`,
		id, id, action, string(snap), reason, userID).Error
	return d, err
}

func (s *Service) relationship(tx *gorm.DB, id *int64, f apperr.Fields) (string, error) {
	if id == nil || *id <= 0 {
		return "", nil
	}
	var name string
	r := tx.Raw(`SELECT name FROM relationship_types WHERE id = ? AND is_active AND NOT is_deleted`, *id).Scan(&name)
	if r.Error != nil {
		return "", r.Error
	}
	if r.RowsAffected == 0 {
		f["sender.relationship_type_id"] = "Quan hệ không tồn tại hoặc đã ẩn"
	}
	return name, nil
}

// buildItems chụp thông tin hàng hoá vào dòng phiếu. old = các dòng hiện có (khi sửa phiếu):
// dòng có id trong old giữ nguyên tên, đơn vị, đơn giá đã chụp; chỉ đổi số lượng, nơi mua.
func (s *Service) buildItems(tx *gorm.DB, orderType string, in []ItemInput, old []Item, f apperr.Fields) ([]Item, error) {
	oldByID := map[int64]Item{}
	for _, it := range old {
		oldByID[it.ID] = it
	}
	var pids, sids []int64
	for _, it := range in {
		if it.ID == nil && it.ProductID > 0 {
			pids = append(pids, it.ProductID)
		}
		if it.SupplierID != nil {
			sids = append(sids, *it.SupplierID)
		}
	}
	products := map[int64]productRow{}
	if len(pids) > 0 {
		var rows []productRow
		if err := tx.Raw(`SELECT p.id, p.name, p.unit_price, p.is_active, p.category_id, c.order_type,
				u.small_unit, u.large_unit, u.conversion_rate, p.default_supplier_id
			FROM products p JOIN product_categories c ON c.id = p.category_id JOIN units u ON u.id = p.unit_id
			WHERE p.id IN ? AND NOT p.is_deleted`, pids).Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, p := range rows {
			products[p.ID] = p
			if p.DefaultSupplierID != nil {
				sids = append(sids, *p.DefaultSupplierID)
			}
		}
	}
	suppliers := map[int64]string{}
	if len(sids) > 0 {
		var rows []struct {
			ID   int64
			Name string
		}
		if err := tx.Raw(`SELECT id, name FROM suppliers WHERE id IN ? AND is_active AND NOT is_deleted`, sids).Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, r := range rows {
			suppliers[r.ID] = r.Name
		}
	}

	out := make([]Item, 0, len(in))
	seen := map[int64]bool{}
	for i, it := range in {
		k := fmt.Sprintf("items.%d.", i)
		var item Item
		if it.ID != nil {
			o, ok := oldByID[*it.ID]
			if !ok || seen[*it.ID] {
				f[k+"product_id"] = "Dòng hàng không thuộc phiếu này"
				continue
			}
			seen[*it.ID] = true
			item = o
		} else {
			p, ok := products[it.ProductID]
			switch {
			case !ok:
				f[k+"product_id"] = "Mặt hàng không tồn tại"
				continue
			case !p.IsActive:
				f[k+"product_id"] = "Mặt hàng " + p.Name + " đã ngừng bán"
				continue
			case p.OrderType != orderType:
				f[k+"product_id"] = p.Name + " không thuộc loại phiếu này"
				continue
			}
			item = Item{ProductID: p.ID, CategoryID: p.CategoryID, ProductName: p.Name, SmallUnitName: p.SmallUnit,
				LargeUnitName: p.LargeUnit, ConversionRate: p.ConversionRate, UnitPrice: p.UnitPrice}
			if it.SupplierID == nil {
				it.SupplierID = p.DefaultSupplierID
			}
		}
		item.Quantity = it.Quantity
		item.LineAmount = int64(it.Quantity) * item.UnitPrice
		sameSupplier := it.ID != nil && it.SupplierID != nil && item.SupplierID != nil && *it.SupplierID == *item.SupplierID
		if !sameSupplier { // dòng cũ giữ nguyên nơi mua => giữ tên đã chụp (kể cả khi nơi mua đó đã bị ẩn)
			item.SupplierID, item.SupplierName = nil, nil
		}
		if it.SupplierID != nil && !sameSupplier {
			name, ok := suppliers[*it.SupplierID]
			if !ok {
				f[k+"supplier_id"] = "Nơi mua không tồn tại hoặc đã ẩn"
				continue
			}
			item.SupplierID, item.SupplierName = it.SupplierID, &name
		}
		if orderType == TypeCookedFood && item.SupplierID == nil {
			f[k+"supplier_id"] = "Chọn nơi mua"
		}
		out = append(out, item)
	}
	return out, nil
}

func totals(items []Item) (int, int64) {
	var q int
	var a int64
	for _, it := range items {
		q += it.Quantity
		a += int64(it.Quantity) * it.UnitPrice
	}
	return q, a
}

func buildSender(orderID int64, in SenderInput, c checked, relText string) Sender {
	return Sender{
		OrderID: orderID, FullName: in.FullName, BirthDate: c.senderBirth, BirthYear: c.senderBirthYear,
		Gender: strPtr(in.Gender), IDDocType: strPtr(in.IDDocType), IDNumber: strPtr(in.IDNumber),
		IDIssueDate: c.senderIssue, IDIssueYear: c.senderIssueYear, IDIssuePlace: strPtr(in.IDIssuePlace), PermanentAddress: strPtr(in.PermanentAddress),
		RelationshipTypeID: in.RelationshipTypeID, RelationshipText: relText,
	}
}

func buildDetainee(orderID int64, in DetaineeInput, c checked) Detainee {
	return Detainee{
		OrderID: orderID, FullName: in.FullName, Alias: strPtr(in.Alias), BirthDate: c.detaineeBirth,
		BirthYear: c.detaineeBirthYear, Gender: strPtr(in.Gender), PermanentAddress: strPtr(in.PermanentAddress),
		Offense: strPtr(in.Offense), DetentionNo: strPtr(in.DetentionNo), CellNo: strPtr(in.CellNo), Zone: strPtr(in.Zone),
	}
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
