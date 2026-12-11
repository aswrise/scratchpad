package app

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

var mdFenceLineRe = regexp.MustCompile(`^\s*(?:` + "```" + `|~~~)`)

func isEmptyBodyParagraph(p richtext.Paragraph) bool {
	return len(p.Runs) == 0 &&
		p.Style.Heading == 0 &&
		p.Style.List == richtext.NoList &&
		!p.Style.Quote &&
		!p.Style.CodeBlock &&
		p.Style.Row == richtext.NoRow
}

// serializeNoteMarkdown converts a richtext.Text to pure Markdown while preserving
// exact counts of leading, middle, and trailing blank lines (empty body paragraphs).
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

	firstChunk := true
	for i < len(paras) {
		// Collect a contiguous non-empty chunk
		start := i
		for i < len(paras) && !isEmptyBodyParagraph(paras[i]) {
			i++
		}
		chunkMD := strings.TrimRight(richtext.TextOf(paras[start:i]...).Markdown(), "\n")

		// Count empty paragraphs immediately following this chunk
		emptyAfter := 0
		for i < len(paras) && isEmptyBodyParagraph(paras[i]) {
			emptyAfter++
			i++
		}

		if !firstChunk {
			// Previous iteration already wrote the separator newlines
		}
		firstChunk = false
		b.WriteString(chunkMD)

		if i < len(paras) {
			// Between two non-empty chunks: 1 blank line (\n\n) is the standard Markdown
			// paragraph separator, plus emptyAfter extra newlines for each blank line.
			b.WriteString("\n\n")
			if emptyAfter > 0 {
				b.WriteString(strings.Repeat("\n", emptyAfter))
			}
		} else {
			// End of document: 1 trailing \n line terminator + emptyAfter trailing blank lines.
			b.WriteByte('\n')
			if emptyAfter > 0 {
				b.WriteString(strings.Repeat("\n", emptyAfter))
			}
		}
	}

	return b.String()
}

// parseMarkdownWithAssets parses Markdown into richtext.Text while preserving
// exact leading, middle, and trailing blank lines and resolving local assets/ images.
func (a *scratchApp) parseMarkdownWithAssets(md string) richtext.Text {
	if md == "" {
		return richtext.Text{}
	}
	md = strings.ReplaceAll(md, "\r\n", "\n")

	lines := strings.Split(md, "\n")
	// Standard POSIX trailing newline adds one empty split element at the end; strip that single terminator.
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	var allParas []richtext.Paragraph
	n := len(lines)
	i := 0

	// Leading blank lines
	for i < n && strings.TrimSpace(lines[i]) == "" {
		allParas = append(allParas, richtext.Paragraph{})
		i++
	}

	for i < n {
		// Collect a non-blank chunk (keeping blank lines inside fenced code blocks intact)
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

		// Count blank lines following this chunk
		blanks := 0
		for i < n && strings.TrimSpace(lines[i]) == "" {
			blanks++
			i++
		}
		if i < n {
			// Between chunks: 1 blank line is the standard separator; extra (blanks-1) are explicit empty paragraphs.
			for k := 1; k < blanks; k++ {
				allParas = append(allParas, richtext.Paragraph{})
			}
		} else {
			// Trailing blank lines at EOF: every blank line is preserved 1:1.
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

func (a *scratchApp) parseChunkWithAssets(chunk string) richtext.Text {
	txt := richtext.ParseMarkdown(chunk)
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
