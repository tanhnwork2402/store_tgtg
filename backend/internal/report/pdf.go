package report

import (
	"bytes"
	"embed"
	"fmt"
	"math"
	"strings"

	"github.com/go-pdf/fpdf"
)

// Font Liberation Serif (giấy phép SIL OFL 1.1, cùng kích thước chữ với Times New Roman, đủ dấu tiếng Việt)
// nhúng vào file chạy để xuất PDF hoàn toàn offline.
//
//go:embed fonts/*.ttf
var fontFS embed.FS

const fontFamily = "serif"

var fontFiles = map[string]string{
	"":   "fonts/LiberationSerif-Regular.ttf",
	"B":  "fonts/LiberationSerif-Bold.ttf",
	"I":  "fonts/LiberationSerif-Italic.ttf",
	"BI": "fonts/LiberationSerif-BoldItalic.ttf",
}

const ptToMM = 0.3528

// pdfR vẽ Doc vào 1 "vùng" của trang (cả trang, hoặc nửa trang khi in 2 liên).
// Trường y là toạ độ đang viết; hết vùng thì sang trang sau (trang đã có thì viết tiếp lên trang đó).
type pdfR struct {
	f           *fpdf.Fpdf
	x, w        float64 // vùng theo chiều ngang
	top, bottom float64
	page        int
	y           float64
	base        float64 // cỡ chữ mặc định (pt)
	dry         bool    // chỉ đo chiều cao, không vẽ
	onPage      func()  // gọi khi bắt đầu 1 trang mới trong vùng (vẽ nhãn liên)
}

// RenderPDF xuất Doc ra PDF.
func RenderPDF(d *Doc) ([]byte, error) {
	orient, size := "P", "A4"
	if d.Page.Size == "A5" && !d.Page.TwoUp {
		size = "A5"
	}
	if d.Page.Landscape || d.Page.TwoUp {
		orient = "L"
	}
	f := fpdf.New(orient, "mm", size, "")
	for style, file := range fontFiles {
		b, err := fontFS.ReadFile(file)
		if err != nil {
			return nil, err
		}
		f.AddUTF8FontFromBytes(fontFamily, style, b)
	}
	f.SetAutoPageBreak(false, 0)
	f.SetCellMargin(0)
	f.SetLineWidth(0.2)
	f.SetTitle(d.Title, true)
	f.SetCreator("TGTG", true)
	pw, ph := f.GetPageSize()
	f.AddPage()

	if d.Page.TwoUp {
		half := pw / 2
		for i := 0; i < 2; i++ {
			label := ""
			if i < len(d.Page.CopyLabels) {
				label = d.Page.CopyLabels[i]
			}
			r := &pdfR{f: f, x: float64(i)*half + 8, w: half - 16, top: 13, bottom: ph - 8, page: 1, base: 10.5}
			r.onPage = func() {
				f.SetFont(fontFamily, "I", 9)
				f.SetXY(r.x, 6)
				f.CellFormat(r.w, 4, label, "", 0, "R", false, 0, "")
			}
			f.SetPage(1)
			r.y = r.top
			r.onPage()
			r.blocks(d.Blocks)
		}
		// đường cắt giữa 2 liên, trên mọi trang
		for p := 1; p <= f.PageCount(); p++ {
			f.SetPage(p)
			f.SetDashPattern([]float64{1.5, 1.5}, 0)
			f.SetLineWidth(0.1)
			f.Line(half, 4, half, ph-4)
			f.SetDashPattern([]float64{}, 0)
			f.SetLineWidth(0.2)
		}
	} else {
		left, right, base := 20.0, 12.0, 12.0
		if size == "A5" {
			left, right, base = 10, 8, 10.5
		}
		r := &pdfR{f: f, x: left, w: pw - left - right, top: 12, bottom: ph - 14, page: 1, base: base}
		r.y = r.top
		r.blocks(d.Blocks)
	}
	if n := f.PageCount(); d.PageNumbers && n > 1 {
		for p := 1; p <= n; p++ {
			f.SetPage(p)
			f.SetFont(fontFamily, "I", 9)
			f.SetXY(20, ph-10)
			f.CellFormat(40, 4, fmt.Sprintf("Trang %d/%d", p, n), "", 0, "L", false, 0, "")
		}
	}
	var buf bytes.Buffer
	if err := f.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func lineHeight(size float64) float64 { return size * ptToMM * 1.32 }

func (r *pdfR) font(bold, italic bool, size float64) {
	style := ""
	if bold {
		style += "B"
	}
	if italic {
		style += "I"
	}
	r.f.SetFont(fontFamily, style, size)
}

func (r *pdfR) size(s float64) float64 {
	if s > 0 {
		return s
	}
	return r.base
}

func pdfAlign(a string) string {
	switch a {
	case "center":
		return "C"
	case "right":
		return "R"
	}
	return "L"
}

func (r *pdfR) newPage() {
	r.page++
	if r.page > r.f.PageCount() {
		r.f.AddPage()
	} else {
		r.f.SetPage(r.page)
	}
	r.y = r.top
	if r.onPage != nil && !r.dry {
		r.onPage()
	}
}

// ensure: không đủ chỗ cho h thì sang trang (trừ khi đang ở đầu trang).
func (r *pdfR) ensure(h float64) {
	if r.dry {
		return
	}
	if r.y+h > r.bottom && r.y > r.top+0.5 {
		r.newPage()
	}
}

func (r *pdfR) text(x, y, w, h float64, s, align string) {
	if r.dry {
		return
	}
	r.f.SetXY(x, y)
	r.f.CellFormat(w, h, s, "", 0, align, false, 0, "")
}

// measure: chiều cao khối khi vẽ trong vùng rộng w (không ngắt trang).
func (r *pdfR) measure(blocks []Block, w float64) float64 {
	if r.dry { // đang đo thì không cần đo lồng (ensure bỏ qua khi dry)
		return 0
	}
	m := &pdfR{f: r.f, x: 0, w: w, top: 0, bottom: math.MaxFloat64, page: r.page, base: r.base, dry: true}
	m.blocks(blocks)
	return m.y
}

func (r *pdfR) blocks(bs []Block) {
	for _, b := range bs {
		switch b.Type {
		case BlockHeader:
			if b.Header != nil {
				r.ensure(r.measure([]Block{b}, r.w))
				r.header(b.Header)
			}
		case BlockText:
			r.lines(b.Lines, r.x, r.w, true)
		case BlockFields:
			r.fields(b.Fields)
		case BlockTable:
			if b.Table != nil {
				r.table(b.Table)
			}
		case BlockSignatures:
			if b.Signatures != nil {
				r.ensure(r.measure([]Block{b}, r.w))
				r.signatures(b.Signatures)
			}
		case BlockSplit:
			r.split(b.Split)
		case BlockSpacer:
			r.y += b.Space
		}
	}
}

// lines vẽ các dòng chữ (tự xuống dòng). breakable = được ngắt trang giữa các dòng.
func (r *pdfR) lines(ls []Line, x, w float64, breakable bool) {
	for _, l := range ls {
		size := r.size(l.Size)
		r.font(l.Bold, l.Italic, size)
		lh := lineHeight(size)
		for _, part := range r.split2(l.Text, w) {
			if breakable {
				r.ensure(lh)
			}
			r.text(x, r.y, w, lh, part, pdfAlign(l.Align))
			if l.Underline && !r.dry && part != "" {
				tw := r.f.GetStringWidth(part)
				lx := x
				switch l.Align {
				case "center":
					lx = x + (w-tw)/2
				case "right":
					lx = x + w - tw
				}
				r.f.Line(lx, r.y+lh-0.6, lx+tw, r.y+lh-0.6)
			}
			r.y += lh
		}
	}
}

// split2: tách đoạn theo \n rồi theo bề rộng.
func (r *pdfR) split2(s string, w float64) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		if para == "" {
			out = append(out, "")
			continue
		}
		out = append(out, r.f.SplitText(para, w)...)
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}

func (r *pdfR) header(h *Header) {
	type part struct {
		lines []Line
		x, w  float64
		rule  bool
	}
	var parts []part
	if len(h.Center) > 0 {
		cw := r.w * 0.4
		sw := (r.w - cw) / 2
		parts = []part{{h.Left, r.x, sw, h.RuleLeft}, {h.Center, r.x + sw, cw, false}, {h.Right, r.x + sw + cw, sw, h.RuleRight}}
	} else {
		lw := r.w * 0.42
		parts = []part{{h.Left, r.x, lw, h.RuleLeft}, {h.Right, r.x + lw, r.w - lw, h.RuleRight}}
	}
	start, end := r.y, r.y
	for _, p := range parts {
		r.y = start
		r.lines(p.lines, p.x, p.w, false)
		if p.rule && len(p.lines) > 0 {
			if !r.dry {
				rw := math.Min(p.w*0.4, 40)
				r.f.Line(p.x+(p.w-rw)/2, r.y+0.8, p.x+(p.w+rw)/2, r.y+0.8)
			}
			r.y += 2
		}
		end = math.Max(end, r.y)
	}
	r.y = end + 1
}

func (r *pdfR) fields(rows [][]Field) {
	size := r.base
	lh := lineHeight(size) + 0.8
	for _, row := range rows {
		// đo trước để không cắt 1 dòng biểu mẫu sang 2 trang
		maxLines := 1
		type cellLayout struct {
			x, w, labelW float64
			label        string
			vals         []string
		}
		cells := make([]cellLayout, 0, len(row))
		x := r.x
		for _, fd := range row {
			fw := r.w * fd.Width
			label := fd.Label + ": "
			r.font(false, false, size)
			labelW := r.f.GetStringWidth(label)
			var vals []string
			if strings.TrimSpace(fd.Value) != "" {
				r.font(true, false, size)
				vals = r.split2(fd.Value, math.Max(fw-labelW-1, 10))
			}
			if len(vals) > maxLines {
				maxLines = len(vals)
			}
			cells = append(cells, cellLayout{x, fw, labelW, label, vals})
			x += fw
		}
		r.ensure(lh * float64(maxLines))
		for _, c := range cells {
			r.font(false, false, size)
			r.text(c.x, r.y, c.labelW, lh, c.label, "L")
			if len(c.vals) == 0 { // ô trống: in dấu chấm để viết tay
				dotW := r.f.GetStringWidth(".")
				n := int((c.w - c.labelW - 1.5) / dotW)
				if n > 0 {
					r.text(c.x+c.labelW, r.y, c.w-c.labelW, lh, strings.Repeat(".", n), "L")
				}
				continue
			}
			r.font(true, false, size)
			for i, v := range c.vals {
				r.text(c.x+c.labelW, r.y+float64(i)*lh, c.w-c.labelW, lh, v, "L")
			}
		}
		r.y += lh * float64(maxLines)
	}
}

func (r *pdfR) table(t *Table) {
	size := t.FontSize
	if size == 0 {
		size = r.base - 1
	}
	var total float64
	for _, c := range t.Cols {
		total += c.Width
	}
	widths := make([]float64, len(t.Cols))
	for i, c := range t.Cols {
		widths[i] = r.w * c.Width / total
	}
	lh := lineHeight(size)
	const pad = 1.0

	type laid struct {
		x, w  float64
		lines []string
		cell  Cell
		align string
	}
	layout := func(cells []Cell, head bool) ([]laid, float64) {
		var out []laid
		x, col, maxLines := r.x, 0, 1
		for _, c := range cells {
			span := c.Span
			if span < 1 {
				span = 1
			}
			if col >= len(widths) {
				break
			}
			w := 0.0
			for k := col; k < col+span && k < len(widths); k++ {
				w += widths[k]
			}
			align := c.Align
			if align == "" && span == 1 {
				align = t.Cols[col].Align
			}
			bold, italic := c.Bold, c.Italic
			if head && t.HeadItalic {
				italic = true
			}
			r.font(bold, italic, size)
			lines := r.split2(c.Text, math.Max(w-2*pad, 2))
			if len(lines) > maxLines {
				maxLines = len(lines)
			}
			c.Bold, c.Italic = bold, italic
			out = append(out, laid{x, w, lines, c, align})
			x += w
			col += span
		}
		// ô thiếu ở cuối dòng: vẫn kẻ khung
		for ; col < len(widths); col++ {
			out = append(out, laid{x, widths[col], nil, Cell{}, ""})
			x += widths[col]
		}
		return out, float64(maxLines)*lh + 2*pad
	}
	drawRow := func(cells []laid, h float64) {
		if r.dry {
			r.y += h
			return
		}
		for _, c := range cells {
			r.f.Rect(c.x, r.y, c.w, h, "D")
			r.font(c.cell.Bold, c.cell.Italic, size)
			off := (h - float64(len(c.lines))*lh) / 2
			for i, s := range c.lines {
				r.text(c.x+pad, r.y+off+float64(i)*lh, c.w-2*pad, lh, s, pdfAlign(c.align))
			}
		}
		r.y += h
	}
	type built struct {
		cells []laid
		h     float64
	}
	var head []built
	headH := 0.0
	for _, hr := range t.Head {
		c, h := layout(hr, true)
		head = append(head, built{c, h})
		headH += h
	}
	drawHead := func() {
		for _, h := range head {
			drawRow(h.cells, h.h)
		}
	}
	first := true
	for _, row := range t.Rows {
		cells, h := layout(row.Cells, false)
		if first {
			r.ensure(headH + h) // tiêu đề cột không đứng 1 mình cuối trang
			drawHead()
			first = false
		} else if !r.dry && r.y+h > r.bottom {
			r.newPage()
			drawHead() // lặp lại tiêu đề cột ở trang mới
		}
		drawRow(cells, h)
	}
	if first {
		r.ensure(headH)
		drawHead()
	}
	r.y += 1.5
}

func (r *pdfR) signatures(s *Signatures) {
	if len(s.Cols) == 0 {
		return
	}
	cw := r.w / float64(len(s.Cols))
	start, titleEnd := r.y, r.y
	hasAny := false
	for i, c := range s.Cols {
		r.y = start
		var ls []Line
		for _, t := range c.Title {
			ls = append(ls, Line{Text: t, Bold: true, Align: "center"})
		}
		if c.Note != "" {
			ls = append(ls, Line{Text: c.Note, Italic: true, Align: "center", Size: r.base - 1.5})
		}
		r.lines(ls, r.x+float64(i)*cw, cw, false)
		titleEnd = math.Max(titleEnd, r.y)
		hasAny = hasAny || len(ls) > 0 || c.Name != ""
	}
	if !hasAny {
		r.y = start
		return
	}
	// họ tên mọi cột cùng 1 hàng, dưới chỗ ký
	nameY := titleEnd + s.Gap
	end := nameY
	for i, c := range s.Cols {
		if c.Name == "" {
			continue
		}
		r.y = nameY
		r.lines([]Line{{Text: c.Name, Bold: true, Align: "center"}}, r.x+float64(i)*cw, cw, false)
		end = math.Max(end, r.y)
	}
	r.y = end + 1
}

func (r *pdfR) split(parts []SplitPart) {
	if len(parts) == 0 {
		return
	}
	h := 0.0
	for _, p := range parts {
		h = math.Max(h, r.measure(p.Blocks, r.w*p.Width-4))
	}
	r.ensure(h)
	start, x0, w0 := r.y, r.x, r.w
	x := r.x
	const gutter = 4.0 // khoảng cách giữa các phần
	for i, p := range parts {
		pw := w0 * p.Width
		r.y, r.x, r.w = start, x, pw
		if i < len(parts)-1 {
			r.w = pw - gutter
		}
		r.blocks(p.Blocks)
		x += pw
	}
	r.x, r.w = x0, w0
	r.y = start + h
}
