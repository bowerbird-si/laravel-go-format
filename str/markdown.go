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
		if t.HardLineBreak() || hasFollowing && following.HardLineBreak() && following.Segment.Len() == 0 || last == nil && node.Parent() != nil && node.Parent().Kind() == ast.KindHeading {
			v = bytes.TrimRight(v, " \t")
		}
		r.writer.Write(w, v)
		if t.HardLineBreak() {
			_, _ = w.WriteString("<br />\n")
		} else if t.SoftLineBreak() {
			if r.inline && seg.Stop < len(source) && source[seg.Stop] == '\t' {
				i := seg.Stop
				for i < len(source) && source[i] == '\t' {
					i++
				}
				if i < len(source) && source[i] == '\n' {
					_, _ = w.Write(source[seg.Stop:i])
				}
			}
			_, _ = w.WriteString(r.opt.SoftBreak)
		}
	}
	return ast.WalkContinue, nil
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
		_, _ = w.Write(util.EscapeHTML(raw.Bytes()))
		if block && !strings.HasSuffix(raw.String(), "\n") {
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
func markdownEngine(opt MarkdownOptions, inline bool) goldmark.Markdown {
	defaults := []goldmark.Option{
		goldmark.WithExtensions(markdownTable{}, bareLinks{}, extension.Linkify, matchedStrike{}, extension.TaskList),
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
	m.Parser().AddOptions(parser.WithParagraphTransformers(util.Prioritized(tableWithPipes{}, 200)), parser.WithASTTransformers(util.Prioritized(extension.NewTableASTTransformer(), 0)))
	m.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(extension.NewTableHTMLRenderer(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)), 500)))
}

type tableWithPipes struct{}

func (tableWithPipes) Transform(n *ast.Paragraph, r text.Reader, c parser.Context) {
	for i := 1; i < n.Lines().Len(); i++ {
		line := n.Lines().At(i)
		prev := n.Lines().At(i - 1)
		if bytes.IndexByte(line.Value(r.Source()), '|') >= 0 || bytes.IndexByte(prev.Value(r.Source()), '|') >= 0 {
			extension.NewTableParagraphTransformer().Transform(n, r, c)
			return
		}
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
	m.Parser().AddOptions(parser.WithInlineParsers(util.Prioritized(bareLinkParser{}, 950)))
}

type bareLinkParser struct{}

func (bareLinkParser) Trigger() []byte                                  { return []byte{' ', '(', ':', '/', '*', '_', '~'} }
func (bareLinkParser) CloseBlock(ast.Node, text.Reader, parser.Context) {}

var bareEmail = regexp.MustCompile(`^[a-zA-Z0-9._+\-]+@[a-zA-Z0-9_\-]+(?:\.[a-zA-Z0-9_\-]+)+`)

func (bareLinkParser) Parse(parent ast.Node, r text.Reader, pc parser.Context) ast.Node {
	if pc.IsInLinkLabel() {
		return nil
	}
	line, seg := r.PeekLine()
	if len(line) == 0 {
		return nil
	}
	skip := 0
	switch line[0] {
	case ' ', '\t', '(', ':', '/', '*', '~':
		skip = 1
	}
	body := string(line[skip:])
	count, prefix := bareLinkExtent(body)
	if count == 0 {
		return nil
	}
	if skip != 0 {
		ast.MergeOrAppendTextSegment(parent, seg.WithStop(seg.Start+skip))
	}
	r.Advance(count + skip)
	return &bareAutoLink{segment: text.NewSegment(seg.Start+skip, seg.Start+skip+count), prefix: prefix}
}
func bareLinkExtent(s string) (int, string) {
	var hostStart int
	prefix := ""
	switch {
	case strings.HasPrefix(s, "http://"):
		hostStart = 7
	case strings.HasPrefix(s, "https://"):
		hostStart = 8
	case strings.HasPrefix(s, "ftp://"):
		hostStart = 6
	case strings.HasPrefix(s, "www."):
		prefix = "http://"
	default:
		email := bareEmail.FindString(s)
		if len(email) == 0 || len(email) < len(s) && strings.ContainsRune("@-_", rune(s[len(email)])) {
			return 0, ""
		}
		return len(email), "mailto:"
	}
	end := len(s)
	for i, c := range s {
		if unicode.IsSpace(c) || strings.ContainsRune("<>'\"`", c) {
			end = i
			break
		}
	}
	if end <= hostStart {
		return 0, ""
	}
	total := s[:end]
	host := total[hostStart:]
	if i := strings.IndexAny(host, "/?#"); i >= 0 {
		host = host[:i]
	}
	// Let Goldmark handle ASCII www host validation and ordinary punctuation.
	if prefix != "" && onlyBytes(total, func(b byte) bool { return b < 128 }) {
		return 0, ""
	}
	host = strings.TrimRight(host, "?!.,:*_~;)")
	if host == "" {
		return 0, ""
	}
	for _, c := range host {
		if !unicode.IsLetter(c) && !unicode.IsNumber(c) && !unicode.IsMark(c) && !unicode.IsSymbol(c) && !strings.ContainsRune(".-_:", c) {
			return 0, ""
		}
	}
	// An unmatched closing parenthesis delimits a URL without stripping
	// punctuation inside that closing parenthesis.
	extra := strings.Count(total, ")") - strings.Count(total, "(")
	if extra > 0 && strings.HasSuffix(total, ")") {
		for range extra {
			total = strings.TrimSuffix(total, ")")
		}
	} else {
		total = strings.TrimRight(total, "?!.,:*_~;")
	}
	if len(total) <= hostStart {
		return 0, ""
	}
	return len(total), prefix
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
