package str

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	html "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// MarkdownOptions controls Str::markdown and Str::inlineMarkdown.
// For example, MarkdownOptions{HTMLInput: "strip", SoftBreak: " "} strips raw HTML.
type MarkdownOptions struct {
	// HTMLInput is the Str::markdown raw HTML policy: "allow", "escape", or "strip".
	HTMLInput string
	// AllowUnsafeLinks opts into Str::markdown links with unsafe schemes.
	AllowUnsafeLinks bool
	// SoftBreak is the literal Str::markdown soft line break, for example "\n".
	SoftBreak string
}

var markdownDefaults = MarkdownOptions{"allow", true, "\n"}
var tagFilter = regexp.MustCompile(`(?i)</?(?:title|textarea|style|xmp|iframe|noembed|noframes|script|plaintext)(?:[\s/>]|$)`)

type markdownRenderer struct {
	opt    MarkdownOptions
	inline bool
	writer html.Writer
}

func (r markdownRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindText, r.renderText)
	reg.Register(extast.KindTaskCheckBox, r.taskBox)
	reg.Register(ast.KindRawHTML, r.rawHTML)
	reg.Register(ast.KindHTMLBlock, r.rawHTML)
	reg.Register(ast.KindLink, r.renderLink)
	reg.Register(ast.KindImage, r.renderImage)
	reg.Register(ast.KindAutoLink, r.renderAutoLink)
	reg.Register(kindBareAutoLink, r.renderBareAutoLink)
	if r.inline {
		reg.Register(ast.KindParagraph, r.inlineParagraph)
	}
}
func (r markdownRenderer) renderText(w util.BufWriter, source []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if !enter {
		return ast.WalkContinue, nil
	}
	t := node.(*ast.Text)
	seg := t.Segment
	if t.IsRaw() {
		r.writer.RawWrite(w, seg.Value(source))
	} else {
		v := seg.Value(source)
		last := node.NextSibling()
		for last != nil {
			next, ok := last.(*ast.Text)
			if !ok || next.Segment.Len() != 0 {
				break
			}
			last = last.NextSibling()
		}
		following, hasFollowing := node.NextSibling().(*ast.Text)
		var hardTabs []byte
		if t.HardLineBreak() {
			hardTabs = trailingLineBreakTabs(source, seg.Stop, true)
		}
		followHard := hasFollowing && following.HardLineBreak() && following.Segment.Len() == 0 && len(trailingLineBreakTabs(source, following.Segment.Stop, true)) == 0
		if (t.HardLineBreak() && len(hardTabs) == 0) || followHard {
			v = bytes.TrimRight(v, " ")
		} else if last == nil && node.Parent() != nil && node.Parent().Kind() == ast.KindHeading {
			v = bytes.TrimRight(v, " \t")
		}
		r.writer.Write(w, v)
		if t.HardLineBreak() {
			if len(hardTabs) > 0 {
				_, _ = w.Write(hardTabs)
			}
			_, _ = w.WriteString("<br />\n")
		} else if t.SoftLineBreak() {
			if tabs := trailingLineBreakTabs(source, seg.Stop, false); len(tabs) > 0 {
				_, _ = w.Write(tabs)
			}
			_, _ = w.WriteString(r.opt.SoftBreak)
		}
	}
	return ast.WalkContinue, nil
}
func trailingLineBreakTabs(source []byte, stop int, hard bool) []byte {
	i := stop
	for i < len(source) && (source[i] == ' ' || source[i] == '\t') {
		i++
	}
	if i >= len(source) || source[i] != '\n' {
		return nil
	}
	gap := source[stop:i]
	if hard {
		return bytes.TrimRight(gap, " ")
	}
	// Soft line breaks trim ASCII spaces before LF while preserving tabs.
	if bytes.IndexByte(gap, '\t') < 0 {
		return nil
	}
	return bytes.TrimRight(gap, " ")
}
func (r markdownRenderer) inlineParagraph(w util.BufWriter, _ []byte, _ ast.Node, enter bool) (ast.WalkStatus, error) {
	if !enter {
		_, _ = w.WriteString("\n")
	}
	return ast.WalkContinue, nil
}
func (r markdownRenderer) rawHTML(w util.BufWriter, source []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if !enter {
		return ast.WalkContinue, nil
	}
	var raw bytes.Buffer
	block := false
	switch h := node.(type) {
	case *ast.RawHTML:
		for i := 0; i < h.Segments.Len(); i++ {
			line := h.Segments.At(i)
			raw.Write(line.Value(source))
		}
	case *ast.HTMLBlock:
		block = true
		for i := 0; i < h.Lines().Len(); i++ {
			line := h.Lines().At(i)
			raw.Write(line.Value(source))
		}
		if h.HasClosure() {
			line := h.ClosureLine
			raw.Write(line.Value(source))
		}
	}
	switch r.opt.HTMLInput {
	case "strip":
		if block && (node.PreviousSibling() != nil || node.NextSibling() != nil) {
			_ = w.WriteByte('\n')
		}
	case "escape":
		escaped := escapeRawHTML(raw.String())
		_, _ = w.WriteString(escaped)
		if block && !strings.HasSuffix(escaped, "\n") {
			_ = w.WriteByte('\n')
		}
	default:
		str := tagFilter.ReplaceAllStringFunc(raw.String(), func(hit string) string { return "&lt;" + hit[1:] })
		_, _ = w.WriteString(str)
		if block && !strings.HasSuffix(str, "\n") {
			_ = w.WriteByte('\n')
		}
	}
	return ast.WalkContinue, nil
}
func (r markdownRenderer) safe(url string) bool {
	if r.opt.AllowUnsafeLinks {
		return true
	}
	u := lowerBytes(strings.TrimLeftFunc(strings.NewReplacer("\t", "", "\r", "", "\n", "").Replace(url), func(r rune) bool { return r <= ' ' }))
	sch, tail, _ := strings.Cut(u, ":")
	switch sch {
	case "javascript", "vbscript", "file":
		return false
	case "data":
		for _, f := range []string{"png", "gif", "jpeg", "webp"} {
			if strings.HasPrefix(tail, "image/"+f) {
				return true
			}
		}
		return false
	}
	return true
}
func writeURL(w util.BufWriter, s string, encodeUnicode bool) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '&':
			_, _ = w.WriteString("&amp;")
		case c == '%' && i+2 < len(s) && hexByte(s[i+1]) && hexByte(s[i+2]), alnumByte(c), strings.IndexByte("~!@#$*()-_=+;:,./?'", c) >= 0, c >= 128 && !encodeUnicode:
			_ = w.WriteByte(c)
		default:
			_, _ = fmt.Fprintf(w, "%%%02X", c)
		}
	}
}
func (r markdownRenderer) writeTitle(w util.BufWriter, title []byte) {
	if len(title) != 0 {
		_, _ = w.WriteString(` title="`)
		r.writer.Write(w, title)
		_ = w.WriteByte('"')
	}
}
func resolvedURL(s []byte) string {
	return string(util.ResolveNumericReferences(util.ResolveEntityNames(util.UnescapePunctuations(s))))
}
func (r markdownRenderer) renderLink(w util.BufWriter, _ []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	n := node.(*ast.Link)
	if !enter {
		_, _ = w.WriteString("</a>")
		return ast.WalkContinue, nil
	}
	url := resolvedURL(n.Destination)
	_, _ = w.WriteString("<a")
	if r.safe(url) {
		_, _ = w.WriteString(` href="`)
		writeURL(w, url, true)
		_ = w.WriteByte('"')
	}
	r.writeTitle(w, n.Title)
	_ = w.WriteByte('>')
	return ast.WalkContinue, nil
}
func (r markdownRenderer) renderImage(w util.BufWriter, source []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if !enter {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.Image)
	url := resolvedURL(n.Destination)
	_, _ = w.WriteString(`<img src="`)
	if r.safe(url) {
		writeURL(w, url, true)
	}
	_, _ = w.WriteString(`" alt="`)
	_ = ast.Walk(n, func(child ast.Node, enter bool) (ast.WalkStatus, error) {
		if !enter {
			return ast.WalkContinue, nil
		}
		switch t := child.(type) {
		case *ast.Text:
			seg := t.Segment
			if t.IsRaw() {
				r.writer.RawWrite(w, seg.Value(source))
			} else {
				r.writer.Write(w, seg.Value(source))
			}
			if t.SoftLineBreak() || t.HardLineBreak() {
				if tabs := trailingLineBreakTabs(source, seg.Stop, t.HardLineBreak()); len(tabs) > 0 {
					_, _ = w.Write(tabs)
				}
				_ = w.WriteByte('\n')
			}
		case *ast.RawHTML:
			for i := 0; i < t.Segments.Len(); i++ {
				seg := t.Segments.At(i)
				r.writer.RawWrite(w, seg.Value(source))
			}
		case *ast.AutoLink:
			r.writer.RawWrite(w, t.Label(source))
		}
		return ast.WalkContinue, nil
	})
	_ = w.WriteByte('"')
	r.writeTitle(w, n.Title)
	_, _ = w.WriteString(" />")
	return ast.WalkSkipChildren, nil
}
func (r markdownRenderer) renderAutoLink(w util.BufWriter, source []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if !enter {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.AutoLink)
	url := string(n.URL(source))
	label := n.Label(source)
	if n.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(lowerBytes(url), "mailto:") {
		url = "mailto:" + url
	}
	_, _ = w.WriteString("<a")
	if r.safe(url) {
		_, _ = w.WriteString(` href="`)
		writeURL(w, url, true)
		_ = w.WriteByte('"')
	}
	_ = w.WriteByte('>')
	r.writer.RawWrite(w, label)
	_, _ = w.WriteString("</a>")
	return ast.WalkContinue, nil
}
func escapeRawHTML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func markdownEngine(opt MarkdownOptions, inline bool) goldmark.Markdown {
	defaults := []goldmark.Option{
		goldmark.WithExtensions(markdownTable{}, bareLinks{}, matchedStrike{}, extension.TaskList),
		goldmark.WithRendererOptions(html.WithXHTML(), renderer.WithNodeRenderers(util.Prioritized(markdownRenderer{opt, inline, html.NewWriter()}, 100))),
	}
	if inline {
		defaults = append(defaults, goldmark.WithParser(parser.NewParser(
			parser.WithBlockParsers(util.Prioritized(parser.NewParagraphParser(), 1000)),
			parser.WithInlineParsers(parser.DefaultInlineParsers()...),
			parser.WithParagraphTransformers(parser.DefaultParagraphTransformers()...),
		)))
	}
	return goldmark.New(defaults...)
}
func renderMarkdown(input string, opt MarkdownOptions, inline bool) string {
	input = strings.TrimPrefix(input, "\ufeff")
	input = strings.ReplaceAll(input, "\x00", "�")
	input = strings.ReplaceAll(strings.ReplaceAll(input, "\r\n", "\n"), "\r", "\n")
	if inline {
		lines := strings.Split(input, "\n")
		for i := range lines {
			lines[i] = strings.TrimLeft(lines[i], " \t")
		}
		input = strings.Join(lines, "\n")
	}
	engine := markdownEngine(opt, inline)
	source := []byte(input)
	root := engine.Parser().Parse(text.NewReader(source))
	var out bytes.Buffer
	if inline {
		for node := root.FirstChild(); node != nil; node = node.NextSibling() {
			var b bytes.Buffer
			_ = engine.Renderer().Render(&b, source, node)
			s := b.String()
			if node.Kind() == extast.KindTable {
				s = strings.TrimSuffix(s, "\n")
			}
			if s == "\n" || s == "" {
				continue
			}
			if out.Len() > 0 {
				out.WriteByte('\n')
			}
			out.WriteString(s)
		}
	} else {
		_ = engine.Renderer().Render(&out, source, root)
	}
	return out.String()
}

// Markdown implements Str::markdown. For example, Markdown("**hi**") returns "<p><strong>hi</strong></p>\n".
func Markdown(s string, options ...MarkdownOptions) string {
	return renderMarkdown(s, arg(options, markdownDefaults), false)
}

// InlineMarkdown implements Str::inlineMarkdown. For example, InlineMarkdown("**hi**") returns "<strong>hi</strong>\n".
func InlineMarkdown(s string, options ...MarkdownOptions) string {
	return renderMarkdown(s, arg(options, markdownDefaults), true)
}

type markdownTable struct{}

func (markdownTable) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithParagraphTransformers(util.Prioritized(tableWithPipes{}, 200)))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(extension.NewTableHTMLRenderer(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)), 500)))
}

var (
	tableDelimLeft   = regexp.MustCompile(`^\s*:\-+\s*$`)
	tableDelimRight  = regexp.MustCompile(`^\s*\-+:\s*$`)
	tableDelimCenter = regexp.MustCompile(`^\s*:\-+:\s*$`)
	tableDelimNone   = regexp.MustCompile(`^\s*\-+\s*$`)
)

type tableWithPipes struct{}

func isTableDelimiterLine(bs []byte) bool {
	if w, _ := util.IndentWidth(bs, 0); w > 3 {
		return false
	}
	allDash := true
	for _, b := range bs {
		if b != '-' {
			allDash = false
		}
		if !(util.IsSpace(b) || b == '-' || b == '|' || b == ':') {
			return false
		}
	}
	return !allDash
}

func parseTableDelimiter(segment text.Segment, source []byte) []extast.Alignment {
	line := segment.Value(source)
	if !isTableDelimiterLine(line) {
		return nil
	}
	cols := bytes.Split(line, []byte{'|'})
	if util.IsBlank(cols[0]) {
		cols = cols[1:]
	}
	if len(cols) > 0 && util.IsBlank(cols[len(cols)-1]) {
		cols = cols[:len(cols)-1]
	}
	if len(cols) == 0 {
		return nil
	}
	alignments := make([]extast.Alignment, 0, len(cols))
	for _, col := range cols {
		switch {
		case tableDelimLeft.Match(col):
			alignments = append(alignments, extast.AlignLeft)
		case tableDelimRight.Match(col):
			alignments = append(alignments, extast.AlignRight)
		case tableDelimCenter.Match(col):
			alignments = append(alignments, extast.AlignCenter)
		case tableDelimNone.Match(col):
			alignments = append(alignments, extast.AlignNone)
		default:
			return nil
		}
	}
	return alignments
}

func splitTableRowSegments(segment text.Segment, source []byte) []text.Segment {
	segment = segment.TrimLeftSpace(source)
	segment = segment.TrimRightSpace(source)
	line := segment.Value(source)
	pos := 0
	limit := len(line)
	if limit > 0 && line[pos] == '|' {
		pos++
	}
	if limit > pos && line[limit-1] == '|' && (limit-1 == pos || line[limit-2] != '\\') {
		limit--
	}
	var cells []text.Segment
	for pos < limit {
		closure := pos
		for closure < limit {
			if line[closure] == '|' && (closure == pos || line[closure-1] != '\\') {
				break
			}
			closure++
		}
		seg := text.NewSegment(segment.Start+pos, segment.Start+closure)
		seg = seg.TrimLeftSpace(source)
		seg = seg.TrimRightSpace(source)
		cells = append(cells, seg)
		pos = closure + 1
	}
	return cells
}

// unescapeTableCellPipes strips one backslash immediately before each pipe
// inside a validated table cell, matching League CommonMark's table row parser.
// The cell strictly shrinks or stays the same length within its own byte range.
func unescapeTableCellPipes(seg text.Segment, source []byte) text.Segment {
	w := seg.Start
	for r := seg.Start; r < seg.Stop; r++ {
		if source[r] == '\\' && r+1 < seg.Stop && source[r+1] == '|' {
			source[w] = '|'
			w++
			r++
			continue
		}
		source[w] = source[r]
		w++
	}
	for k := w; k < seg.Stop; k++ {
		source[k] = ' '
	}
	seg.Stop = w
	return seg
}

func buildTableRow(cells []text.Segment, alignments []extast.Alignment, source []byte) *extast.TableRow {
	row := extast.NewTableRow(alignments)
	for i := 0; i < len(alignments); i++ {
		cell := extast.NewTableCell()
		cell.Alignment = alignments[i]
		if i < len(cells) {
			seg := unescapeTableCellPipes(cells[i], source)
			if seg.Len() > 0 {
				cell.Lines().Append(seg)
			}
		}
		row.AppendChild(row, cell)
	}
	return row
}

func (tableWithPipes) Transform(n *ast.Paragraph, r text.Reader, _ parser.Context) {
	lines := n.Lines()
	if lines.Len() < 2 {
		return
	}
	source := r.Source()
	for i := 1; i < lines.Len(); i++ {
		line := lines.At(i)
		prev := lines.At(i - 1)
		if bytes.IndexByte(line.Value(source), '|') < 0 && bytes.IndexByte(prev.Value(source), '|') < 0 {
			continue
		}
		alignments := parseTableDelimiter(line, source)
		if alignments == nil {
			continue
		}
		headerCells := splitTableRowSegments(prev, source)
		if len(headerCells) != len(alignments) {
			return
		}
		table := extast.NewTable()
		table.Alignments = alignments
		table.AppendChild(table, extast.NewTableHeader(buildTableRow(headerCells, alignments, source)))
		for j := i + 1; j < lines.Len(); j++ {
			rowCells := splitTableRowSegments(lines.At(j), source)
			table.AppendChild(table, buildTableRow(rowCells, alignments, source))
		}
		n.Lines().SetSliced(0, i-1)
		n.Parent().InsertAfter(n.Parent(), n, table)
		if n.Lines().Len() == 0 {
			n.Parent().RemoveChild(n.Parent(), n)
		} else {
			last := n.Lines().At(i - 2)
			last.Stop = last.Stop - 1
			n.Lines().Set(i-2, last)
		}
		return
	}
}

func (r markdownRenderer) taskBox(w util.BufWriter, _ []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if enter {
		_, _ = w.WriteString("<input ")
		if node.(*extast.TaskCheckBox).IsChecked {
			_, _ = w.WriteString(`checked="" `)
		}
		_, _ = w.WriteString(`disabled="" type="checkbox"> `)
	}
	return ast.WalkContinue, nil
}

type matchedStrike struct{}

func (matchedStrike) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithInlineParsers(util.Prioritized(strikeParser{}, 500)))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(extension.NewStrikethroughHTMLRenderer(), 500)))
}

type strikeDelimiter struct{}

func (strikeDelimiter) IsDelimiter(b byte) bool { return b == '~' }
func (strikeDelimiter) CanOpenCloser(a, b *parser.Delimiter) bool {
	return a.Char == b.Char && a.OriginalLength == b.OriginalLength
}
func (strikeDelimiter) OnMatch(int) ast.Node { return extast.NewStrikethrough() }

type strikeParser struct{}

func (strikeParser) Trigger() []byte                                  { return []byte{'~'} }
func (strikeParser) CloseBlock(ast.Node, text.Reader, parser.Context) {}
func (strikeParser) Parse(_ ast.Node, r text.Reader, pc parser.Context) ast.Node {
	before := r.PrecendingCharacter()
	line, seg := r.PeekLine()
	d := parser.ScanDelimiter(line, before, 1, strikeDelimiter{})
	if d == nil || d.OriginalLength > 2 || before == '~' {
		return nil
	}
	d.Segment = seg.WithStop(seg.Start + d.OriginalLength)
	r.Advance(d.OriginalLength)
	pc.PushDelimiter(d)
	return d
}

type bareAutoLink struct {
	ast.BaseInline
	segment text.Segment
	prefix  string
}

var kindBareAutoLink = ast.NewNodeKind("LaravelBareAutoLink")

func (*bareAutoLink) Kind() ast.NodeKind { return kindBareAutoLink }
func (n *bareAutoLink) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Text": string(n.segment.Value(source))}, nil)
}

type bareLinks struct{}

func (bareLinks) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(parser.WithInlineParsers(util.Prioritized(bareLinkParser{}, 450)))
}

type bareLinkParser struct{}

func (bareLinkParser) Trigger() []byte {
	// In Goldmark, ' ' triggers on any whitespace as well as line heads.
	return []byte{' ', '(', ':', '/', '*', '_', '~'}
}
func (bareLinkParser) CloseBlock(ast.Node, text.Reader, parser.Context) {}

var bareEmail = regexp.MustCompile(`^[a-zA-Z0-9._+\-]+@[a-zA-Z0-9_\-]+\.[a-zA-Z0-9._\-]+`)

func isAutolinkLineHead(parent ast.Node, source []byte, start int) bool {
	if start == 0 {
		return true
	}
	prev := source[start-1]
	if prev == '\n' || prev == '\r' {
		return true
	}
	if parent.LastChild() == nil {
		switch parent.Kind() {
		case ast.KindParagraph, ast.KindHeading, ast.KindTextBlock, extast.KindTableCell:
			return true
		}
	}
	return false
}

func (bareLinkParser) Parse(parent ast.Node, r text.Reader, pc parser.Context) ast.Node {
	if pc.IsInLinkLabel() {
		return nil
	}
	line, seg := r.PeekLine()
	if len(line) == 0 {
		return nil
	}
	source := r.Source()
	skip := 0
	urlOK := true
	emailOK := true
	c := line[0]
	switch c {
	case ' ', '\t', '(':
		skip = 1
	case ':', '/':
		skip = 1
		urlOK = false
	case '_':
		// At a line/cell head, allow an email beginning with '_' (such as _A_@_.A)
		// before Emphasis claims the leading underscore.
		if isAutolinkLineHead(parent, source, seg.Start) {
			if n := scanBareEmail(string(line)); n > 0 {
				r.Advance(n)
				return &bareAutoLink{segment: text.NewSegment(seg.Start, seg.Start+n), prefix: "mailto:"}
			}
		}
		return nil
	case '*', '~':
		// Let Emphasis/Strikethrough handle their delimiters; only match if followed
		// immediately by a bare link after a non-emphasis delimiter is not needed here.
		return nil
	default:
		if !isAutolinkLineHead(parent, source, seg.Start) {
			prev := source[seg.Start-1]
			switch prev {
			case ' ', '\t', '\n', '\r', '(', '*', '_', '~':
			case ':', '/':
				urlOK = false
			default:
				return nil
			}
		}
	}
	body := string(line[skip:])
	if len(body) == 0 {
		return nil
	}
	count, prefix := bareLinkExtent(body, urlOK, emailOK)
	if count == 0 {
		return nil
	}
	if skip != 0 {
		ast.MergeOrAppendTextSegment(parent, seg.WithStop(seg.Start+skip))
	}
	r.Advance(count + skip)
	return &bareAutoLink{segment: text.NewSegment(seg.Start+skip, seg.Start+skip+count), prefix: prefix}
}

func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

func bareLinkExtent(s string, urlOK, emailOK bool) (int, string) {
	if urlOK {
		var hostStart int
		prefix := ""
		isURL := false
		isWWW := false
		switch {
		case hasPrefixFold(s, "http://"):
			hostStart = 7
			isURL = true
		case hasPrefixFold(s, "https://"):
			hostStart = 8
			isURL = true
		case hasPrefixFold(s, "ftp://"):
			hostStart = 6
			isURL = true
		case hasPrefixFold(s, "www."):
			isURL = true
			isWWW = true
			if strings.HasPrefix(s, "www.") {
				prefix = "http://"
			}
		}
		if isURL {
			if n := scanBareURL(s, hostStart, isWWW); n > 0 {
				return n, prefix
			}
		}
	}
	if emailOK {
		if n := scanBareEmail(s); n > 0 {
			return n, "mailto:"
		}
	}
	return 0, ""
}

func scanBareURL(s string, hostStart int, isWWW bool) int {
	end := len(s)
	for i, c := range s {
		if unicode.IsSpace(c) || strings.ContainsRune("<>'\"`", c) {
			end = i
			break
		}
	}
	if end <= hostStart {
		return 0
	}
	total := s[:end]
	if isWWW {
		total = trimWWWDomainUnderscores(total)
		if total == "" {
			return 0
		}
	}
	// Strip trailing punctuation per League CommonMark GFM autolink rules.
	// An unmatched closing parenthesis delimits a URL without stripping
	// punctuation inside that closing parenthesis.
	extra := strings.Count(total, ")") - strings.Count(total, "(")
	if extra > 0 && strings.HasSuffix(total, ")") {
		for range extra {
			total = strings.TrimSuffix(total, ")")
		}
	} else {
		for len(total) > hostStart {
			last := total[len(total)-1]
			switch last {
			case '?', '!', '.', ',', ':', '*', '_', '~':
				total = total[:len(total)-1]
				continue
			case ';':
				if idx := strings.LastIndexByte(total, '&'); idx >= hostStart && isEntityRef(total[idx+1:len(total)-1]) {
					total = total[:idx]
					continue
				}
				total = total[:len(total)-1]
				continue
			}
			break
		}
	}
	if len(total) <= hostStart {
		return 0
	}
	host := total[hostStart:]
	if i := strings.IndexAny(host, "/?#"); i >= 0 {
		host = host[:i]
	}
	if host == "" {
		return 0
	}
	if !validAutolinkDomain(host, isWWW) {
		return 0
	}
	return len(total)
}

func trimWWWDomainUnderscores(total string) string {
	// If there is no path/query/fragment, trim trailing dot-segments containing
	// underscores so www.xxx.yyy._zzz stops at www.xxx.yyy (matching League CommonMark).
	hostEnd := strings.IndexAny(total, "/?#")
	host := total
	if hostEnd >= 0 {
		host = total[:hostEnd]
	}
	trimmedHost := strings.TrimRight(host, "?!.,:*_~;)")
	parts := strings.Split(trimmedHost, ".")
	if len(parts) < 3 {
		return ""
	}
	if hostEnd >= 0 {
		if strings.ContainsRune(parts[len(parts)-1], '_') {
			return ""
		}
		return total
	}
	for len(parts) >= 3 && strings.ContainsRune(parts[len(parts)-1], '_') {
		parts = parts[:len(parts)-1]
	}
	if len(parts) < 3 || strings.ContainsRune(parts[len(parts)-1], '_') {
		return ""
	}
	if len(parts) < len(strings.Split(trimmedHost, ".")) {
		return strings.Join(parts, ".")
	}
	return total
}

func validAutolinkDomain(host string, isWWW bool) bool {
	if !isWWW {
		if idx := strings.LastIndexByte(host, ':'); idx >= 0 {
			port := host[idx+1:]
			if port != "" && allDigits(port) {
				host = host[:idx]
			}
		}
	}
	if host == "" {
		return false
	}
	for _, c := range host {
		if !unicode.IsLetter(c) && !unicode.IsNumber(c) && !unicode.IsMark(c) && !unicode.IsSymbol(c) && !strings.ContainsRune(".-_", c) {
			return false
		}
	}
	if isWWW {
		parts := strings.Split(host, ".")
		if len(parts) < 3 {
			return false
		}
		for _, part := range parts {
			if part == "" {
				return false
			}
		}
		if strings.ContainsRune(parts[len(parts)-1], '_') {
			return false
		}
	}
	return true
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isEntityRef(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !alnumByte(s[i]) {
			return false
		}
	}
	return true
}

func scanBareEmail(s string) int {
	// Fast reject if no '@' before whitespace or delimiter.
	at := -1
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '@' {
			at = i
			break
		}
		if !(alnumByte(c) || c == '.' || c == '_' || c == '+' || c == '-') {
			return 0
		}
	}
	if at <= 0 {
		return 0
	}
	email := bareEmail.FindString(s)
	if len(email) == 0 {
		return 0
	}
	if len(email) < len(s) && strings.ContainsRune("@-_", rune(s[len(email)])) {
		return 0
	}
	// Strip at most one trailing dot, then reject trailing '-' or '_'.
	email = strings.TrimSuffix(email, ".")
	if email == "" || email[len(email)-1] == '-' || email[len(email)-1] == '_' {
		return 0
	}
	// Ensure domain still has a dot after stripping trailing dot.
	_, domain, ok := strings.Cut(email, "@")
	if !ok || !strings.ContainsRune(domain, '.') {
		return 0
	}
	return len(email)
}
func (r markdownRenderer) renderBareAutoLink(w util.BufWriter, source []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if !enter {
		return ast.WalkContinue, nil
	}
	n := node.(*bareAutoLink)
	label := n.segment.Value(source)
	url := n.prefix + string(label)
	_, _ = w.WriteString("<a")
	if r.safe(url) {
		_, _ = w.WriteString(` href="`)
		writeURL(w, url, false)
		_ = w.WriteByte('"')
	}
	_ = w.WriteByte('>')
	r.writer.RawWrite(w, label)
	_, _ = w.WriteString("</a>")
	return ast.WalkContinue, nil
}
