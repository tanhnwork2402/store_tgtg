// Package report dựng các báo cáo / mẫu in (bảng kê, bảng giá, phiếu...) thành 1 "văn bản" chung (Doc),
// rồi xuất ra 3 dạng từ cùng 1 Doc: JSON (frontend vẽ để xem và in), PDF, Excel.
// Nhờ vậy bản in, PDF và Excel luôn cùng nội dung; thêm mẫu mới chỉ cần viết hàm dựng Doc.
package report

// Doc: 1 văn bản cần in. Đơn vị đo là mm.
type Doc struct {
	Key         string  `json:"key"`
	Title       string  `json:"title"` // tên file khi tải về / tiêu đề tab
	Page        Page    `json:"page"`
	Blocks      []Block `json:"blocks"`
	PageNumbers bool    `json:"page_numbers"` // đánh số trang ở góc dưới trái (văn bản nhiều trang)
}

// Page: khổ giấy. TwoUp = in 2 bản A5 cạnh nhau trên 1 tờ A4 ngang (phiếu bán hàng tổng hợp).
type Page struct {
	Size       string   `json:"size"` // "A4" | "A5"
	Landscape  bool     `json:"landscape"`
	TwoUp      bool     `json:"two_up"`
	CopyLabels []string `json:"copy_labels,omitempty"` // nhãn từng bản khi TwoUp ("Liên 1: Lưu"...)
}

// Các loại khối.
const (
	BlockHeader     = "header"     // đầu văn bản: cơ quan (trái), quốc hiệu (phải), có thể có phần giữa
	BlockText       = "text"       // các dòng chữ (tiêu đề, ngày tháng, ghi chú...)
	BlockFields     = "fields"     // các dòng "Nhãn: giá trị" của biểu mẫu (trống thì in dấu chấm)
	BlockTable      = "table"      // bảng
	BlockSignatures = "signatures" // 1 hàng chữ ký
	BlockSplit      = "split"      // 2 phần đặt cạnh nhau (bảng đếm theo khu + chữ ký)
	BlockSpacer     = "spacer"     // khoảng trống
)

type Block struct {
	Type       string      `json:"type"`
	Header     *Header     `json:"header,omitempty"`
	Lines      []Line      `json:"lines,omitempty"`
	Fields     [][]Field   `json:"fields,omitempty"`
	Table      *Table      `json:"table,omitempty"`
	Signatures *Signatures `json:"signatures,omitempty"`
	Split      []SplitPart `json:"split,omitempty"`
	Space      float64     `json:"space,omitempty"` // mm, cho spacer
}

type Header struct {
	Left   []Line `json:"left"`
	Center []Line `json:"center,omitempty"`
	Right  []Line `json:"right"`
	// RuleLeft/RuleRight: kẻ 1 đoạn ngắn dưới phần trái/phải (kiểu văn bản hành chính)
	RuleLeft  bool `json:"rule_left,omitempty"`
	RuleRight bool `json:"rule_right,omitempty"`
}

// Line: 1 dòng chữ. Size = cỡ chữ (pt), 0 = mặc định. Align: left|center|right.
type Line struct {
	Text      string  `json:"text"`
	Bold      bool    `json:"bold,omitempty"`
	Italic    bool    `json:"italic,omitempty"`
	Underline bool    `json:"underline,omitempty"`
	Align     string  `json:"align,omitempty"`
	Size      float64 `json:"size,omitempty"`
}

// Field: "Nhãn: giá trị" chiếm Width (phần của dòng, tổng 1 dòng = 1).
type Field struct {
	Label string  `json:"label"`
	Value string  `json:"value"`
	Width float64 `json:"width"`
}

type Table struct {
	Cols     []Col    `json:"cols"`
	Head     [][]Cell `json:"head"`
	Rows     []Row    `json:"rows"`
	FontSize float64  `json:"font_size,omitempty"`
	// HeadItalic: tiêu đề cột in nghiêng (phiếu bán hàng)
	HeadItalic bool `json:"head_italic,omitempty"`
}

// Col: Width là tỷ lệ tương đối giữa các cột.
type Col struct {
	Width float64 `json:"width"`
	Align string  `json:"align,omitempty"`
}

// Cell: Num != nil => Excel ghi dạng số (định dạng #,##0) để cộng trừ được.
type Cell struct {
	Text   string `json:"text"`
	Num    *int64 `json:"num,omitempty"`
	Span   int    `json:"span,omitempty"` // gộp ô theo chiều ngang (0/1 = 1 ô)
	Align  string `json:"align,omitempty"`
	Bold   bool   `json:"bold,omitempty"`
	Italic bool   `json:"italic,omitempty"`
}

// Kiểu dòng bảng.
const (
	RowGroup = "group" // dòng tiêu đề nhóm (nhà cung cấp, loại hàng)
	RowTotal = "total" // dòng cộng
)

type Row struct {
	Cells []Cell `json:"cells"`
	Kind  string `json:"kind,omitempty"`
}

// Signatures: 1 hàng chữ ký, các cột chia đều chiều ngang. Gap = khoảng trống để ký (mm).
type Signatures struct {
	Cols []SignCol `json:"cols"`
	Gap  float64   `json:"gap"`
}

type SignCol struct {
	Title []string `json:"title"`          // chức danh (in đậm, có thể nhiều dòng)
	Note  string   `json:"note,omitempty"` // "(Ký, ghi rõ họ tên)" in nghiêng
	Name  string   `json:"name,omitempty"` // họ tên in dưới chỗ ký
}

type SplitPart struct {
	Width  float64 `json:"width"` // phần chiều ngang (tổng = 1)
	Blocks []Block `json:"blocks"`
}

// --- hàm tiện dựng khối ---

func textBlock(lines ...Line) Block { return Block{Type: BlockText, Lines: lines} }

func spacer(mm float64) Block { return Block{Type: BlockSpacer, Space: mm} }

func center(text string, bold bool, size float64) Line {
	return Line{Text: text, Bold: bold, Align: "center", Size: size}
}

func num(v int64) *int64 { return &v }
