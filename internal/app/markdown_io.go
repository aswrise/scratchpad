package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

var (
	mdFenceLineRe = regexp.MustCompile(`^\s*(?:` + "```" + `|~~~)`)
	spanOpenRe    = regexp.MustCompile(`(?i)<span\s+style="([^"]+)">`)
	spanCloseRe   = regexp.MustCompile(`(?i)</span>`)
)

const (
	spanOpenPrefix = '\uE010'
	spanOpenSuffix = '\uE011'
	spanCloseMark  = '\uE012'
)

type spanStyle struct {
	color ui.Color
	bg    ui.Color
}

func hasInlineColor(a richtext.Attributes) bool {
	return a.Color.A > 0 || a.Background.A > 0
}

func colorToHex(c ui.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func parseHexColor(s string) (ui.Color, bool) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "#") {
		return ui.Color{}, false
	}
	hex := s[1:]
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 {
		return ui.Color{}, false
	}
	v, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return ui.Color{}, false
	}
	return ui.RGB(uint8(v>>16), uint8((v>>8)&0xFF), uint8(v&0xFF)), true
}

func parseSpanStyleAttr(styleStr string) (spanStyle, bool) {
	var st spanStyle
	found := false
	for _, decl := range strings.Split(styleStr, ";") {
		parts := strings.SplitN(decl, ":", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(parts[0]))
		v := strings.TrimSpace(parts[1])
		switch k {
		case "color":
			if c, ok := parseHexColor(v); ok {
				st.color = c
				found = true
			}
		case "background-color", "background":
			if c, ok := parseHexColor(v); ok {
				st.bg = c
				found = true
			}
		}
	}
	return st, found
}

func formatSpanOpenTag(st spanStyle) string {
	var parts []string
	if st.color.A > 0 {
		parts = append(parts, "color:"+colorToHex(st.color))
	}
	if st.bg.A > 0 {
		parts = append(parts, "background-color:"+colorToHex(st.bg))
	}
	return `<span style="` + strings.Join(parts, ";") + `">`
}

func serializeChunkMarkdown(paras []richtext.Paragraph) string {
	hasAnyColor := false
	for _, p := range paras {
		if p.Style.CodeBlock {
			continue
		}
		for _, r := range p.Runs {
			if hasInlineColor(r.Attributes) {
				hasAnyColor = true
				break
			}
		}
		if hasAnyColor {
			break
		}
	}
	if !hasAnyColor {
		return strings.TrimRight(richtext.TextOf(paras...).Markdown(), "\n")
	}

	var styles []spanStyle
	sanitized := make([]richtext.Paragraph, len(paras))
	for pi, p := range paras {
		if p.Style.CodeBlock || len(p.Runs) == 0 {
			sanitized[pi] = p
			continue
		}
		var outRuns []richtext.Run
		var active spanStyle
		activeOn := false
		for _, r := range p.Runs {
			cur := spanStyle{color: r.Attributes.Color, bg: r.Attributes.Background}
			curOn := cur.color.A > 0 || cur.bg.A > 0
			if activeOn && (!curOn || cur != active) {
				outRuns = append(outRuns, richtext.Run{Text: string(spanCloseMark)})
				activeOn = false
			}
			if curOn && (!activeOn || cur != active) {
				idx := len(styles)
				styles = append(styles, cur)
				outRuns = append(outRuns, richtext.Run{
					Text: fmt.Sprintf("%c%d%c", spanOpenPrefix, idx, spanOpenSuffix),
				})
				active = cur
				activeOn = true
			}
			rc := r
			rc.Attributes.Color = ui.Color{}
			rc.Attributes.Background = ui.Color{}
			outRuns = append(outRuns, rc)
		}
		if activeOn {
			outRuns = append(outRuns, richtext.Run{Text: string(spanCloseMark)})
		}
		sanitized[pi] = richtext.Paragraph{Style: p.Style, Runs: outRuns}
	}

	md := strings.TrimRight(richtext.TextOf(sanitized...).Markdown(), "\n")
	var b strings.Builder
	b.Grow(len(md) + len(styles)*32)
	for i := 0; i < len(md); {
		if strings.HasPrefix(md[i:], string(spanOpenPrefix)) {
			afterPrefix := i + len(string(spanOpenPrefix))
			end := strings.Index(md[afterPrefix:], string(spanOpenSuffix))
			if end >= 0 {
				if idx, err := strconv.Atoi(md[afterPrefix : afterPrefix+end]); err == nil && idx >= 0 && idx < len(styles) {
					b.WriteString(formatSpanOpenTag(styles[idx]))
					i = afterPrefix + end + len(string(spanOpenSuffix))
					continue
				}
			}
		}
		if strings.HasPrefix(md[i:], string(spanCloseMark)) {
			b.WriteString("</span>")
			i += len(string(spanCloseMark))
			continue
		}
		b.WriteByte(md[i])
		i++
	}
	return b.String()
}

func isEmptyBodyParagraph(p richtext.Paragraph) bool {
	return len(p.Runs) == 0 &&
		p.Style.Heading == 0 &&
		p.Style.List == richtext.NoList &&
		!p.Style.Quote &&
		!p.Style.CodeBlock &&
		p.Style.Row == richtext.NoRow
}

// serializeNoteMarkdown converts a richtext.Text to pure Markdown while preserving
// exact counts of leading, middle, and trailing blank lines (empty body paragraphs)
// and inline color/background highlights via standard <span style="...">.
func serializeNoteMarkdown(txt richtext.Text) string {
	var paras []richtext.Paragraph
	for _, p := range txt.Paragraphs() {
		paras = append(paras, p)
	}
	if len(paras) == 0 {
		return ""
	}

	var b strings.Builder
	i := 0

	// Leading empty paragraphs
	leading := 0
	for i < len(paras) && isEmptyBodyParagraph(paras[i]) {
		leading++
		i++
	}
	if i == len(paras) {
		if leading <= 1 {
			return ""
		}
		return strings.Repeat("\n", leading-1)
	}
	if leading > 0 {
		b.WriteString(strings.Repeat("\n", leading))
	}

	for i < len(paras) {
		start := i
		for i < len(paras) && !isEmptyBodyParagraph(paras[i]) {
			i++
		}
		chunkMD := serializeChunkMarkdown(paras[start:i])

		emptyAfter := 0
		for i < len(paras) && isEmptyBodyParagraph(paras[i]) {
			emptyAfter++
			i++
		}

		b.WriteString(chunkMD)

		if i < len(paras) {
			b.WriteString("\n\n")
			if emptyAfter > 0 {
				b.WriteString(strings.Repeat("\n", emptyAfter))
			}
		} else {
			b.WriteByte('\n')
			if emptyAfter > 0 {
				b.WriteString(strings.Repeat("\n", emptyAfter))
			}
		}
	}

	return b.String()
}

// parseMarkdownWithAssets parses Markdown into richtext.Text while preserving
// exact leading, middle, and trailing blank lines, <span style="..."> colors/highlights,
// and local assets/ images.
func (a *scratchApp) parseMarkdownWithAssets(md string) richtext.Text {
	if md == "" {
		return richtext.Text{}
	}
	md = strings.ReplaceAll(md, "\r\n", "\n")

	lines := strings.Split(md, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	var allParas []richtext.Paragraph
	n := len(lines)
	i := 0

	for i < n && strings.TrimSpace(lines[i]) == "" {
		allParas = append(allParas, richtext.Paragraph{})
		i++
	}

	for i < n {
		start := i
		inFence := false
		for i < n {
			line := lines[i]
			if mdFenceLineRe.MatchString(line) {
				inFence = !inFence
				i++
				continue
			}
			if !inFence && strings.TrimSpace(line) == "" {
				break
			}
			i++
		}
		chunkStr := strings.Join(lines[start:i], "\n")
		chunkTxt := a.parseChunkWithAssets(chunkStr)
		for _, p := range chunkTxt.Paragraphs() {
			allParas = append(allParas, p)
		}

		blanks := 0
		for i < n && strings.TrimSpace(lines[i]) == "" {
			blanks++
			i++
		}
		if i < n {
			for k := 1; k < blanks; k++ {
				allParas = append(allParas, richtext.Paragraph{})
			}
		} else {
			for k := 0; k < blanks; k++ {
				allParas = append(allParas, richtext.Paragraph{})
			}
		}
	}

	if len(allParas) == 0 {
		return richtext.Text{}
	}
	return richtext.TextOf(allParas...)
}

func extractColorSpans(chunk string) (string, []spanStyle) {
	if !strings.Contains(strings.ToLower(chunk), "<span") {
		return chunk, nil
	}
	// Skip fenced code blocks line-by-line so HTML examples inside code blocks are never touched.
	lines := strings.Split(chunk, "\n")
	var styles []spanStyle
	inFence := false
	for i, line := range lines {
		if mdFenceLineRe.MatchString(line) {
			inFence = !inFence
			continue
		}
		if inFence || !strings.Contains(strings.ToLower(line), "<span") && !strings.Contains(strings.ToLower(line), "</span>") {
			continue
		}
		// Replace <span style="..."> with sentinels and </span> with close sentinel.
		replaced := spanOpenRe.ReplaceAllStringFunc(line, func(m string) string {
			sub := spanOpenRe.FindStringSubmatch(m)
			if len(sub) < 2 {
				return m
			}
			st, ok := parseSpanStyleAttr(sub[1])
			if !ok {
				return m
			}
			idx := len(styles)
			styles = append(styles, st)
			return fmt.Sprintf("%c%d%c", spanOpenPrefix, idx, spanOpenSuffix)
		})
		if len(styles) > 0 {
			replaced = spanCloseRe.ReplaceAllString(replaced, string(spanCloseMark))
		}
		lines[i] = replaced
	}
	if len(styles) == 0 {
		return chunk, nil
	}
	return strings.Join(lines, "\n"), styles
}

func applyExtractedSpans(txt richtext.Text, styles []spanStyle) richtext.Text {
	var paras []richtext.Paragraph
	for _, para := range txt.Paragraphs() {
		var stack []spanStyle
		var outRuns []richtext.Run
		for _, r := range para.Runs {
			s := r.Text
			pos := 0
			emit := func(seg string) {
				if seg == "" {
					return
				}
				rc := r
				rc.Text = seg
				for _, st := range stack {
					if st.color.A > 0 {
						rc.Attributes.Color = st.color
					}
					if st.bg.A > 0 {
						rc.Attributes.Background = st.bg
					}
				}
				outRuns = append(outRuns, rc)
			}
			for pos < len(s) {
				if strings.HasPrefix(s[pos:], string(spanOpenPrefix)) {
					after := pos + len(string(spanOpenPrefix))
					end := strings.Index(s[after:], string(spanOpenSuffix))
					if end >= 0 {
						if idx, err := strconv.Atoi(s[after : after+end]); err == nil && idx >= 0 && idx < len(styles) {
							stack = append(stack, styles[idx])
							pos = after + end + len(string(spanOpenSuffix))
							continue
						}
					}
				}
				if strings.HasPrefix(s[pos:], string(spanCloseMark)) {
					if len(stack) > 0 {
						stack = stack[:len(stack)-1]
					}
					pos += len(string(spanCloseMark))
					continue
				}
				nextOpen := strings.Index(s[pos:], string(spanOpenPrefix))
				nextClose := strings.Index(s[pos:], string(spanCloseMark))
				next := len(s) - pos
				if nextOpen >= 0 && nextOpen < next {
					next = nextOpen
				}
				if nextClose >= 0 && nextClose < next {
					next = nextClose
				}
				if next == 0 {
					// Malformed prefix without suffix: emit one byte and advance.
					emit(s[pos : pos+1])
					pos++
					continue
				}
				emit(s[pos : pos+next])
				pos += next
			}
		}
		para.Runs = outRuns
		paras = append(paras, para)
	}
	return richtext.TextOf(paras...)
}

func (a *scratchApp) parseChunkWithAssets(chunk string) richtext.Text {
	processed, styles := extractColorSpans(chunk)
	txt := richtext.ParseMarkdown(processed)
	if len(styles) > 0 {
		txt = applyExtractedSpans(txt, styles)
	}
	if !strings.Contains(chunk, "![") {
		return txt
	}
	var paras []richtext.Paragraph
	changed := false
	for _, para := range txt.Paragraphs() {
		runs := make([]richtext.Run, len(para.Runs))
		copy(runs, para.Runs)
		for i := range runs {
			if runs[i].Attributes.Attachment != nil && runs[i].Attributes.Attachment.Image == nil {
				u := runs[i].Attributes.Attachment.URL
				if strings.HasPrefix(u, "assets/") && !strings.Contains(u, "..") {
					if data, err := os.ReadFile(filepath.Join(a.store.Dir, filepath.FromSlash(u))); err == nil {
						if img, err := ui.DecodeImage(data); err == nil {
							att := *runs[i].Attributes.Attachment
							att.Image = img
							runs[i].Attributes.Attachment = &att
							changed = true
						}
					}
				}
			}
		}
		para.Runs = runs
		paras = append(paras, para)
	}
	if !changed {
		return txt
	}
	return richtext.TextOf(paras...)
}
