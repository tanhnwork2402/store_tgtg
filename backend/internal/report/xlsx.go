package report

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

// Excel không có "vùng" như PDF nên mọi khối được đặt lên 1 lưới cột chung:
// lưới = hợp mọi ranh giới cột của các khối (cột bảng, ô biểu mẫu, phần đầu trang, cột chữ ký...),
// mỗi ô của khối là 1 vùng gộp (merge) trên lưới đó. Nhờ vậy bố cục giống bản in và ô số vẫn là số.

const (
	sheetName  = "Báo cáo"
	xlsxFont   = "Times New Roman"
	mmToPt     = 2.835
	charPerMM  = 0.53 // độ rộng cột Excel (đơn vị ký tự) trên 1 mm giấy
	numFmtInt  = "#,##0"
	gridEps    = 0.004
	xlsxBaseSz = 12.0
)

type xlsxW struct {
	f       *excelize.File
	grid    []float64 // ranh giới cột (0..1)
	off     int       // cột bắt đầu (0-based) của bản đang vẽ (2 liên đặt cạnh nhau)
	widthMM float64   // bề rộng vùng in
	base    float64
	styles  map[string]int
	heights map[int]float64
	titles  [2]int // dòng tiêu đề bảng đầu tiên (để lặp lại khi in)
}

// RenderXLSX xuất Doc ra Excel.
func RenderXLSX(d *Doc) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", sheetName); err != nil {
		return nil, err
	}
	_ = f.SetDefaultFont(xlsxFont)
	widthMM, base := 178.0, xlsxBaseSz
	if d.Page.TwoUp || d.Page.Size == "A5" {
		widthMM, base = 132, 10.5
	}
	w := &xlsxW{f: f, widthMM: widthMM, base: base, styles: map[string]int{}, heights: map[int]float64{}}
	w.grid = gridOf(d.Blocks)
	cols := len(w.grid) - 1

	copies := 1
	if d.Page.TwoUp {
		copies = 2
	}
	for c := 0; c < copies; c++ {
		w.off = c * (cols + 1) // chừa 1 cột trống giữa 2 liên
		row := 1
		if d.Page.TwoUp && c < len(d.Page.CopyLabels) {
			w.put(row, 0, 1, d.Page.CopyLabels[c], nil, w.style(cellStyle{italic: true, align: "right", size: 9}))
			row++
		}
		w.blocks(d.Blocks, 0, 1, &row)
		for k := 0; k < cols; k++ {
			name, _ := excelize.ColumnNumberToName(w.off + k + 1)
			_ = f.SetColWidth(sheetName, name, name, math.Max((w.grid[k+1]-w.grid[k])*widthMM*charPerMM, 0.6))
		}
	}
	if d.Page.TwoUp {
		name, _ := excelize.ColumnNumberToName(cols + 1)
		_ = f.SetColWidth(sheetName, name, name, 3)
	}
	for r, h := range w.heights {
		_ = f.SetRowHeight(sheetName, r, h)
	}

	size, orient := 9, "portrait" // 9 = A4, 11 = A5
	if d.Page.Size == "A5" && !d.Page.TwoUp {
		size = 11
	}
	if d.Page.Landscape || d.Page.TwoUp {
		orient = "landscape"
	}
	one, zero, yes := 1, 0, true
	_ = f.SetPageLayout(sheetName, &excelize.PageLayoutOptions{Size: &size, Orientation: &orient, FitToWidth: &one, FitToHeight: &zero})
	_ = f.SetSheetProps(sheetName, &excelize.SheetPropsOptions{FitToPage: &yes})
	ml, mr, mt, mb := 0.75, 0.45, 0.5, 0.55
	_ = f.SetPageMargins(sheetName, &excelize.PageLayoutMarginsOptions{Left: &ml, Right: &mr, Top: &mt, Bottom: &mb})
	if d.PageNumbers {
		_ = f.SetHeaderFooter(sheetName, &excelize.HeaderFooterOptions{OddFooter: "&L&\"Times New Roman,Italic\"&9Trang &P/&N"})
	}
	if w.titles[0] > 0 && !d.Page.TwoUp {
		_ = f.SetDefinedName(&excelize.DefinedName{Name: "_xlnm.Print_Titles", Scope: sheetName,
			RefersTo: fmt.Sprintf("'%s'!$%d:$%d", sheetName, w.titles[0], w.titles[1])})
	}
	_ = f.SetSheetView(sheetName, 0, &excelize.ViewOptions{ShowGridLines: new(bool)})
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// --- lưới cột ---

func gridOf(blocks []Block) []float64 {
	set := []float64{0, 1}
	collectBounds(blocks, 0, 1, &set)
	sort.Float64s(set)
	out := []float64{set[0]}
	for _, v := range set[1:] {
		if v-out[len(out)-1] > gridEps {
			out = append(out, v)
		}
	}
	out[len(out)-1] = 1
	return out
}

func collectBounds(blocks []Block, x0, w float64, set *[]float64) {
	add := func(frac float64) { *set = append(*set, x0+w*frac) }
	for _, b := range blocks {
		switch b.Type {
		case BlockHeader:
			if b.Header == nil {
				continue
			}
			if len(b.Header.Center) > 0 {
				add(0.3)
				add(0.7)
			} else {
				add(0.42)
			}
		case BlockFields:
			for _, row := range b.Fields {
				acc := 0.0
				for _, fd := range row {
					acc += fd.Width
					add(math.Min(acc, 1))
				}
			}
		case BlockTable:
			if b.Table == nil {
				continue
			}
			total := 0.0
			for _, c := range b.Table.Cols {
				total += c.Width
			}
			acc := 0.0
			for _, c := range b.Table.Cols {
				acc += c.Width
				add(acc / total)
			}
		case BlockSignatures:
			if b.Signatures != nil {
				n := len(b.Signatures.Cols)
				for i := 1; i < n; i++ {
					add(float64(i) / float64(n))
				}
			}
		case BlockSplit:
			acc := 0.0
			for _, p := range b.Split {
				collectBounds(p.Blocks, x0+w*acc, w*p.Width, set)
				acc += p.Width
				add(acc)
			}
		}
	}
}

// cols: vùng [a, b] (tỷ lệ) => cột đầu, cột cuối (0-based, đã cộng off).
func (w *xlsxW) cols(a, b float64) (int, int) {
	idx := func(v float64) int {
		best, bd := 0, math.MaxFloat64
		for i, g := range w.grid {
			if d := math.Abs(g - v); d < bd {
				best, bd = i, d
			}
		}
		return best
	}
	c1, c2 := idx(a), idx(b)-1
	if c2 < c1 {
		c2 = c1
	}
	return w.off + c1, w.off + c2
}

// --- kiểu ô ---

type cellStyle struct {
	bold, italic, underline bool
	align                   string
	size                    float64
	border, number, wrap    bool
	valign                  string
}

func (w *xlsxW) style(s cellStyle) int {
	if s.size == 0 {
		s.size = w.base
	}
	key := fmt.Sprintf("%+v", s)
	if id, ok := w.styles[key]; ok {
		return id
	}
	st := &excelize.Style{
		Font:      &excelize.Font{Bold: s.bold, Italic: s.italic, Size: s.size, Family: xlsxFont},
		Alignment: &excelize.Alignment{Horizontal: s.align, Vertical: "center", WrapText: true},
	}
	if s.valign != "" {
		st.Alignment.Vertical = s.valign
	}
	if s.align == "" {
		st.Alignment.Horizontal = "left"
	}
	if s.underline {
		st.Font.Underline = "single"
	}
	if s.border {
		for _, side := range []string{"left", "right", "top", "bottom"} {
			st.Border = append(st.Border, excelize.Border{Type: side, Color: "000000", Style: 1})
		}
	}
	if s.number {
		f := numFmtInt
		st.CustomNumFmt = &f
	}
	id, err := w.f.NewStyle(st)
	if err != nil {
		return 0
	}
	w.styles[key] = id
	return id
}

func cellName(col, row int) string {
	n, _ := excelize.CoordinatesToCellName(col+1, row)
	return n
}

// put ghi 1 ô gộp từ cột c1 tới c2 (0-based, đã gồm off).
func (w *xlsxW) put(row, c1, c2 int, text string, numVal *int64, style int) {
	a, b := cellName(c1, row), cellName(c2, row)
	if c2 > c1 {
		_ = w.f.MergeCell(sheetName, a, b)
	}
	if numVal != nil {
		_ = w.f.SetCellValue(sheetName, a, *numVal)
	} else if text != "" {
		_ = w.f.SetCellValue(sheetName, a, text)
	}
	_ = w.f.SetCellStyle(sheetName, a, b, style)
}

// need: ước lượng chiều cao dòng (pt) cho chữ dài trong ô rộng c1..c2.
func (w *xlsxW) need(row, c1, c2 int, text string, size float64) {
	width := 0.0
	for c := c1; c <= c2; c++ {
		k := c - w.off
		if k >= 0 && k < len(w.grid)-1 {
			width += (w.grid[k+1] - w.grid[k]) * w.widthMM
		}
	}
	if size == 0 {
		size = w.base
	}
	charMM := size * 0.19 // bề rộng trung bình 1 ký tự Times (mm)
	lines := 0
	for _, para := range strings.Split(text, "\n") {
		n := math.Ceil(float64(utf8.RuneCountInString(para)) * charMM / math.Max(width-1.5, 3))
		lines += int(math.Max(n, 1))
	}
	h := float64(lines)*size*1.3 + 2
	if h > w.heights[row] {
		w.heights[row] = h
	}
}

func (w *xlsxW) gap(row int, mm float64) {
	if h := mm * mmToPt; h > w.heights[row] {
		w.heights[row] = h
	}
}

// --- các khối ---

func (w *xlsxW) blocks(bs []Block, x0, xw float64, row *int) {
	for _, b := range bs {
		switch b.Type {
		case BlockHeader:
			if b.Header != nil {
				w.header(b.Header, x0, xw, row)
			}
		case BlockText:
			for _, l := range b.Lines {
				w.line(l, x0, xw, *row)
				*row++
			}
		case BlockFields:
			w.fields(b.Fields, x0, xw, row)
		case BlockTable:
			if b.Table != nil {
				w.table(b.Table, x0, xw, row)
			}
		case BlockSignatures:
			if b.Signatures != nil {
				w.signatures(b.Signatures, x0, xw, row)
			}
		case BlockSplit:
			start, end := *row, *row
			acc := 0.0
			for _, p := range b.Split {
				r := start
				w.blocks(p.Blocks, x0+xw*acc, xw*p.Width, &r)
				acc += p.Width
				if r > end {
					end = r
				}
			}
			*row = end
		case BlockSpacer:
			if b.Space >= 2 {
				w.gap(*row, b.Space)
				*row++
			}
		}
	}
}

func (w *xlsxW) line(l Line, a, width float64, row int) {
	c1, c2 := w.cols(a, a+width)
	st := w.style(cellStyle{bold: l.Bold, italic: l.Italic, underline: l.Underline, align: l.Align, size: l.Size})
	w.put(row, c1, c2, l.Text, nil, st)
	w.need(row, c1, c2, l.Text, l.Size)
}

func (w *xlsxW) header(h *Header, x0, xw float64, row *int) {
	type part struct {
		lines []Line
		a, b  float64
	}
	parts := []part{{h.Left, 0, 0.42}, {h.Right, 0.42, 1}}
	if len(h.Center) > 0 {
		parts = []part{{h.Left, 0, 0.3}, {h.Center, 0.3, 0.7}, {h.Right, 0.7, 1}}
	}
	end := *row
	for _, p := range parts {
		r := *row
		for _, l := range p.lines {
			w.line(l, x0+xw*p.a, xw*(p.b-p.a), r)
			r++
		}
		if r > end {
			end = r
		}
	}
	*row = end
}

func (w *xlsxW) fields(rows [][]Field, x0, xw float64, row *int) {
	for _, fr := range rows {
		acc := 0.0
		for _, fd := range fr {
			c1, c2 := w.cols(x0+xw*acc, x0+xw*math.Min(acc+fd.Width, 1))
			acc += fd.Width
			text := fd.Label + ": " + fd.Value
			if strings.TrimSpace(fd.Value) == "" {
				text = fd.Label + ": ................"
			}
			w.put(*row, c1, c2, text, nil, w.style(cellStyle{}))
			w.need(*row, c1, c2, text, 0)
		}
		*row++
	}
}

func (w *xlsxW) table(t *Table, x0, xw float64, row *int) {
	total := 0.0
	for _, c := range t.Cols {
		total += c.Width
	}
	bounds := []float64{x0}
	acc := 0.0
	for _, c := range t.Cols {
		acc += c.Width
		bounds = append(bounds, x0+xw*acc/total)
	}
	size := t.FontSize
	if size == 0 {
		size = w.base - 1
	}
	emit := func(cells []Cell, head bool) {
		col := 0
		for _, c := range cells {
			if col >= len(t.Cols) {
				break
			}
			span := c.Span
			if span < 1 {
				span = 1
			}
			end := col + span
			if end > len(t.Cols) {
				end = len(t.Cols)
			}
			c1, c2 := w.cols(bounds[col], bounds[end])
			align := c.Align
			if align == "" && span == 1 {
				align = t.Cols[col].Align
			}
			st := w.style(cellStyle{bold: c.Bold, italic: c.Italic || (head && t.HeadItalic), align: align, size: size,
				border: true, number: c.Num != nil})
			w.put(*row, c1, c2, c.Text, c.Num, st)
			w.need(*row, c1, c2, c.Text, size)
			col = end
		}
		for ; col < len(t.Cols); col++ { // ô thiếu: vẫn kẻ khung
			c1, c2 := w.cols(bounds[col], bounds[col+1])
			w.put(*row, c1, c2, "", nil, w.style(cellStyle{border: true, size: size}))
		}
		*row++
	}
	if w.titles[0] == 0 && len(t.Head) > 0 {
		w.titles = [2]int{*row, *row + len(t.Head) - 1}
	}
	for _, h := range t.Head {
		emit(h, true)
	}
	for _, r := range t.Rows {
		emit(r.Cells, false)
	}
}

func (w *xlsxW) signatures(s *Signatures, x0, xw float64, row *int) {
	n := len(s.Cols)
	if n == 0 {
		return
	}
	lines := 0
	for _, c := range s.Cols {
		k := len(c.Title)
		if c.Note != "" {
			k++
		}
		lines = max(lines, k)
	}
	start := *row
	for i, c := range s.Cols {
		a, b := x0+xw*float64(i)/float64(n), x0+xw*float64(i+1)/float64(n)
		r := start
		for _, t := range c.Title {
			w.line(Line{Text: t, Bold: true, Align: "center"}, a, b-a, r)
			r++
		}
		if c.Note != "" {
			w.line(Line{Text: c.Note, Italic: true, Align: "center", Size: w.base - 1.5}, a, b-a, r)
		}
		if c.Name != "" {
			w.line(Line{Text: c.Name, Bold: true, Align: "center"}, a, b-a, start+lines+1)
		}
	}
	w.gap(start+lines, s.Gap)
	*row = start + lines + 2
}
