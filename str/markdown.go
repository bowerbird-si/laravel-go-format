package str

import (
	"bufio"
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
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
// For example, MarkdownOptions{HTMLInput: "strip", SoftBreak: "\n"} strips raw HTML.
// When an explicit MarkdownOptions value leaves HTMLInput empty or uses an
// unrecognized value, raw HTML is escaped (fail-closed); omitting MarkdownOptions
// uses Laravel's default ("allow", AllowUnsafeLinks: true, SoftBreak: "\n").
type MarkdownOptions struct {
	// HTMLInput is the Str::markdown raw HTML policy: "allow", "escape", or "strip".
	// Empty or unrecognized values default to "escape" when MarkdownOptions is passed.
	HTMLInput string
	// AllowUnsafeLinks opts into Str::markdown links with unsafe schemes.
	AllowUnsafeLinks bool
	// SoftBreak is the literal Str::markdown soft line break, for example "\n".
	SoftBreak string
}

var (
	markdownDefaults = MarkdownOptions{"allow", true, "\n"}
	tagFilter        = regexp.MustCompile(`(?i)</?(?:title|textarea|style|xmp|iframe|noembed|noframes|script|plaintext)(?:[\s/>]|$)`)
	rawHTMLReplacer  = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
)

const (
	defaultMaxTableCells = 100_000
	maxEntityRefLen      = 64
	maxEmailLocalLen     = 256
)

type markdownRenderer struct {
	opt     MarkdownOptions
	inline  bool
	writer  html.Writer
	bounded *boundedMarkdownWriter
}

func (r markdownRenderer) limitErr() error {
	if r.bounded != nil {
		return r.bounded.err
	}
	return nil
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
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
	}
	if !enter {
		return ast.WalkContinue, nil
	}
	t := node.(*ast.Text)
	seg := t.Segment
	if t.IsRaw() {
		r.writer.RawWrite(w, seg.Value(source))
	} else {
		v := seg.Value(source)
		following, hasFollowing := node.NextSibling().(*ast.Text)
		var hardTabs []byte
		if t.HardLineBreak() {
			hardTabs = trailingLineBreakTabs(source, seg.Stop, true)
		}
		followHard := hasFollowing && following.HardLineBreak() && following.Segment.Len() == 0 && len(trailingLineBreakTabs(source, following.Segment.Stop, true)) == 0
		if (t.HardLineBreak() && len(hardTabs) == 0) || followHard {
			v = bytes.TrimRight(v, " ")
		} else if len(v) > 0 && (v[len(v)-1] == ' ' || v[len(v)-1] == '\t') && node.Parent() != nil && node.Parent().Kind() == ast.KindHeading {
			last := node.NextSibling()
			for last != nil {
				next, ok := last.(*ast.Text)
				if !ok || next.Segment.Len() != 0 {
					break
				}
				last = last.NextSibling()
			}
			if last == nil {
				v = bytes.TrimRight(v, " \t")
			}
		}
		r.writer.Write(w, v)
		if t.HardLineBreak() {
			if len(hardTabs) > 0 {
				if _, err := w.Write(hardTabs); err != nil {
					return ast.WalkStop, err
				}
			}
			if _, err := w.WriteString("<br />\n"); err != nil {
				return ast.WalkStop, err
			}
		} else if t.SoftLineBreak() {
			if tabs := trailingLineBreakTabs(source, seg.Stop, false); len(tabs) > 0 {
				if _, err := w.Write(tabs); err != nil {
					return ast.WalkStop, err
				}
			}
			if _, err := w.WriteString(r.opt.SoftBreak); err != nil {
				return ast.WalkStop, err
			}
		}
	}
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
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
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
	}
	if !enter {
		if _, err := w.WriteString("\n"); err != nil {
			return ast.WalkStop, err
		}
	}
	return ast.WalkContinue, r.limitErr()
}
func (r markdownRenderer) rawHTML(w util.BufWriter, source []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
	}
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
	case "allow":
		str := tagFilter.ReplaceAllStringFunc(raw.String(), func(hit string) string { return "&lt;" + hit[1:] })
		if _, err := w.WriteString(str); err != nil {
			return ast.WalkStop, err
		}
		if block && !strings.HasSuffix(str, "\n") {
			if err := w.WriteByte('\n'); err != nil {
				return ast.WalkStop, err
			}
		}
	case "strip":
		if block && (node.PreviousSibling() != nil || node.NextSibling() != nil) {
			if err := w.WriteByte('\n'); err != nil {
				return ast.WalkStop, err
			}
		}
	default: // "escape", "", or unrecognized policies fail closed by escaping raw HTML.
		escaped := escapeRawHTML(raw.String())
		if _, err := w.WriteString(escaped); err != nil {
			return ast.WalkStop, err
		}
		if block && !strings.HasSuffix(escaped, "\n") {
			if err := w.WriteByte('\n'); err != nil {
				return ast.WalkStop, err
			}
		}
	}
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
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
			if rest, ok := strings.CutPrefix(tail, "image/"+f); ok && len(rest) > 0 && (rest[0] == ';' || rest[0] == ',') {
				return true
			}
		}
		return false
	}
	return true
}
func writeURL(w util.BufWriter, s string, encodeUnicode bool) error {
	for i := 0; i < len(s); i++ {
		c := s[i]
		var err error
		switch {
		case c == '&':
			_, err = w.WriteString("&amp;")
		case c == '%' && i+2 < len(s) && hexByte(s[i+1]) && hexByte(s[i+2]), alnumByte(c), strings.IndexByte("~!@#$*()-_=+;:,./?'", c) >= 0, c >= 128 && !encodeUnicode:
			err = w.WriteByte(c)
		default:
			_, err = fmt.Fprintf(w, "%%%02X", c)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
func (r markdownRenderer) writeTitle(w util.BufWriter, title []byte) error {
	if len(title) != 0 {
		if _, err := w.WriteString(` title="`); err != nil {
			return err
		}
		r.writer.Write(w, title)
		if err := w.WriteByte('"'); err != nil {
			return err
		}
	}
	return r.limitErr()
}
func resolvedURL(s []byte) string {
	return string(util.ResolveNumericReferences(util.ResolveEntityNames(util.UnescapePunctuations(s))))
}
func (r markdownRenderer) renderLink(w util.BufWriter, _ []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
	}
	n := node.(*ast.Link)
	if !enter {
		if _, err := w.WriteString("</a>"); err != nil {
			return ast.WalkStop, err
		}
		return ast.WalkContinue, r.limitErr()
	}
	url := resolvedURL(n.Destination)
	if _, err := w.WriteString("<a"); err != nil {
		return ast.WalkStop, err
	}
	if r.safe(url) {
		if _, err := w.WriteString(` href="`); err != nil {
			return ast.WalkStop, err
		}
		if err := writeURL(w, url, true); err != nil {
			return ast.WalkStop, err
		}
		if err := w.WriteByte('"'); err != nil {
			return ast.WalkStop, err
		}
	}
	if err := r.writeTitle(w, n.Title); err != nil {
		return ast.WalkStop, err
	}
	if err := w.WriteByte('>'); err != nil {
		return ast.WalkStop, err
	}
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
	}
	return ast.WalkContinue, nil
}
func (r markdownRenderer) renderImage(w util.BufWriter, source []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
	}
	if !enter {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.Image)
	url := resolvedURL(n.Destination)
	if _, err := w.WriteString(`<img src="`); err != nil {
		return ast.WalkStop, err
	}
	if r.safe(url) {
		if err := writeURL(w, url, true); err != nil {
			return ast.WalkStop, err
		}
	}
	if _, err := w.WriteString(`" alt="`); err != nil {
		return ast.WalkStop, err
	}
	if err := ast.Walk(n, func(child ast.Node, enter bool) (ast.WalkStatus, error) {
		if err := r.limitErr(); err != nil {
			return ast.WalkStop, err
		}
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
					if _, err := w.Write(tabs); err != nil {
						return ast.WalkStop, err
					}
				}
				if err := w.WriteByte('\n'); err != nil {
					return ast.WalkStop, err
				}
			}
		case *ast.RawHTML:
			for i := 0; i < t.Segments.Len(); i++ {
				seg := t.Segments.At(i)
				r.writer.RawWrite(w, seg.Value(source))
			}
		case *ast.AutoLink:
			r.writer.RawWrite(w, t.Label(source))
		}
		if err := r.limitErr(); err != nil {
			return ast.WalkStop, err
		}
		return ast.WalkContinue, nil
	}); err != nil {
		return ast.WalkStop, err
	}
	if err := w.WriteByte('"'); err != nil {
		return ast.WalkStop, err
	}
	if err := r.writeTitle(w, n.Title); err != nil {
		return ast.WalkStop, err
	}
	if _, err := w.WriteString(" />"); err != nil {
		return ast.WalkStop, err
	}
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
	}
	return ast.WalkSkipChildren, nil
}
func (r markdownRenderer) renderAutoLink(w util.BufWriter, source []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
	}
	if !enter {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.AutoLink)
	url := string(n.URL(source))
	label := n.Label(source)
	if n.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(lowerBytes(url), "mailto:") {
		url = "mailto:" + url
	}
	if _, err := w.WriteString("<a"); err != nil {
		return ast.WalkStop, err
	}
	if r.safe(url) {
		if _, err := w.WriteString(` href="`); err != nil {
			return ast.WalkStop, err
		}
		if err := writeURL(w, url, true); err != nil {
			return ast.WalkStop, err
		}
		if err := w.WriteByte('"'); err != nil {
			return ast.WalkStop, err
		}
	}
	if err := w.WriteByte('>'); err != nil {
		return ast.WalkStop, err
	}
	r.writer.RawWrite(w, label)
	if _, err := w.WriteString("</a>"); err != nil {
		return ast.WalkStop, err
	}
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
	}
	return ast.WalkContinue, nil
}
func escapeRawHTML(s string) string {
	return rawHTMLReplacer.Replace(s)
}

type boundedMarkdownWriter struct {
	buf    bytes.Buffer
	limits format.Limits
	err    error
}

func (b *boundedMarkdownWriter) Write(p []byte) (int, error) {
	if b.err != nil {
		return 0, b.err
	}
	if err := b.limits.CheckGrowth(b.buf.Len(), len(p)); err != nil {
		b.err = err
		return 0, err
	}
	return b.buf.Write(p)
}

func markdownEngine(opt MarkdownOptions, inline bool, remainingCells *int, tableErr *error, bounded *boundedMarkdownWriter) goldmark.Markdown {
	defaults := []goldmark.Option{
		goldmark.WithExtensions(markdownTable{remainingCells: remainingCells, limitErr: tableErr}, bareLinks{}, matchedStrike{}, extension.TaskList),
		goldmark.WithRendererOptions(html.WithXHTML(), renderer.WithNodeRenderers(util.Prioritized(markdownRenderer{opt, inline, html.NewWriter(), bounded}, 100))),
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

func renderMarkdown(input string, opt MarkdownOptions, inline bool, limits *format.Limits) (string, error) {
	remainingCells := defaultMaxTableCells
	var tableErr error
	var tableErrPtr *error
	var bounded *boundedMarkdownWriter
	if limits != nil {
		if err := limits.CheckOutput(len(input)); err != nil {
			return "", err
		}
		remainingCells = limits.MaxCollectionItems
		tableErrPtr = &tableErr
		bounded = &boundedMarkdownWriter{limits: *limits}
	}
	input = strings.TrimPrefix(input, "\ufeff")
	input = strings.ReplaceAll(input, "\x00", "\ufffd")
	input = strings.ReplaceAll(strings.ReplaceAll(input, "\r\n", "\n"), "\r", "\n")
	if inline {
		lines := strings.Split(input, "\n")
		for i := range lines {
			lines[i] = strings.TrimLeft(lines[i], " \t")
		}
		input = strings.Join(lines, "\n")
	}
	engine := markdownEngine(opt, inline, &remainingCells, tableErrPtr, bounded)
	source := []byte(input)
	root := engine.Parser().Parse(text.NewReader(source))
	if tableErr != nil {
		return "", tableErr
	}
	if inline {
		var out bytes.Buffer
		var nodeBuf bytes.Buffer
		bw := bufio.NewWriter(&nodeBuf)
		for node := root.FirstChild(); node != nil; node = node.NextSibling() {
			if bounded != nil {
				bounded.buf.Reset()
				bounded.err = nil
				bw.Reset(bounded)
				if err := engine.Renderer().Render(bw, source, node); err != nil {
					return "", err
				}
				if err := bw.Flush(); err != nil {
					return "", err
				}
				if bounded.err != nil {
					return "", bounded.err
				}
			} else {
				nodeBuf.Reset()
				bw.Reset(&nodeBuf)
				if err := engine.Renderer().Render(bw, source, node); err != nil {
					return "", err
				}
				_ = bw.Flush()
			}
			var s string
			if bounded != nil {
				s = bounded.buf.String()
			} else {
				s = nodeBuf.String()
			}
			if node.Kind() == extast.KindTable {
				s = strings.TrimSuffix(s, "\n")
			}
			if s == "\n" || s == "" {
				continue
			}
			extra := len(s)
			if out.Len() > 0 {
				extra++
			}
			if limits != nil {
				if err := limits.CheckGrowth(out.Len(), extra); err != nil {
					return "", err
				}
			}
			if out.Len() > 0 {
				out.WriteByte('\n')
			}
			out.WriteString(s)
		}
		return out.String(), nil
	}
	if bounded != nil {
		bw := bufio.NewWriter(bounded)
		if err := engine.Renderer().Render(bw, source, root); err != nil {
			return "", err
		}
		if err := bw.Flush(); err != nil {
			return "", err
		}
		if bounded.err != nil {
			return "", bounded.err
		}
		return bounded.buf.String(), nil
	}
	var out bytes.Buffer
	if err := engine.Renderer().Render(&out, source, root); err != nil {
		return "", err
	}
	return out.String(), nil
}

// Markdown implements Str::markdown. For example, Markdown("**hi**") returns "<p><strong>hi</strong></p>\n".
// For untrusted input where resource ceilings are required, use MarkdownWithLimits.
func Markdown(s string, options ...MarkdownOptions) string {
	out, _ := renderMarkdown(s, arg(options, markdownDefaults), false, nil)
	return out
}

// InlineMarkdown implements Str::inlineMarkdown. For example, InlineMarkdown("**hi**") returns "<strong>hi</strong>\n".
// For untrusted input where resource ceilings are required, use InlineMarkdownWithLimits.
func InlineMarkdown(s string, options ...MarkdownOptions) string {
	out, _ := renderMarkdown(s, arg(options, markdownDefaults), true, nil)
	return out
}

// MarkdownWithLimits implements Str::markdown while enforcing limits on input
// size, table cell count, and rendered output bytes.
func MarkdownWithLimits(s string, limits format.Limits, options ...MarkdownOptions) (string, error) {
	return renderMarkdown(s, arg(options, markdownDefaults), false, &limits)
}

// InlineMarkdownWithLimits implements Str::inlineMarkdown while enforcing limits
// on input size, table cell count, and rendered output bytes.
func InlineMarkdownWithLimits(s string, limits format.Limits, options ...MarkdownOptions) (string, error) {
	return renderMarkdown(s, arg(options, markdownDefaults), true, &limits)
}

type markdownTable struct {
	remainingCells *int
	limitErr       *error
}

func (m markdownTable) Extend(md goldmark.Markdown) {
	md.Parser().AddOptions(parser.WithParagraphTransformers(util.Prioritized(tableWithPipes(m), 200)))
	md.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(extension.NewTableHTMLRenderer(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)), 500)))
}

var (
	tableDelimLeft   = regexp.MustCompile(`^\s*:\-+\s*$`)
	tableDelimRight  = regexp.MustCompile(`^\s*\-+:\s*$`)
	tableDelimCenter = regexp.MustCompile(`^\s*:\-+:\s*$`)
	tableDelimNone   = regexp.MustCompile(`^\s*\-+\s*$`)
)

type tableWithPipes struct {
	remainingCells *int
	limitErr       *error
}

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
	trailingPipe := false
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
		trailingPipe = closure < limit
		pos = closure + 1
	}
	if trailingPipe {
		cells = append(cells, text.NewSegment(segment.Start+limit, segment.Start+limit))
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

func (t tableWithPipes) Transform(n *ast.Paragraph, r text.Reader, _ parser.Context) {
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
			continue
		}
		rows := lines.Len() - i
		remaining := 0
		if t.remainingCells != nil {
			remaining = *t.remainingCells
		}
		if remaining <= 0 || (len(alignments) > 0 && rows > remaining/len(alignments)) {
			if t.limitErr != nil && *t.limitErr == nil {
				*t.limitErr = format.NewError(format.KindLimitExceeded, "markdown table exceeds maximum cell limit")
			}
			return
		}
		if t.remainingCells != nil {
			*t.remainingCells -= rows * len(alignments)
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
			if last.Stop > last.Start && source[last.Stop-1] == '\n' {
				last.Stop--
			}
			n.Lines().Set(i-2, last)
		}
		return
	}
}

func (r markdownRenderer) taskBox(w util.BufWriter, _ []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
	}
	if enter {
		if _, err := w.WriteString("<input "); err != nil {
			return ast.WalkStop, err
		}
		if node.(*extast.TaskCheckBox).IsChecked {
			if _, err := w.WriteString(`checked="" `); err != nil {
				return ast.WalkStop, err
			}
		}
		if _, err := w.WriteString(`disabled="" type="checkbox"> `); err != nil {
			return ast.WalkStop, err
		}
	}
	return ast.WalkContinue, r.limitErr()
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
	if before == '~' {
		return nil
	}
	line, seg := r.PeekLine()
	d := parser.ScanDelimiter(line, before, 1, strikeDelimiter{})
	if d == nil || d.OriginalLength > 2 {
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

var bareURLFailKey = parser.NewContextKey()

func (bareLinkParser) Trigger() []byte {
	// In Goldmark, ' ' triggers on any whitespace as well as line heads.
	return []byte{' ', '(', ':', '/', '_', '~'}
}
func (bareLinkParser) CloseBlock(ast.Node, text.Reader, parser.Context) {}

var bareEmail = regexp.MustCompile(`^[a-zA-Z0-9._+\-]+@[a-zA-Z0-9_\-]+\.[a-zA-Z0-9._\-]+`)

func isEmailLocalByte(c byte) bool {
	return alnumByte(c) || c == '.' || c == '_' || c == '+' || c == '-'
}

func isAutolinkBoundary(c byte) bool {
	switch c {
	case ' ', '\t', '\v', '\f', '\n', '\r', '(', '*', '~', ':', '/':
		return true
	}
	return false
}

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
	case ' ', '\t', '\v', '\f', '(':
		skip = 1
	case ':', '/':
		skip = 1
		urlOK = false
	case '_':
		// Allow an email starting with '_' (such as _A_@_.A or *_A_@_.A*) at a
		// line/cell head or after a boundary delimiter before Emphasis claims '_'.
		if isAutolinkLineHead(parent, source, seg.Start) || (seg.Start > 0 && isAutolinkBoundary(source[seg.Start-1])) {
			if n := scanBareEmail(line); n > 0 {
				r.Advance(n)
				return &bareAutoLink{segment: text.NewSegment(seg.Start, seg.Start+n), prefix: "mailto:"}
			}
		}
		return nil
	case '~':
		// Only inspect the start of a tilde run to prevent O(N^2) re-scanning on
		// long runs like "a" + strings.Repeat("~", 64*1024). Runs of 3+ tildes are
		// rejected by strikeParser, so skip them here for foo~~~http://example.org.
		if seg.Start > 0 && source[seg.Start-1] == '~' {
			return nil
		}
		k := 0
		for k < len(line) && line[k] == '~' {
			k++
		}
		if k < 3 {
			return nil
		}
		skip = k
	default:
		if !isAutolinkLineHead(parent, source, seg.Start) {
			prev := source[seg.Start-1]
			switch prev {
			case ' ', '\t', '\v', '\f', '\n', '\r', '(', '*', '~':
			case '_':
				// Do not split intraword underscore emails such as "first_last@example.com".
				j := seg.Start - 1
				for j > 0 && source[j-1] == '_' {
					j--
				}
				if j > 0 && isEmailLocalByte(source[j-1]) {
					emailOK = false
				}
			case ':', '/':
				urlOK = false
			default:
				return nil
			}
		}
	}
	body := line[skip:]
	if len(body) == 0 {
		return nil
	}
	count, prefix := bareLinkExtent(body, seg.Start+skip, urlOK, emailOK, pc)
	if count == 0 {
		return nil
	}
	if skip != 0 {
		ast.MergeOrAppendTextSegment(parent, seg.WithStop(seg.Start+skip))
	}
	r.Advance(count + skip)
	return &bareAutoLink{segment: text.NewSegment(seg.Start+skip, seg.Start+skip+count), prefix: prefix}
}

func hasPrefixFoldBytes(s []byte, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		a := s[i]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if a != prefix[i] {
			return false
		}
	}
	return true
}

func bareLinkExtent(s []byte, start int, urlOK, emailOK bool, pc parser.Context) (int, string) {
	if urlOK {
		var hostStart int
		prefix := ""
		isURL := false
		isWWW := false
		switch {
		case hasPrefixFoldBytes(s, "http://"):
			hostStart = 7
			isURL = true
		case hasPrefixFoldBytes(s, "https://"):
			hostStart = 8
			isURL = true
		case hasPrefixFoldBytes(s, "ftp://"):
			hostStart = 6
			isURL = true
		case hasPrefixFoldBytes(s, "www."):
			isURL = true
			isWWW = true
			if bytes.HasPrefix(s, []byte("www.")) {
				prefix = "http://"
			}
		}
		if isURL {
			if n := scanBareURL(s, start, hostStart, isWWW, pc); n > 0 {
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

func isHostScanRune(r rune) bool {
	if r < 128 {
		return alnumByte(byte(r)) || r == '.' || r == '-' || r == '_' || r == ':'
	}
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || unicode.IsSymbol(r)
}

func isHostOnlyTrailPunct(b byte) bool {
	switch b {
	case '!', ',', '*', '~', ';', ')':
		return true
	}
	return false
}

func isStrippableTrailPunct(b byte) bool {
	switch b {
	case '?', '!', '.', ',', ':', '*', '_', '~', ';', ')':
		return true
	}
	return false
}

func isTokenStopASCII(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f' || c == '<' || c == '>' || c == '\'' || c == '"' || c == '`'
}

func recordWWWFail(pc parser.Context, isWWW bool, start, hostStart, hostEnd int) {
	if !isWWW || pc == nil || hostEnd <= hostStart {
		return
	}
	if prev, _ := pc.Get(bareURLFailKey).(int); start+hostEnd > prev {
		pc.Set(bareURLFailKey, start+hostEnd)
	}
}

func scanBareURL(s []byte, start int, hostStart int, isWWW bool, pc parser.Context) (n int) {
	// If an earlier www. scan covering this same host run failed, every
	// suffix www. inside [start, start+hostEnd) hits the same failing suffix
	// or terminator and must also fail.
	if isWWW && pc != nil {
		if failEnd, ok := pc.Get(bareURLFailKey).(int); ok && start < failEnd {
			return 0
		}
	}
	// Validate the host segment before scanning any path so invalid hosts fail
	// in O(host-len) rather than scanning to EOL.
	hostEnd := hostStart
	seenTrailPunct := false
	for hostEnd < len(s) {
		c := s[hostEnd]
		if c == '/' || c == '?' || c == '#' || c == '<' || c == '>' || c == '\'' || c == '"' || c == '`' {
			break
		}
		if c < 128 {
			if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f' {
				break
			}
			if isHostOnlyTrailPunct(c) || (isWWW && (c == ':' || (c == '.' && hostEnd > hostStart && s[hostEnd-1] == '.'))) {
				seenTrailPunct = true
				hostEnd++
				continue
			}
			if seenTrailPunct {
				if c == '.' || c == ':' || c == '_' {
					hostEnd++
					continue
				}
				recordWWWFail(pc, isWWW, start, hostStart, hostEnd)
				return 0
			}
			if isHostScanRune(rune(c)) {
				hostEnd++
				continue
			}
			recordWWWFail(pc, isWWW, start, hostStart, hostEnd)
			return 0
		}
		r, size := utf8.DecodeRune(s[hostEnd:])
		if unicode.IsSpace(r) {
			break
		}
		if !isHostScanRune(r) || seenTrailPunct {
			recordWWWFail(pc, isWWW, start, hostStart, hostEnd)
			return 0
		}
		hostEnd += size
	}
	if hostEnd <= hostStart {
		return 0
	}
	// Validate the host BEFORE scanning any path/query/fragment so invalid hosts
	// fail in O(host-len).
	if hostEnd < len(s) {
		switch s[hostEnd] {
		case '/', '#':
			if seenTrailPunct || !validAutolinkDomain(s[hostStart:hostEnd], isWWW) {
				recordWWWFail(pc, isWWW, start, hostStart, hostEnd)
				return 0
			}
		case '?':
			if seenTrailPunct || !validAutolinkDomain(s[hostStart:hostEnd], isWWW) {
				// Valid only if '?' and everything following it before the token
				// boundary is strippable trailing punctuation (e.g. "(http://a.b)?",
				// "http://a.b!?", or "www.xxx.yyy._zzz?"). Reject on the first
				// non-trailing-punct byte in O(1).
				for k := hostEnd; k < len(s); {
					c := s[k]
					if c < 128 {
						if isTokenStopASCII(c) {
							break
						}
						if !isStrippableTrailPunct(c) {
							recordWWWFail(pc, isWWW, start, hostStart, hostEnd)
							return 0
						}
						k++
						continue
					}
					r, _ := utf8.DecodeRune(s[k:])
					if unicode.IsSpace(r) {
						break
					}
					recordWWWFail(pc, isWWW, start, hostStart, hostEnd)
					return 0
				}
			}
		}
	}
	// Now scan the remainder of the token (path/query/fragment) up to whitespace or delimiter.
	end := hostEnd
	for end < len(s) {
		c := s[end]
		if c < 128 {
			if isTokenStopASCII(c) {
				break
			}
			end++
			continue
		}
		r, size := utf8.DecodeRune(s[end:])
		if unicode.IsSpace(r) {
			break
		}
		end += size
	}
	total := s[:end]
	// Strip trailing punctuation per League CommonMark GFM autolink rules first,
	// then strip unmatched trailing ')' without re-entering punctuation stripping
	// so "(http://example.com)." strips '.' and ')', while "(http://example.com/ok.)"
	// strips only ')' and keeps the inner '.'.
	for len(total) > hostStart {
		last := total[len(total)-1]
		switch last {
		case '?', '!', '.', ',', ':', '*', '_', '~':
			total = total[:len(total)-1]
			continue
		case ';':
			searchStart := max(hostStart, len(total)-1-maxEntityRefLen-1)
			if rel := bytes.LastIndexByte(total[searchStart:len(total)-1], '&'); rel >= 0 {
				idx := searchStart + rel
				if isEntityRefBytes(total[idx+1 : len(total)-1]) {
					total = total[:idx]
					continue
				}
			}
			total = total[:len(total)-1]
			continue
		}
		break
	}
	extra := bytes.Count(total, []byte{')'}) - bytes.Count(total, []byte{'('})
	if extra > 0 {
		for range extra {
			if len(total) <= hostStart || total[len(total)-1] != ')' {
				break
			}
			total = total[:len(total)-1]
		}
	}
	if isWWW {
		trimmed := trimWWWDomainUnderscores(total)
		if len(trimmed) == 0 {
			recordWWWFail(pc, isWWW, start, hostStart, hostEnd)
			return 0
		}
		total = trimmed
	}
	if len(total) <= hostStart {
		recordWWWFail(pc, isWWW, start, hostStart, hostEnd)
		return 0
	}
	host := total[hostStart:]
	if i := bytes.IndexAny(host, "/?#"); i >= 0 {
		host = host[:i]
	}
	if len(host) == 0 {
		recordWWWFail(pc, isWWW, start, hostStart, hostEnd)
		return 0
	}
	if !validAutolinkDomain(host, isWWW) {
		recordWWWFail(pc, isWWW, start, hostStart, hostEnd)
		return 0
	}
	return len(total)
}

func trimWWWDomainUnderscores(total []byte) []byte {
	// If there is no path/query/fragment, trim trailing dot-segments containing
	// underscores so www.xxx.yyy._zzz stops at www.xxx.yyy (matching League CommonMark).
	hostEnd := bytes.IndexAny(total, "/?#")
	host := total
	if hostEnd >= 0 {
		host = total[:hostEnd]
	}
	trimmedHost := bytes.TrimRight(host, "?!.,:*_~;)")
	parts := bytes.Split(trimmedHost, []byte{'.'})
	origLen := len(parts)
	if origLen < 3 {
		return nil
	}
	if hostEnd >= 0 {
		if bytes.IndexByte(parts[origLen-1], '_') >= 0 {
			return nil
		}
		return total
	}
	for len(parts) >= 3 && bytes.IndexByte(parts[len(parts)-1], '_') >= 0 {
		parts = parts[:len(parts)-1]
	}
	if len(parts) < 3 || bytes.IndexByte(parts[len(parts)-1], '_') >= 0 {
		return nil
	}
	if len(parts) < origLen {
		n := 0
		for i, p := range parts {
			if i > 0 {
				n++
			}
			n += len(p)
		}
		return total[:n]
	}
	return total
}

func validAutolinkDomain(host []byte, isWWW bool) bool {
	if !isWWW {
		if idx := bytes.LastIndexByte(host, ':'); idx >= 0 {
			port := host[idx+1:]
			if len(port) > 0 && allDigitBytes(port) {
				host = host[:idx]
			}
		}
	}
	if len(host) == 0 {
		return false
	}
	hasCore := false
	for i := 0; i < len(host); {
		b := host[i]
		if b < 128 {
			switch {
			case alnumByte(b):
				hasCore = true
			case b == '.' || b == '-' || b == '_':
			default:
				return false
			}
			i++
			continue
		}
		r, size := utf8.DecodeRune(host[i:])
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || unicode.IsSymbol(r) {
			hasCore = true
			i += size
			continue
		}
		return false
	}
	if !hasCore {
		return false
	}
	if isWWW {
		parts := bytes.Split(host, []byte{'.'})
		if len(parts) < 3 {
			return false
		}
		for _, part := range parts {
			if len(part) == 0 {
				return false
			}
		}
		if bytes.IndexByte(parts[len(parts)-1], '_') >= 0 {
			return false
		}
	}
	return true
}

func allDigitBytes(s []byte) bool {
	for _, b := range s {
		if b < '0' || b > '9' {
			return false
		}
	}
	return true
}

func isEntityRefBytes(s []byte) bool {
	if len(s) == 0 || len(s) > maxEntityRefLen {
		return false
	}
	for _, b := range s {
		if !alnumByte(b) {
			return false
		}
	}
	return true
}

func scanBareEmail(s []byte) int {
	// Fast reject if no '@' within a bounded local-part scan.
	at := -1
	limit := min(len(s), maxEmailLocalLen+1)
	for i := 0; i < limit; i++ {
		c := s[i]
		if c == '@' {
			at = i
			break
		}
		if !isEmailLocalByte(c) {
			return 0
		}
	}
	if at <= 0 {
		return 0
	}
	email := bareEmail.Find(s)
	if len(email) == 0 {
		return 0
	}
	if len(email) < len(s) && s[len(email)] == '@' {
		return 0
	}
	// Strip at most one trailing dot, then reject trailing '-' or '_'.
	email = bytes.TrimSuffix(email, []byte{'.'})
	if len(email) == 0 || email[len(email)-1] == '-' || email[len(email)-1] == '_' {
		return 0
	}
	// Ensure domain still has a dot after stripping trailing dot.
	_, domain, ok := bytes.Cut(email, []byte{'@'})
	if !ok || bytes.IndexByte(domain, '.') < 0 {
		return 0
	}
	return len(email)
}
func (r markdownRenderer) renderBareAutoLink(w util.BufWriter, source []byte, node ast.Node, enter bool) (ast.WalkStatus, error) {
	if err := r.limitErr(); err != nil {
		return ast.WalkStop, err
	}
	if !enter {
		return ast.WalkContinue, nil
	}
	n := node.(*bareAutoLink)
	label := n.segment.Value(source)
	url := n.prefix + string(label)
	if _, err := w.WriteString("<a"); err != nil {
		return ast.WalkStop, err
	}
	if r.safe(url) {
		if _, err := w.WriteString(` href="`); err != nil {
			return ast.WalkStop, err
		}
		if err := writeURL(w, url, false); err != nil {
			return ast.WalkStop, err
		}
		if err := w.WriteByte('"'); err != nil {
			return ast.WalkStop, err
		}
	}
	if err := w.WriteByte('>'); err != nil {
		return ast.WalkStop, err
	}
	r.writer.RawWrite(w, label)
	if _, err := w.WriteString("</a>"); err != nil {
		return ast.WalkStop, err
	}
	return ast.WalkContinue, r.limitErr()
}
