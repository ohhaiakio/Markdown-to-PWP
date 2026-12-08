// Package convert turns text into PWP documents: character mapping, word
// wrap, attribute codes and centered/normal sections. Section numbers in
// comments (§1.x) refer to CLAUDE.md Part 1.
package convert

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"md2pwp/pwp"
)

// Config holds the conversion settings. main.go fills it from default.json
// and config.json.
type Config struct {
	Pitch            int               `json:"pitch"`
	Centering        string            `json:"centering"` // "native" or "spaces"
	Headings         Headings          `json:"headings"`
	Emphasis         string            `json:"emphasis"` // "underline", "bold" or "none"
	Strong           string            `json:"strong"`   // "bold", "underline" or "none"
	UnsupportedChars string            `json:"unsupported_chars"`
	Substitutions    map[string]string `json:"substitutions"`
}

// Headings is a struct, not a map, so that a partial config.json override
// keeps the default values of the fields it does not name.
type Headings struct {
	H1 HeadingStyle `json:"h1"`
	H2 HeadingStyle `json:"h2"`
	H3 HeadingStyle `json:"h3"`
	H4 HeadingStyle `json:"h4"`
	H5 HeadingStyle `json:"h5"`
	H6 HeadingStyle `json:"h6"`
}

type HeadingStyle struct {
	Bold      bool `json:"bold"`
	Underline bool `json:"underline"`
	Caps      bool `json:"caps"`
	Center    bool `json:"center"`
}

// Level returns the style of heading level 1-6.
func (h Headings) Level(n int) HeadingStyle {
	return [...]HeadingStyle{h.H1, h.H2, h.H3, h.H4, h.H5, h.H6}[min(max(n, 1), 6)-1]
}

func (c Config) Validate() error {
	var errs []error
	if _, _, _, err := pwp.PitchInfo(c.Pitch); err != nil {
		errs = append(errs, err)
	}
	check := func(key, val string, allowed ...string) {
		for _, a := range allowed {
			if val == a {
				return
			}
		}
		errs = append(errs, fmt.Errorf("%s: %q is not one of %s", key, val, strings.Join(allowed, ", ")))
	}
	check("centering", c.Centering, "native", "spaces")
	check("emphasis", c.Emphasis, "underline", "bold", "none")
	check("strong", c.Strong, "bold", "underline", "none")
	check("unsupported_chars", c.UnsupportedChars, "warn", "strip", "error")
	for k := range c.Substitutions {
		if len([]rune(k)) != 1 {
			errs = append(errs, fmt.Errorf("substitutions: key %q must be one character", k))
		}
	}
	return errors.Join(errs...)
}

// Style is a set of PWP text attributes (§1.12).
type Style struct{ Bold, Underline, Super, Sub bool }

// Run is text in one style. "\n" in Text is a forced line break.
type Run struct {
	Text  string
	Style Style
}

// Para is one paragraph (or heading, or list item) before word wrap.
type Para struct {
	Runs       []Run
	Line       int  // source line, for warnings
	Center     bool // centered (§1.9)
	Caps       bool // convert to upper case
	Indent     int  // spaces before the first line; later lines start at the margin
	BlankAfter bool // add an empty line after the paragraph
}

// Converter collects warnings while it converts.
type Converter struct {
	Cfg      Config
	Warnings []string
	errs     []error
}

func (c *Converter) warnf(line int, format string, args ...any) {
	c.Warnings = append(c.Warnings, fmt.Sprintf("line %d: ", line)+fmt.Sprintf(format, args...))
}

// mapRune returns the PWP bytes for one character (§1.11): a substitution
// from the config first, then the built-in mappings, then the
// unsupported_chars action.
func (c *Converter) mapRune(r rune, line int) []byte {
	if s, ok := c.Cfg.Substitutions[string(r)]; ok {
		var out []byte
		for _, sr := range s {
			if sr == r {
				break // a substitution that maps to itself would loop
			}
			out = append(out, c.mapRune(sr, line)...)
		}
		return out
	}
	switch r {
	case '¢':
		return []byte{0xBF}
	case '½':
		return []byte{0xF8}
	case '¼':
		return []byte{0xF7}
	case '\t':
		return []byte{' '}
	}
	if r >= 0x20 && r <= 0x7E && !strings.ContainsRune(pwp.Forbidden, r) {
		return []byte{byte(r)}
	}
	switch c.Cfg.UnsupportedChars {
	case "error":
		c.errs = append(c.errs, fmt.Errorf("line %d: character %q is not available on the PWP", line, r))
	case "warn":
		c.warnf(line, "character %q is not available on the PWP; removed", r)
	}
	return nil
}

// cell is one printable byte with its style. A cell with br set is a forced
// line break.
type cell struct {
	b     byte
	style Style
	br    bool
}

func (c *Converter) cells(p Para) []cell {
	var out []cell
	for _, run := range p.Runs {
		text := run.Text
		if p.Caps {
			text = strings.ToUpper(text)
		}
		for _, r := range text {
			if r == '\n' {
				out = append(out, cell{br: true})
				continue
			}
			for _, b := range c.mapRune(r, p.Line) {
				out = append(out, cell{b: b, style: run.Style})
			}
		}
	}
	return out
}

// line is the cells of one output line and how it ends.
type line struct {
	indent int
	cells  []cell
	hard   bool // ends with a hard return; otherwise a soft return
}

// wrap divides a paragraph into lines (§1.13). The space at each wrap point
// is dropped; the soft return replaces it.
func wrap(cs []cell, indent, width, max int) []line {
	var lines []line
	cur := line{indent: indent}
	for i := 0; i < len(cs); {
		if cs[i].br {
			cur.hard = true
			lines = append(lines, cur)
			cur = line{}
			i++
			continue
		}
		// One word: optional spaces, then non-space cells.
		j := i
		for j < len(cs) && !cs[j].br && cs[j].b == ' ' {
			j++
		}
		spaces := j - i
		for j < len(cs) && !cs[j].br && cs[j].b != ' ' {
			j++
		}
		word := cs[i+spaces : j]
		used := cur.indent + len(cur.cells)
		switch {
		case used+spaces+len(word) <= width:
			cur.cells = append(cur.cells, cs[i:j]...)
		case len(cur.cells) > 0 && len(word) <= width:
			lines = append(lines, cur)
			cur = line{cells: append([]cell(nil), word...)}
		default:
			// A word longer than the line: divide it at the maximum
			// character count (§1.13 item 6).
			if len(cur.cells) > 0 {
				lines = append(lines, cur)
				cur = line{}
			}
			for len(word) > max-cur.indent {
				n := max - cur.indent
				cur.cells = append(cur.cells, word[:n]...)
				lines = append(lines, cur)
				cur = line{}
				word = word[n:]
			}
			cur.cells = append(cur.cells, word...)
		}
		i = j
	}
	// Trailing spaces have no use and can make a line too long.
	for len(cur.cells) > 0 && cur.cells[len(cur.cells)-1].b == ' ' {
		cur.cells = cur.cells[:len(cur.cells)-1]
	}
	cur.hard = true
	return append(lines, cur)
}

// attribute codes in the order: bold, underline, superscript, subscript.
var attrs = []struct {
	on, off []byte
	get     func(Style) bool
}{
	{pwp.BoldOn, pwp.BoldOff, func(s Style) bool { return s.Bold }},
	{pwp.UnderlineOn, pwp.UnderlineOff, func(s Style) bool { return s.Underline }},
	{pwp.SuperOn, pwp.SuperOff, func(s Style) bool { return s.Super }},
	{pwp.SubOn, pwp.SubOff, func(s Style) bool { return s.Sub }},
}

// switchStyle appends the codes that change the style from cur to next.
// With offOnly set it only turns attributes off.
func switchStyle(out []byte, cur *Style, next Style, offOnly bool) []byte {
	for i := len(attrs) - 1; i >= 0; i-- { // off in reverse order, as in the golden file
		if a := attrs[i]; a.get(*cur) && !a.get(next) {
			out = append(out, a.off...)
		}
	}
	if !offOnly {
		for _, a := range attrs {
			if !a.get(*cur) && a.get(next) {
				out = append(out, a.on...)
			}
		}
		*cur = next
		return out
	}
	*cur = Style{
		Bold: cur.Bold && next.Bold, Underline: cur.Underline && next.Underline,
		Super: cur.Super && next.Super, Sub: cur.Sub && next.Sub,
	}
	return out
}

// encode makes the PWP bytes of a paragraph's lines. Attribute codes are
// written only where the style changes; all attributes are off at each hard
// return, and an attribute that does not continue on the next line is turned
// off before the soft return.
func encode(lines []line, padTo int) []byte {
	var out []byte
	var cur Style
	for i, ln := range lines {
		pad := ln.indent
		if padTo > 0 {
			pad = max(0, (padTo-len(ln.cells))/2)
		}
		if pad > 0 {
			out = switchStyle(out, &cur, Style{}, false)
			out = append(out, strings.Repeat(" ", pad)...)
		}
		for _, c := range ln.cells {
			out = switchStyle(out, &cur, c.style, false)
			out = append(out, c.b)
		}
		var next Style
		if !ln.hard && i+1 < len(lines) && lines[i+1].indent == 0 && len(lines[i+1].cells) > 0 {
			next = lines[i+1].cells[0].style
		}
		out = switchStyle(out, &cur, next, true)
		if ln.hard {
			out = append(out, pwp.HardReturn)
		} else {
			out = append(out, pwp.SoftReturn...)
		}
	}
	return out
}

// Document converts paragraphs into a PWP document. Consecutive centered
// paragraphs share one section; the blank line after a centered paragraph
// stays in its section (§1.9).
func (c *Converter) Document(paras []Para) (pwp.Document, error) {
	if err := c.Cfg.Validate(); err != nil {
		return pwp.Document{}, err
	}
	_, width, maxChars, _ := pwp.PitchInfo(c.Cfg.Pitch)
	doc := pwp.Document{Pitch: c.Cfg.Pitch}
	for _, p := range paras {
		center := p.Center && c.Cfg.Centering == "native"
		padTo := 0
		indent := min(p.Indent, width/2)
		if p.Center {
			indent = 0
			if !center {
				padTo = width
			}
		}
		text := encode(wrap(c.cells(p), indent, width, maxChars), padTo)
		if p.BlankAfter {
			text = append(text, pwp.HardReturn)
		}
		n := len(doc.Sections)
		if n > 0 && doc.Sections[n-1].Centered == center {
			doc.Sections[n-1].Text = append(doc.Sections[n-1].Text, text...)
		} else {
			doc.Sections = append(doc.Sections, pwp.Section{Centered: center, Text: text})
		}
	}
	if len(doc.Sections) == 0 {
		return doc, errors.New("no text to convert")
	}
	// The document does not need hard returns after its last line.
	last := &doc.Sections[len(doc.Sections)-1]
	last.Text = []byte(strings.TrimRight(string(last.Text), "\r"))
	if len(last.Text) == 0 {
		doc.Sections = doc.Sections[:len(doc.Sections)-1]
	}
	if len(c.errs) > 0 {
		return doc, errors.Join(c.errs...)
	}
	if errs := pwp.Check(doc); len(errs) > 0 {
		return doc, errors.Join(errs...)
	}
	return doc, nil
}

// PlainText makes paragraphs from plain text: blank lines separate
// paragraphs, and the lines in a paragraph are joined with spaces.
func PlainText(src string) []Para {
	var paras []Para
	var buf []string
	start := 0
	flush := func() {
		if len(buf) > 0 {
			paras = append(paras, Para{Runs: []Run{{Text: strings.Join(buf, " ")}}, Line: start, BlankAfter: true})
			buf = nil
		}
	}
	for i, l := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		l = strings.TrimRightFunc(l, unicode.IsSpace)
		if strings.TrimSpace(l) == "" {
			flush()
			continue
		}
		if buf == nil {
			start = i + 1
		}
		buf = append(buf, l)
	}
	flush()
	return paras
}
