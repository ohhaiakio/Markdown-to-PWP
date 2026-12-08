// Package pwp reads and writes Smith Corona PWP files (format: CLAUDE.md Part 1, cited as §1.x).
package pwp

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

//go:embed template/GLOBALS.BIN
var globalsTemplate []byte

// Bytes 0x00-0x4B of testdata/testl_pwp_saved/P0000001.BIN (§1.7).
//
//go:embed template/header.bin
var headerTemplate []byte

// Control bytes and sequences (§1.12).
const (
	HardReturn = 0x0D
	Tab        = 0x09
)

var (
	SoftReturn   = []byte{0xFF, 0x0D, 0xFF}
	BoldOn       = []byte{0xFF, 0x60, 0xFF}
	BoldOff      = []byte{0xFF, 0x68, 0xFF}
	UnderlineOn  = []byte{0xFF, 0x63, 0xFF}
	UnderlineOff = []byte{0xFF, 0x6B, 0xFF}
	SuperOn      = []byte{0xFF, 0x64, 0xFF}
	SuperOff     = []byte{0xFF, 0x6C, 0xFF}
	SubOn        = []byte{0xFF, 0x65, 0xFF}
	SubOff       = []byte{0xFF, 0x6D, 0xFF}
)

// Characters that are not on the keyboard or the printwheel (§1.11 item 3).
const Forbidden = "`~<>\\^{}|"

const (
	fileHeaderLen    = 0x4C
	sectionHeaderLen = 38
	blockLen         = 256
	blockHeaderLen   = 12
	blockDataLen     = blockLen - blockHeaderLen // 244
	blockTarget      = 150                       // text bytes per block (§1.10 item 9)
	lineHeight       = 12                        // points, single spacing (§1.8 rule 3)
	firstY           = 72

	flagNormal   = 0x0011
	flagCentered = 0x0041
)

// Section is a run of text that is all centered or all normal (§1.9).
// Text is in PWP bytes: printable characters, 0D, FF 0D FF and attribute codes.
type Section struct {
	Centered bool
	Text     []byte
}

// Document is one page file worth of sections.
type Document struct {
	Pitch    int
	Sections []Section
}

// PitchInfo gives the font slot (§1.4), the word-wrap width and the maximum
// characters on one line (§1.13) for a pitch.
func PitchInfo(pitch int) (slot byte, wrap, max int, err error) {
	switch pitch {
	case 10:
		return 0, 60, 61, nil
	case 12:
		return 1, 72, 73, nil
	case 15:
		return 2, 90, 91, nil
	}
	return 0, 0, 0, fmt.Errorf("pitch %d not supported (use 10, 12 or 15)", pitch)
}

// tokenLen returns the length of the token at text[i]: 6 for FF 80 00 00 80 FF,
// 3 for an FF xx FF sequence, otherwise 1.
func tokenLen(text []byte, i int) int {
	if text[i] != 0xFF {
		return 1
	}
	if i+5 < len(text) && text[i+1] == 0x80 && text[i+5] == 0xFF {
		return 6
	}
	if i+2 < len(text) && text[i+2] == 0xFF {
		return 3
	}
	return 1
}

// Lines counts the lines in a section's text (§1.8 rule 4).
func Lines(text []byte) int {
	n := 0
	endsWithReturn := false
	for i := 0; i < len(text); {
		l := tokenLen(text, i)
		endsWithReturn = (l == 1 && text[i] == HardReturn) || (l == 3 && text[i+1] == HardReturn)
		if endsWithReturn {
			n++
		}
		i += l
	}
	if len(text) > 0 && !endsWithReturn {
		n++
	}
	return n
}

// splitBlocks divides text into chunks of at most blockTarget bytes without
// dividing a control sequence (§1.10 items 9 and 10).
func splitBlocks(text []byte) [][]byte {
	var out [][]byte
	start := 0
	for start < len(text) {
		end := start
		for end < len(text) {
			l := tokenLen(text, end)
			if end+l-start > blockTarget {
				break
			}
			end += l
		}
		out = append(out, text[start:end])
		start = end
	}
	if len(out) == 0 {
		out = append(out, nil)
	}
	return out
}

// Check runs the checks in §1.16 that apply to the text. Section links and
// positions are correct by construction in BuildPage.
func Check(doc Document) []error {
	var errs []error
	_, _, max, err := PitchInfo(doc.Pitch)
	if err != nil {
		return []error{err}
	}
	for si, s := range doc.Sections {
		where := func(line int) string { return fmt.Sprintf("section %d line %d", si+1, line) }
		line, width := 1, 0
		for i := 0; i < len(s.Text); {
			l := tokenLen(s.Text, i)
			c := s.Text[i]
			switch {
			case l == 6:
				errs = append(errs, fmt.Errorf("%s: font change code FF 80 .. FF is not written", where(line)))
			case l == 3:
				switch s.Text[i+1] {
				case 0x0D:
					line, width = line+1, 0
				case 0x60, 0x68, 0x63, 0x6B, 0x64, 0x6C, 0x65, 0x6D:
				default:
					errs = append(errs, fmt.Errorf("%s: unknown control code FF %02X FF", where(line), s.Text[i+1]))
				}
			case c == HardReturn:
				line, width = line+1, 0
			case c == 0x00:
				errs = append(errs, fmt.Errorf("%s: byte 0x00 in text", where(line)))
			case c == 0x07 || c == 0xFF:
				errs = append(errs, fmt.Errorf("%s: byte 0x%02X in text", where(line), c))
			case strings.IndexByte(Forbidden, c) >= 0:
				errs = append(errs, fmt.Errorf("%s: character %q is not on the printwheel", where(line), c))
			case c < 0x20 && c != Tab:
				errs = append(errs, fmt.Errorf("%s: control byte 0x%02X in text", where(line), c))
			default:
				width++
				if width == max+1 {
					errs = append(errs, fmt.Errorf("%s: longer than %d characters", where(line), max))
				}
			}
			i += l
		}
	}
	return errs
}

var be = binary.BigEndian

const linesPerPage = 54 // §1.14 item 1

// Paginate divides sections into pages of 54 lines, at line boundaries, as the PWP does.
func Paginate(secs []Section) [][]Section {
	var pages [][]Section
	var page []Section
	n := 0
	for _, s := range secs {
		start := 0
		for i := 0; i < len(s.Text); {
			l := tokenLen(s.Text, i)
			i += l
			if (l == 1 && s.Text[i-1] == HardReturn) || (l == 3 && s.Text[i-2] == HardReturn) {
				n++
				if n == linesPerPage && i < len(s.Text) {
					page = append(page, Section{s.Centered, s.Text[start:i]})
					pages, page, n, start = append(pages, page), nil, 0, i
				}
			}
		}
		page = append(page, Section{s.Centered, s.Text[start:]})
		if n == linesPerPage {
			pages, page, n = append(pages, page), nil, 0
		}
	}
	if len(page) > 0 {
		pages = append(pages, page)
	}
	return pages
}

// BuildPages makes the bytes of each page file, P0000001.BIN first (§1.15 step 4).
func BuildPages(doc Document) ([][]byte, error) {
	slot, _, _, err := PitchInfo(doc.Pitch)
	if err != nil {
		return nil, err
	}
	if len(doc.Sections) == 0 {
		return nil, errors.New("document has no sections")
	}
	for i, s := range doc.Sections {
		if len(s.Text) == 0 {
			return nil, fmt.Errorf("section %d is empty", i+1)
		}
	}
	pages := Paginate(doc.Sections)

	// Synthetic addresses (§1.2 item 4): each section's blocks start on a 0x1000 boundary.
	type sec struct {
		Section
		blocks [][]byte
		addrs  []uint32
	}
	addr := uint32(0x30000)
	var out [][]byte
	for pi, secs := range pages {
		page := pi + 1
		ss := make([]sec, len(secs))
		for i, s := range secs {
			ss[i] = sec{Section: s, blocks: splitBlocks(s.Text)}
			for range ss[i].blocks {
				ss[i].addrs = append(ss[i].addrs, addr)
				addr += 0x100
			}
			addr = (addr + 0xFFF) &^ 0xFFF
		}

		f := append([]byte(nil), headerTemplate...)
		be.PutUint32(f[0x10:], uint32(page))
		f[0x2A] = slot
		f[0x2D] = slot
		be.PutUint32(f[0x44:], 0)

		// Links name (page, section); sections are numbered from 1 on each page.
		y := firstY
		for i, s := range ss {
			h := make([]byte, sectionHeaderLen)
			num := i + 1
			last := len(s.blocks) - 1
			be.PutUint16(h[0x04:], uint16(num))
			switch {
			case i+1 < len(ss):
				be.PutUint32(h[0x00:], ss[i+1].addrs[0])
				be.PutUint16(h[0x08:], uint16(page))
				be.PutUint16(h[0x0A:], uint16(num+1))
			case page < len(pages):
				be.PutUint16(h[0x08:], uint16(page+1))
				be.PutUint16(h[0x0A:], 1)
			default:
				copy(h[0x06:0x0C], []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF})
			}
			switch {
			case i > 0:
				be.PutUint16(h[0x0E:], uint16(page))
				be.PutUint16(h[0x10:], uint16(num-1))
			case page > 1:
				be.PutUint16(h[0x0E:], uint16(page-1))
				be.PutUint16(h[0x10:], uint16(len(pages[page-2])))
			default:
				copy(h[0x0C:0x12], []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF})
			}
			height := Lines(s.Text) * lineHeight
			be.PutUint16(h[0x12:], 0x0168)
			be.PutUint16(h[0x14:], uint16(y))
			be.PutUint16(h[0x16:], 0x0708)
			be.PutUint16(h[0x18:], uint16(height))
			be.PutUint32(h[0x1A:], s.addrs[last])
			be.PutUint16(h[0x1E:], uint16(len(s.blocks[last])))
			flags := uint16(flagNormal)
			if s.Centered {
				flags = flagCentered
			}
			be.PutUint16(h[0x22:], flags)
			h[0x24], h[0x25] = 0xFF, 0xFF
			f = append(f, h...)
			y += height

			for j, text := range s.blocks {
				b := make([]byte, blockLen)
				if j < last {
					be.PutUint32(b[0x00:], s.addrs[j+1])
				}
				if j > 0 {
					be.PutUint32(b[0x04:], s.addrs[j-1])
				}
				// All text in the back part; the gap is spaces (§1.10 items 7, 8).
				be.PutUint16(b[0x0A:], uint16(len(text)))
				for k := blockHeaderLen; k < blockLen-len(text); k++ {
					b[k] = ' '
				}
				copy(b[blockLen-len(text):], text)
				f = append(f, b...)
			}
		}
		out = append(out, f)
	}
	return out, nil
}

// pagelist makes PAGELIST.BIN: one entry per page, as in §1.5 item 4.
func pagelist(n int) []byte {
	out := make([]byte, 16*n)
	for i := range n {
		e := out[16*i:]
		be.PutUint32(e[0x04:], 0x000311F6+uint32(i)*0x60)
		be.PutUint32(e[0x08:], uint32(i+1))
	}
	return out
}

// WriteDir writes a document directory (§1.15). It runs Check first and writes nothing on errors.
func WriteDir(dir string, doc Document) error {
	if errs := Check(doc); len(errs) > 0 {
		return errors.Join(errs...)
	}
	pages, err := BuildPages(doc)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// Remove page files from an earlier conversion into the same directory.
	old, _ := filepath.Glob(filepath.Join(dir, "P[0-9][0-9][0-9][0-9][0-9][0-9][0-9].BIN"))
	for _, f := range old {
		if err := os.Remove(f); err != nil {
			return err
		}
	}
	write := func(name string, data []byte) error {
		return os.WriteFile(filepath.Join(dir, name), data, 0o644)
	}
	if err := write("GLOBALS.BIN", globalsTemplate); err != nil {
		return err
	}
	if err := write("PAGELIST.BIN", pagelist(len(pages))); err != nil {
		return err
	}
	for i, p := range pages {
		if err := write(fmt.Sprintf("P%07d.BIN", i+1), p); err != nil {
			return err
		}
	}
	return nil
}

// ParsedSection is one section read from a page file.
type ParsedSection struct {
	Offset       int
	Header       []byte   // 38 bytes
	BlockHeaders [][]byte // 12 bytes each
	Text         []byte   // front + back text of all blocks, in file order
}

// Page is a parsed page file.
type Page struct {
	Header   []byte
	Sections []ParsedSection
	Tail     int // bytes after the last block; 0 in a good file
}

// Parse reads a page file. Blocks are read in file order, which is chain
// order in every known file (§1.6 item 4).
func Parse(d []byte) Page {
	var p Page
	p.Header = d[:min(len(d), fileHeaderLen)]
	off := fileHeaderLen
	for off+sectionHeaderLen <= len(d) {
		s := ParsedSection{Offset: off, Header: d[off : off+sectionHeaderLen]}
		off += sectionHeaderLen
		for off+blockLen <= len(d) {
			b := d[off : off+blockLen]
			front := int(be.Uint16(b[0x08:]))
			back := int(be.Uint16(b[0x0A:]))
			data := b[blockHeaderLen:]
			s.BlockHeaders = append(s.BlockHeaders, b[:blockHeaderLen])
			s.Text = append(s.Text, data[:min(front, blockDataLen)]...)
			s.Text = append(s.Text, data[blockDataLen-min(back, blockDataLen):]...)
			off += blockLen
			if be.Uint32(b) == 0 {
				break
			}
		}
		p.Sections = append(p.Sections, s)
	}
	p.Tail = len(d) - off
	return p
}

// Dump prints a page file in the format of tools/pwp_dump.py.
func Dump(w io.Writer, name string, d []byte) {
	fmt.Fprintln(w, "=====", name, len(d))
	for i := 0; i < fileHeaderLen; i += 16 {
		fmt.Fprintf(w, "%02x %s\n", i, hexSpaced(d[min(i, len(d)):min(i+16, len(d))]))
	}
	p := Parse(d)
	for _, s := range p.Sections {
		h := s.Header
		f := func(a int) int { return int(be.Uint16(h[a:])) }
		fmt.Fprintf(w, "SEG 0x%x %s\n", s.Offset, hexSpaced(h))
		fmt.Fprintf(w, "   num %d next (%d, %d, %d) prev (%d, %d, %d) y %d h %d len %d flags 0x%x\n",
			f(4), f(6), f(8), f(10), f(12), f(14), f(16), f(20), f(24), f(30), f(34))
		for _, bh := range s.BlockHeaders {
			fmt.Fprintf(w, "  blk %s\n", hexSpaced(bh))
		}
		fmt.Fprintf(w, "   TEXT %s\n", pyRepr(s.Text))
	}
	fmt.Fprintln(w, "tail", p.Tail)
}

func hexSpaced(b []byte) string {
	parts := make([]string, len(b))
	for i, c := range b {
		parts[i] = fmt.Sprintf("%02x", c)
	}
	return strings.Join(parts, " ")
}

// pyRepr formats bytes like Python's repr() of a bytes object.
func pyRepr(b []byte) string {
	q := byte('\'')
	if strings.IndexByte(string(b), '\'') >= 0 && strings.IndexByte(string(b), '"') < 0 {
		q = '"'
	}
	var sb strings.Builder
	sb.WriteString("b")
	sb.WriteByte(q)
	for _, c := range b {
		switch {
		case c == q || c == '\\':
			sb.WriteByte('\\')
			sb.WriteByte(c)
		case c == '\t':
			sb.WriteString(`\t`)
		case c == '\n':
			sb.WriteString(`\n`)
		case c == '\r':
			sb.WriteString(`\r`)
		case c < 0x20 || c >= 0x7F:
			fmt.Fprintf(&sb, `\x%02x`, c)
		default:
			sb.WriteByte(c)
		}
	}
	sb.WriteByte(q)
	return sb.String()
}
