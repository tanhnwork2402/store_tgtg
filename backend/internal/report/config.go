package report

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"tgtg-sales/internal/apperr"
	"tgtg-sales/internal/db"
)

const configKey = "report_config"

// Signer: 1 chỗ ký trên mẫu. Chức danh và họ tên đều được để trống.
// Auto = true => họ tên bỏ trống thì tự điền người lập (báo cáo: người đang xuất; phiếu: người lập phiếu).
type Signer struct {
	Title string `json:"title"` // nhiều dòng thì xuống dòng bằng \n
	Note  string `json:"note"`
	Name  string `json:"name"`
	Auto  bool   `json:"auto"`
}

// Config: phần chữ in trên văn bản mà đơn vị có thể tự sửa (không cần sửa code).
type Config struct {
	Agency   string              `json:"agency"`    // cơ quan cấp trên: CÔNG AN TỈNH ĐỒNG THÁP
	Unit     string              `json:"unit"`      // đơn vị: TRẠI TẠM GIAM SỐ 1
	Team     string              `json:"team"`      // đội: ĐỘI THAM MƯU-HẬU CẦN (bảng kê giao hàng phiếu)
	Place    string              `json:"place"`     // địa danh: Đồng Tháp
	FormCode string              `json:"form_code"` // góc phải mẫu TG9, mỗi dòng 1 \n
	Zones    []string            `json:"zones"`     // danh sách khu in sẵn ở bảng đếm phiếu (Trung tâm)
	Signers  map[string][]Signer `json:"signers"`   // theo mã mẫu
}

// Mã mẫu có chỗ ký.
const (
	SignPriceList      = "price_list"
	SignPurchase       = "purchase_proposal"
	SignCookedStats    = "cooked_stats"
	SignRevenue        = "revenue"
	SignDeliveryCenter = "delivery_center"
	SignDeliveryBranch = "delivery_branch"
	SignTicketGeneral  = "ticket_general"
	SignTicketCooked   = "ticket_cooked"
)

// DefaultConfig: theo các mẫu giấy người dùng gửi (docs/bao-cao.md). Họ tên mặc định để trống.
func DefaultConfig() Config {
	return Config{
		Agency:   "CÔNG AN TỈNH ĐỒNG THÁP",
		Unit:     "TRẠI TẠM GIAM SỐ 1",
		Team:     "ĐỘI THAM MƯU-HẬU CẦN",
		Place:    "Đồng Tháp",
		FormCode: "Mẫu TG9\nBH theo TT số 59/2026/TT-BCA\nngày 15/5/2026",
		Zones:    []string{"A", "B", "C", "BX", "E1", "E2", "E3", "E4", "E5", "E6", "E7", "E8", "E9", "E10", "E11", "E12"},
		Signers: map[string][]Signer{
			SignPriceList: {
				{Title: "NGƯỜI LẬP", Auto: true},
				{Title: "CHỈ HUY ĐỘI TM-HC"},
				{Title: "THỦ TRƯỞNG ĐƠN VỊ"},
			},
			SignPurchase: {
				{Title: "CÁN BỘ THỐNG KÊ", Auto: true},
				{Title: "KẾ TOÁN ĐƠN VỊ"},
				{Title: "THỦ TRƯỞNG"},
			},
			SignCookedStats: {
				{Title: "NGƯỜI LẬP", Auto: true},
				{Title: "KẾ TOÁN ĐƠN VỊ"},
				{Title: "THỦ TRƯỞNG ĐƠN VỊ"},
			},
			SignRevenue: {
				{Title: "NGƯỜI LẬP", Auto: true},
				{Title: "KẾ TOÁN ĐƠN VỊ"},
				{Title: "THỦ TRƯỞNG ĐƠN VỊ"},
			},
			SignDeliveryCenter: {
				{Title: "Người đại diện nhận"},
				{Title: "CÁN BỘ QUẢN GIÁO\nPHÊ DUYỆT"},
			},
			SignDeliveryBranch: {
				{Title: "CÁN BỘ CHI NHÁNH KÝ NHẬN", Note: "(ký, ghi rõ họ tên)"},
			},
			SignTicketGeneral: {
				{Title: "Ký nhận hàng"},
				{Title: "Người gửi"},
				{Title: "Người ghi phiếu", Auto: true},
			},
			SignTicketCooked: {
				{Title: "KT. GIÁM THỊ\nPHÓ GIÁM THỊ", Note: "(Ký, ghi rõ họ tên, đóng dấu)"},
				{Title: "CÁN BỘ TIẾP NHẬN", Note: "(Ký, ghi rõ họ tên)"},
				{Title: "NGƯỜI GỬI", Note: "(Ký, ghi rõ họ tên hoặc điểm chỉ)"},
				{Title: "CÁN BỘ QUẢN GIÁO", Note: "(Ký, ghi rõ họ tên)"},
				{Title: "CÁN BỘ BÁN CĂNG TIN", Note: "(Ký, ghi rõ họ tên)", Auto: true},
				{Title: "NGƯỜI BỊ TG/TG", Note: "(Ký, ghi rõ họ tên hoặc điểm chỉ)"},
			},
		},
	}
}

// LoadConfig: mặc định + phần đã lưu (phần đã lưu ghi đè; mẫu chưa lưu chỗ ký thì dùng mặc định).
func LoadConfig(ctx context.Context, gdb *gorm.DB) (Config, error) {
	cfg := DefaultConfig()
	var raw []string
	if err := gdb.WithContext(ctx).Raw(`SELECT value::text FROM system_settings WHERE key = ?`, configKey).Scan(&raw).Error; err != nil {
		return cfg, err
	}
	if len(raw) == 0 || raw[0] == "" {
		return cfg, nil
	}
	var saved Config
	if err := json.Unmarshal([]byte(raw[0]), &saved); err != nil {
		return cfg, nil // dữ liệu hỏng: dùng mặc định, không chặn in
	}
	var probe map[string]json.RawMessage
	_ = json.Unmarshal([]byte(raw[0]), &probe)
	// chỉ ghi đè trường đã từng lưu (để chuỗi rỗng do người dùng cố ý xoá vẫn giữ là rỗng)
	if _, ok := probe["agency"]; ok {
		cfg.Agency = saved.Agency
	}
	if _, ok := probe["unit"]; ok {
		cfg.Unit = saved.Unit
	}
	if _, ok := probe["team"]; ok {
		cfg.Team = saved.Team
	}
	if _, ok := probe["place"]; ok {
		cfg.Place = saved.Place
	}
	if _, ok := probe["form_code"]; ok {
		cfg.FormCode = saved.FormCode
	}
	if _, ok := probe["zones"]; ok {
		cfg.Zones = saved.Zones
	}
	for k, v := range saved.Signers {
		if _, known := cfg.Signers[k]; known {
			cfg.Signers[k] = v
		}
	}
	return cfg, nil
}

// SaveConfig kiểm tra rồi lưu (ghi audit qua trigger của system_settings).
func SaveConfig(ctx context.Context, gdb *gorm.DB, userID int64, in Config) (Config, error) {
	f := apperr.Fields{}
	trim := func(s *string, field, label string, max int) {
		*s = strings.TrimSpace(*s)
		f.Check(utf8.RuneCountInString(*s) > max, field, label+" quá dài")
	}
	trim(&in.Agency, "agency", "Cơ quan cấp trên", 150)
	trim(&in.Unit, "unit", "Đơn vị", 150)
	trim(&in.Team, "team", "Đội", 150)
	trim(&in.Place, "place", "Địa danh", 100)
	trim(&in.FormCode, "form_code", "Ký hiệu mẫu", 300)
	zones := []string{}
	for _, z := range in.Zones {
		if z = strings.TrimSpace(z); z != "" {
			zones = append(zones, z)
		}
	}
	f.Check(len(zones) > 60, "zones", "Tối đa 60 khu")
	in.Zones = zones
	def := DefaultConfig()
	signers := map[string][]Signer{}
	for k, list := range in.Signers {
		want, ok := def.Signers[k]
		if !ok {
			continue // bỏ mã mẫu lạ
		}
		if len(list) != len(want) {
			f[k] = "Số chỗ ký không đúng mẫu"
			continue
		}
		for i := range list {
			list[i].Title = strings.TrimSpace(list[i].Title)
			list[i].Note = strings.TrimSpace(list[i].Note)
			list[i].Name = strings.TrimSpace(list[i].Name)
			if utf8.RuneCountInString(list[i].Title) > 150 || utf8.RuneCountInString(list[i].Name) > 150 ||
				utf8.RuneCountInString(list[i].Note) > 150 {
				f[k] = "Chức danh / họ tên tối đa 150 ký tự"
			}
		}
		signers[k] = list
	}
	in.Signers = signers
	if err := f.Err(); err != nil {
		return Config{}, err
	}
	b, err := json.Marshal(in)
	if err != nil {
		return Config{}, err
	}
	err = db.WithTx(ctx, gdb, userID, func(tx *gorm.DB) error {
		return tx.Exec(`INSERT INTO system_settings (key, value, description) VALUES (?, ?::jsonb, ?)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, configKey, string(b),
			"Cấu hình in báo cáo: tên cơ quan, địa danh, người ký từng mẫu").Error
	})
	if err != nil {
		return Config{}, err
	}
	return LoadConfig(ctx, gdb)
}

// signCols: chuyển cấu hình chỗ ký thành cột chữ ký; auto = họ tên tự điền.
func signCols(list []Signer, auto string) []SignCol {
	out := make([]SignCol, len(list))
	for i, s := range list {
		name := s.Name
		if name == "" && s.Auto {
			name = auto
		}
		var title []string
		if s.Title != "" {
			title = strings.Split(s.Title, "\n")
		}
		out[i] = SignCol{Title: title, Note: s.Note, Name: name}
	}
	return out
}
