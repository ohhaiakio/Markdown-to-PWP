# CLAUDE.md

This file has two parts.

- Part 1 is the definition of the Smith Corona PWP document file format. It uses ASD-STE100 style.
- Part 2 is project information: the converter requirements, the configuration design, the test fixtures, and the work history.

Part 1 is the reference for all code that reads or writes PWP files. If code and Part 1 do not agree, examine the fixtures and correct the incorrect one.

---

# Part 1: PWP document file format

## 1.1 Status labels

Each statement in Part 1 has one of these labels:

| Label | Meaning |
|---|---|
| CONFIRMED | A PWP machine loaded a file that has this property, or the PWP wrote this property in a file that it saved. |
| INFERRED | The data in the fixtures agrees with this statement. No test on the PWP machine examined it directly. |
| UNKNOWN | The function is not known. Copy the value from a template. Do not change it. |

If a statement has no label, it is CONFIRMED.

## 1.2 General rules

1. All multi-byte integers are big-endian.
2. "u16" is an unsigned 16-bit integer. "u32" is an unsigned 32-bit integer.
3. All offsets are hexadecimal and start at 0x00, unless the text gives a different base.
4. Some fields contain memory addresses from the PWP. The PWP does not use these values when it loads a file. Synthetic values are satisfactory. (CONFIRMED for the fields that Part 1 identifies as addresses.)
5. A zero address means "no item". A non-zero address means "an item exists".

## 1.3 Disk and directory

1. The disk is a 3.5 inch double-density (720 KB) disk.
2. Format the disk on the PWP. Do not format the disk on a PC.
3. A high-density (1.44 MB) disk is not used. (INFERRED)
4. Each document is a directory. The directory name is the document name.
5. The maximum length of a directory name is 8 characters. (INFERRED from the 8.3 name format)
6. A document directory contains these files:

| File | Length | Function |
|---|---|---|
| GLOBALS.BIN | 316 bytes | Font table and document settings |
| PAGELIST.BIN | 16 bytes for each page | Page list |
| Pnnnnnnn.BIN | Variable | One page of text. "nnnnnnn" is the page number, 7 decimal digits. |

7. A document can have one page file with the name P0000000.BIN. The PWP loads it and divides the text into pages. (CONFIRMED: a 97-line document in one P0000000.BIN loaded correctly.)
8. When the PWP saves a document, it writes one page file for each page.
9. The number in a page file name identifies the page. It does not give the page order. PAGELIST.BIN gives the page order (see 1.5). (CONFIRMED: the PWP saved TESTM12 as P0000002.BIN, P0000003.BIN and P0000004.BIN, and deleted P0000001.BIN from the disk.)

## 1.4 GLOBALS.BIN

1. Length: 316 bytes (0x13C).
2. The file starts with a font table. The table has 3 slots. Each slot is 44 bytes (0x2C).

| Slot | Offset | Name | Point size (INFERRED) | Pitch |
|---|---|---|---|---|
| 0 | 0x00 | Courier | 10 | 10 |
| 1 | 0x2C | Courier | 10 | 12 |
| 2 | 0x58 | Courier | 8 | 15 |

3. Slot layout, offset from the start of the slot:

| Offset | Size | Content |
|---|---|---|
| 0x00 | u32 | Memory address |
| 0x04 | 32 bytes | Font name, ASCII, padded with 0x00 |
| 0x24 | u8 | Point size (INFERRED) |
| 0x25 | u8 | Pitch, in characters per inch |
| 0x26 | 3 bytes | 0x00 |
| 0x29 | u8 | Slot index |
| 0x2A | u8 | Slot index |
| 0x2B | u8 | 0x00 |

4. The data from 0x84 to the end is UNKNOWN.
5. Between saves, only the memory addresses change. (CONFIRMED by comparison of all GLOBALS.BIN files in the fixtures.)
6. To write GLOBALS.BIN, copy a template file without changes.

## 1.5 PAGELIST.BIN

1. The file has one 16-byte entry for each page.
2. Entry layout:

| Offset | Size | Content |
|---|---|---|
| 0x00 | u32 | UNKNOWN. 0x00000000 or a memory address. |
| 0x04 | u32 | Memory address |
| 0x08 | u32 | Page number |
| 0x0C | u32 | UNKNOWN. 0 or 1. The PWP accepts both values. |

3. The page number agrees with the number in the page file name.
4. To write a one-page document as P0000001.BIN, use this entry:
   `00 00 00 00 00 03 11 F6 00 00 00 01 00 00 00 00`
5. The entries are in page order. The PWP writes one entry for each page file. (CONFIRMED)
6. To write a document with n pages, write n entries. Entry k has the page number k at 0x08. The other fields are the same as in item 4, but with a different synthetic address at 0x04. (INFERRED. Test document: TESTP.)

## 1.6 Page file structure

1. A page file has this sequence:
   1. The file header. Length: 76 bytes (0x00 to 0x4B).
   2. One or more sections.
2. A section has this sequence:
   1. The section header. Length: 38 bytes.
   2. One or more text blocks. Each block is 256 bytes.
3. The first section header starts at 0x4C.
4. The blocks of a section follow the section header immediately, in chain order.
5. The next section header follows the last block of the previous section immediately.
6. There is no data after the last block of the last section.

## 1.7 File header (0x00 to 0x4B)

| Offset | Size | Content | Status |
|---|---|---|---|
| 0x00 | 8 bytes | 0x00 | CONFIRMED |
| 0x08 | u32 | Memory address | CONFIRMED |
| 0x0C | u32 | Memory address | CONFIRMED |
| 0x10 | u32 | Page number. Agrees with the file name. | CONFIRMED |
| 0x14 | u16 | 0x0048 (72) | UNKNOWN |
| 0x16 | u16 | 0x0048 (72) | UNKNOWN |
| 0x18 | u16 | 0x0168 (360) | UNKNOWN |
| 0x1A | u16 | 0x0870 (2160) | UNKNOWN |
| 0x1C | u16 | 0x0318 (792) | UNKNOWN |
| 0x1E | u16 | 0x09F6 (2550) | UNKNOWN |
| 0x20 | 4 bytes | FF FF FF FF | UNKNOWN |
| 0x24 | u32 | 0x00000168 | UNKNOWN |
| 0x28 | 2 bytes | 0x00 | UNKNOWN |
| 0x2A | u8 | Font slot index (see 1.4) | CONFIRMED for slots 0 and 1. INFERRED for slot 2. |
| 0x2B | 2 bytes | 0x00 | UNKNOWN |
| 0x2D | u8 | Font slot index. Write the same value as 0x2A. | CONFIRMED for slots 0 and 1 |
| 0x2E | 2 bytes | 0x00 | UNKNOWN |
| 0x30 | 6 bytes | 00 01 00 00 00 01 | UNKNOWN. The byte at 0x33 is 0 or 1 in PWP saves. The value is not related to the page position. The PWP loads both values. |
| 0x36 | u32 | Memory address | CONFIRMED |
| 0x3A | 6 bytes | 0x00 | UNKNOWN |
| 0x40 | u16 | 0x000C (12) | UNKNOWN. Possibly the line height in points. |
| 0x42 | u16 | 0x0168 (360) | UNKNOWN |
| 0x44 | 4 bytes | Write 0x00000000. The PWP writes different values. It accepts 0x00000000. | CONFIRMED |
| 0x48 | 4 bytes | 0x00 | UNKNOWN |

Do not use the 0x00 to 0x4B data from a page file that has a different page structure without examination. Use testdata/testl_pwp_saved/P0000001.BIN as the template for page 1.

## 1.8 Section header (38 bytes)

| Offset | Size | Content | Status |
|---|---|---|---|
| 0x00 | u32 | Address of the next section. 0 for the last section. | CONFIRMED |
| 0x04 | u16 | Section number. The first section is 1. | CONFIRMED |
| 0x06 | 6 bytes | Link to the next section: u16 0x0000, u16 page number, u16 next section number. FF FF FF FF FF FF for the last section. | CONFIRMED |
| 0x0C | 6 bytes | Link to the previous section: u16 0x0000, u16 page number, u16 previous section number. FF FF FF FF FF FF for the first section. | CONFIRMED |
| 0x12 | u16 | 0x0168 | UNKNOWN |
| 0x14 | u16 | Vertical start position, in points (1/72 inch), from the top of the page | CONFIRMED |
| 0x16 | u16 | 0x0708 | UNKNOWN |
| 0x18 | u16 | Height, in points | CONFIRMED |
| 0x1A | u32 | Address of the last block of the section | CONFIRMED (synthetic values work) |
| 0x1E | u16 | Number of text bytes in the last block of the section | INFERRED. One fixture has a smaller value. It is possibly the cursor offset. |
| 0x20 | u16 | 0x0000 | UNKNOWN |
| 0x22 | u16 | Section flags (see 1.9) | CONFIRMED |
| 0x24 | 2 bytes | FF FF | UNKNOWN |

Rules:

1. The vertical start of the first section is 72.
2. The vertical start of each other section is the vertical start of the previous section plus the height of the previous section.
3. Height = number of lines x 12. (CONFIRMED for single line spacing at pitch 10 and 12.)
4. Number of lines = number of hard returns + number of soft returns + 1 if the section text does not end with a hard return or a soft return.
5. Sections that are on different pages are linked. The link contains the page number of the other section. (CONFIRMED in PWP saves.)
   1. The last section of a page: the next-section address is 0. The link to the next section contains the next page number and the number of the first section on that page.
   2. The first section of a page: the link to the previous section contains the previous page number and the number of the last section on that page.
   3. The last section of the last page: the next link is FF FF FF FF FF FF.
6. A section number identifies a section only on its page. Different pages can use the same numbers. The PWP does not always start at 1. Generated files start at 1 on each page. (INFERRED as satisfactory. Test document: TESTP.)
7. The vertical start of the first section of each page is 72.
8. Older files from P0000000.BIN have one section with section number 0, both links FF FF FF FF FF FF, and next-section address 0. The PWP loads this form. New files must use the numbered form above.

## 1.9 Section flags

| Value | Meaning |
|---|---|
| 0x0011 | Normal text |
| 0x0041 | Centered text |

1. Bit 0x0040 is the center flag.
2. The PWP centers each line of a centered section when it shows and prints the text. The file does not contain spaces for the centering.
3. Consecutive centered lines are in one section.
4. A blank line after the last centered line is part of the centered section. (CONFIRMED in PWP-saved files.)
5. Each change between centered and normal text starts a new section.
6. The PWP recenters a line in a centered section after an edit. (CONFIRMED on a generated file.)

## 1.10 Text block (256 bytes)

| Offset | Size | Content |
|---|---|---|
| 0x00 | u32 | Address of the next block in the section. 0 for the last block. |
| 0x04 | u32 | Address of the previous block in the section. 0 for the first block. |
| 0x08 | u16 | Front length |
| 0x0A | u16 | Back length |
| 0x0C | 244 bytes | Data area |

1. The data area is a gap buffer.
2. The front text starts at the first byte of the data area. Its length is the front length.
3. The back text ends at the last byte of the data area. Its length is the back length.
4. The text of the block is the front text, then the back text.
5. The bytes between the front text and the back text are the gap. The PWP ignores the gap.
6. Front length + back length must be 244 or less.
7. Fill the gap with spaces (0x20). (CONFIRMED to work.)
8. A block can have all text in the front part or all text in the back part. The PWP writes both forms. Generated files put all text in the back part (front length 0). Both forms load.
9. Put approximately 150 bytes of text in each block. The PWP uses 146 to 152 bytes in each block when it saves. A full block is possibly a problem for edits. (INFERRED)
10. Do not divide a control sequence (see 1.12) between two blocks. (INFERRED as necessary. Generated files obey this rule.)
11. The text of a section is the text of all its blocks, in chain order.

## 1.11 Characters

1. The PWP uses one byte for each character.
2. Printable characters:

| Bytes | Characters | Status |
|---|---|---|
| 0x20 to 0x7E | ASCII, with the exceptions in item 3 | CONFIRMED on the screen |
| 0xBF | ¢ (cent sign) | CONFIRMED |
| 0xF7 | ¼ | CONFIRMED |
| 0xF8 | ½ | CONFIRMED |
| 0x80 to 0xFE, other values | The PWP shows them. The glyphs are not identified. The printwheel possibly cannot print them. | UNKNOWN |

3. These ASCII characters are not on the keyboard or the printwheel: `` ` `` `~` `<` `>` `\` `^` `{` `}` `|`. The screen can show them. Do not write them. (`` ` `` and `~`: CONFIRMED not printable. Others: INFERRED from the keyboard.)
4. Do not write 0x00 in text. 0x00 in text caused a crash.

## 1.12 Control bytes and control sequences

| Bytes | Meaning | Status |
|---|---|---|
| 0D | Hard return. Ends a paragraph or a line. | CONFIRMED |
| FF 0D FF | Soft return. A word-wrap line break. | CONFIRMED |
| 09 | Tab | CONFIRMED |
| 07 | UNKNOWN. The ASCII export changes it to a space. Possibly a required space. Do not write it. | UNKNOWN |
| FF 60 FF | Bold on | CONFIRMED |
| FF 68 FF | Bold off | CONFIRMED |
| FF 63 FF | Underline on | CONFIRMED |
| FF 6B FF | Underline off | CONFIRMED |
| FF 64 FF | Superscript on | CONFIRMED |
| FF 6C FF | Superscript off | CONFIRMED |
| FF 65 FF | Subscript on | CONFIRMED |
| FF 6D FF | Subscript off | CONFIRMED |
| FF 01 FF | UNKNOWN. Found after the word "Stop" in a test of the stop function. Do not write it. | UNKNOWN |
| FF 80 00 00 80 FF | Possibly a font change to slot 0. The 2 middle bytes are possibly the slot index. Do not write it. | UNKNOWN |
| FF 08 FF | Found only in the gap and in damaged data. Do not write it. | UNKNOWN |

Rules for attributes:

1. The "off" code is the "on" code plus 0x08.
2. Attributes are independent. The "off" codes do not have to be in the reverse order of the "on" codes. (CONFIRMED: bold on, underline on, text, bold off, underline off.)
3. An attribute code has no width on the line.
4. An "on" code followed immediately by its "off" code is permitted. The PWP keeps it.

## 1.13 Line width and word wrap

1. The line is 6 inches. (INFERRED from the measurements in item 2.)
2. Line capacity:

| Pitch | Characters for word wrap | Maximum characters (word without spaces) | Status |
|---|---|---|---|
| 10 | 60 | 61 | CONFIRMED |
| 12 | 72 | 73 | CONFIRMED |
| 15 | 90 | 91 | INFERRED |

3. The text must contain a soft return (FF 0D FF) at each word-wrap point. If a line is longer than the line capacity and has no soft return, the PWP shows the text as one line and stops (crash). (CONFIRMED)
4. A soft return replaces the space at the wrap point. The space is not in the file.
5. Count only printable characters for the line length. Do not count attribute codes.
6. A word that is longer than the word-wrap width: divide it at the maximum character count. (INFERRED from PWP behavior.)
7. Wrap at the word-wrap width in item 2. If the wrap width is smaller, the PWP reformats the full document. The reformat operation can show incorrect characters on the screen. (CONFIRMED for a wrap width of 56 at pitch 10.)

## 1.14 Pages

1. A page has 54 lines at single line spacing. (CONFIRMED at pitch 10 and 12. INFERRED at pitch 15.)
2. The PWP divides pages at a line boundary. A paragraph can continue on the next page.
   1. If a section continues on the next page, the PWP divides it into two sections. Both sections have the same flags.
   2. A line that ends with a soft return can be the last line of a page. The soft return stays at the end of the page.
3. A text that is longer than one page loads correctly from one page file with 1 section. The PWP makes the pages when it saves. (CONFIRMED for P0000000.BIN with the older section form.)
4. One generated page file with 10 sections and more than 54 lines loads correctly at pitch 10, 12 and 15. The PWP makes the pages when it saves. (CONFIRMED: TESTM, TESTM12, TESTM15.)
5. Generated files divide the text into pages of 54 lines with the method in item 2. Each page is one page file. (The page breaks agree with the PWP save of TESTM12. Loading on the PWP is not tested. Test document: TESTP.)

## 1.15 Procedure: write a document

1. Make a directory with the document name. Use 8 characters or fewer.
2. Copy GLOBALS.BIN from testdata/testl_pwp_saved without changes.
3. Divide the text into sections. Start a new section at each change between centered and normal text.
4. Divide the sections into pages of 54 lines (1.14).
5. Write PAGELIST.BIN with one entry for each page (1.5).
6. For each page k, write the page file with the number k (P0000001.BIN, P0000002.BIN, ...):
   1. Copy bytes 0x00 to 0x4B from testdata/testl_pwp_saved/P0000001.BIN.
   2. Write the page number k at 0x10.
   3. Write the font slot index at 0x2A and at 0x2D.
   4. Write 0x00000000 at 0x44.
   5. For each section of the page, write the section header (1.8) and the text blocks (1.10).
5. Do the checks in 1.16.

## 1.16 Checks before output

1. No line is longer than the line capacity for the pitch.
2. Each wrap point has a soft return.
3. The text contains no 0x00 byte.
4. The text contains no character from 1.11, item 3.
5. No control sequence is divided between two blocks.
6. In each block, front length + back length is 244 or less.
7. The section links, the section numbers, and the vertical positions agree with the rules in 1.8.

---

# Part 2: Project information

This part is not in STE style.

## 2.1 Background

- Target machine: Smith Corona PWP 425 personal word processor. Floppy drive confirmed working.
- Files are moved between the PWP disk and a Linux PC. Writing files from Linux onto a PWP-formatted disk works (tested by modifying one byte of a PWP-saved document; it loaded on the PWP).
- The format was reverse engineered in one session by generating test documents, loading them on the PWP, and comparing PWP re-saves. Every CONFIRMED item in Part 1 came from a test on the machine.
- The user tests generated files on the real PWP. Any change to the writer that touches Part 1 behavior should come with a small test document the user can load. Keep test document directory names to 8 characters.

## 2.2 Goal

A Go command-line tool that converts Markdown (and plain text) into a PWP document directory that the PWP 425 can load, edit, and print.

Why Go: a single compiled binary per platform (Linux ELF and Windows EXE), no runtime, cross-compilation, and a real Markdown parser (goldmark is the suggested choice).

## 2.3 Configuration design (agreed)

- Conversion options live in JSON.
- `default.json` lives in the source tree and is compiled into the binary with Go's `embed` package.
- At runtime the binary looks for `config.json` in the same directory as the executable (use `os.Executable()`, resolve symlinks). If present, it is decoded on top of the embedded defaults: decode defaults into the config struct, then decode `config.json` into the same struct. Keys present override; missing keys keep their default. This is the deliberate "fewest lines" approach to partial overrides.
- Reject unknown keys in `config.json` (`json.Decoder.DisallowUnknownFields()`), so a misspelled key is an error, not a silently ignored setting.
- `--dump-config` prints the embedded defaults as JSON so the user can start a `config.json` from them.
- Wrap width is NOT a config option. It is derived from pitch (Part 1, 1.13).

## 2.4 Conversion features (agreed so far)

- Pitch: 10, 12, or 15. Sets the font slot (Part 1, 1.4 and 1.7) and the wrap width. 15 pitch is untested on the machine.
- Headings h1 to h6: each configurable as any combination of bold, underline, all caps, and center.
- Markdown emphasis (`*text*` / `_text_`): the PWP has no italic. Map to underline by default (configurable).
- Markdown strong (`**text**`): bold.
- Centering mode: "native" (section flag 0x0041, the PWP recenters on edit) or "spaces" (pad with spaces; prints the same, does not recenter on edit). Native is tested and working.
- Unsupported characters (Part 1, 1.11 item 3, plus any non-ASCII without a mapping): configurable action, "warn", "strip", or "error", plus a substitution table.
- Unicode mappings built in: ¢ to 0xBF, ½ to 0xF8, ¼ to 0xF7. The user does not care much about ½ and ¼.
- Markdown that leans on unavailable characters (code blocks, tables with `|`, raw HTML) should produce warnings.
- Lists: `  - item` (two spaces, dash, space) and `  1. item`. Each nested level adds 2 spaces. Wrapped lines go back to the left margin, with no hanging indent. A hanging indent made of spaces breaks when the PWP rewraps an edited paragraph. Revisit this if the PWP's own indent or justification options turn out to be usable (see 2.5).

Draft `default.json` (field names are a suggestion; finalize in the next session):

```json
{
  "pitch": 10,
  "centering": "native",
  "headings": {
    "h1": { "bold": true,  "underline": false, "caps": true,  "center": true  },
    "h2": { "bold": true,  "underline": true,  "caps": false, "center": false },
    "h3": { "bold": true,  "underline": false, "caps": false, "center": false },
    "h4": { "bold": false, "underline": true,  "caps": false, "center": false },
    "h5": { "bold": false, "underline": true,  "caps": false, "center": false },
    "h6": { "bold": false, "underline": false, "caps": false, "center": false }
  },
  "emphasis": "underline",
  "strong": "bold",
  "unsupported_chars": "warn",
  "substitutions": { "~": "-", "`": "'", "{": "(", "}": ")", "<": "(", ">": ")", "\\": "/", "|": "/", "^": "" }
}
```

## 2.5 Open items

- Multi-page output: one long page file loads, but the writer now makes pages like the PWP (user's choice, after an edit and re-save of TESTM12 gave odd results). TESTP / TESTP12 / TESTP15 must be loaded to confirm.
- 15 pitch: TESTM15 loaded (slot index 2, 90-column wrap). It is not confirmed that 90 is the PWP's own wrap width.
- Section header field at 0x1E: last-block length or cursor offset. Last-block length works.
- Unknown codes FF 01 FF, 07, FF 80 00 00 80 FF, FF 08 FF. Not needed for the converter.
- PWP indent / justification options: the user will look at them on the machine and bring a test document if they are worth using. They could give lists a real hanging indent.
- Block quotes and horizontal rules: planned as a 4-space first-line indent and a full-width line of `-`. Not reviewed yet.
- Paragraph spacing: the tests used a blank line (two hard returns) between paragraphs.

## 2.6 Test fixtures (testdata/)

All files are real PWP output unless marked "generated". File names are the original names from the disk.

| Directory | Contents | Use |
|---|---|---|
| sample01_first | First PWP-saved document, 10 pitch, P0000000.BIN, one old-form section. Has bold, superscript, subscript, tab, cent sign, stop code. Gap contains stale text. | Gap buffer, old section form, GLOBALS and PAGELIST templates |
| formatting_12pitch | Clean attribute sample: bold, underline, super, sub, bold+underline. 12 pitch. Gibberish lines show 73-character hard wrap. | Attribute codes, font slot 1, 12-pitch width |
| center_10pitch | Normal line, centered line, normal text. 10 pitch, P0000001.BIN only. Contains ½, ¼, and the FF 80 00 00 80 FF code. | Section headers, center flag |
| center2_12pitch | Two consecutive centered lines in one section. 12 pitch, P0000001.BIN only. Contains 0x07 and an empty underline pair. | Consecutive centered lines, pitch-independent vertical units |
| twopage | PWP re-save of a generated document, rewrapped to 60 and split into P0000001.BIN (54 lines) and P0000002.BIN (30 lines), with a centered line and an underlined line on page 2. Saved after a messy reformat. | Pagination, multi-page PAGELIST. Use with care. |
| charset_10pitch | Generated character test, then re-saved by the PWP with every keyboard character typed at the end. | Character set |
| testl_generated | Generated: 3 sections (normal, centered, normal with bold/underline/both). Loaded correctly on the PWP. | Golden output for the writer |
| testm12_pwp_saved | PWP re-save of generated TESTM12 (one 132-line P0000001.BIN) after a small edit ("Ut" to "Uttttt" on page 2). Saved as P0000002 to P0000004; P0000001 deleted from disk. | Pagination, cross-page section links, page file numbering |
| testl_pwp_saved | The PWP re-save of testl_generated after the user typed "aaa" into a centered line and "add" at the end. | Header template for new files. Compare writer output to it field by field, ignoring memory addresses and edited text. |

## 2.7 Test history (evidence for Part 1)

| Test | Generated content | Result on PWP | Conclusion |
|---|---|---|---|
| A, B | Header + text with no gap padding | Crash: "not enough memory" | Text location is not header end |
| C | Original file, one byte changed | Loaded | Linux file copy works |
| D | Header + original 101-byte gap + short lines | Loaded (with stale text visible) | Block structure matters |
| E | As D with zero gap | Crash after one line | Text was read from the gap; 0x00 in text crashes |
| F | As D with long paragraphs | Loaded, wrapped only after cursor movement; text lost past one block | Block length cannot exceed 244 |
| G | Correct blocks, soft returns at 56 | Loaded | Block model correct |
| H | Correct blocks, no soft returns | One line, crash | Soft returns are required |
| TESTI2 | 97 lines, one P0000000.BIN, soft returns at 56 | Loaded; PWP repaginated to 2 pages and rewrapped to 60 | Single page file OK; wrap at 60 |
| TESTJ, TESTK | 60-column wrap, space-centered title, ASCII and 0x80 to 0xFE character lists | Loaded and displayed | Character set |
| TESTL | Native centering, sections, attributes | Loaded; edits recentered; re-saved cleanly | Section model and attribute codes correct |
| TESTL2 | TESTL written by the Go code | Loaded | Go writer correct |
| TESTM, TESTM12, TESTM15 | One P0000001.BIN, 10 sections, 152/132/112 lines, pitch 10/12/15, underline across a soft return | All loaded. TESTM12 edited and re-saved: 3 pages of 54/54/24 lines, odd behavior during the edit | Long single page file loads; 54 lines per page at pitch 12; slot 2 loads |

## 2.8 Tools

- `tools/pwp_dump.py`: Python script that prints the file header, each section header (decoded), each block header, and the joined text of each section. Usage: `python3 tools/pwp_dump.py <Pnnnnnnn.BIN>...`.
- `pwp.Dump` (Go) prints the same output. A test checks it against the Python script on every page fixture. It will be the `md2pwp dump` subcommand.
- Test documents for the machine: `PWP_OUT=$PWD/out go test ./... -run TestWriteTestDocs` writes them to `out/`. `out/` is used to move files between the dev and test computers.

## 2.9 Status (2026-12-08)

Code layout (kept deliberately shallow): `main.go` + `default.json` at the root (not written yet); `convert/convert.go` (character mapping, word wrap, attribute codes, sections, plain text); `pwp/pwp.go` (write, parse, dump, §1.16 checks; templates in `pwp/template/`).

Done:
- `pwp`: output is byte-identical to `testl_generated/P0000001.BIN`, except the header fields taken from the `testl_pwp_saved` template. Synthetic addresses follow the golden pattern: each section's blocks start on a 0x1000 boundary, 0x100 apart.
- `convert`: reproduces the golden section text from paragraphs, including the wrap points. Attributes are turned off in reverse order. An attribute that does not continue onto the next line is turned off before the soft return.

- Pagination: `pwp.Paginate` divides at 54 lines, in the same way as the PWP. `TestPagesMatchPWP` checks it against testdata/testm12_pwp_saved. `WriteDir` writes P0000001..n and an n-entry PAGELIST, and deletes old page files in the output directory.

Waiting for tests on the PWP (all in `out/`):
- TESTP / TESTP12 / TESTP15: the TESTM content as 3 generated page files at pitch 10 / 12 / 15. Check that it loads, that the page breaks are as generated, and that an edit and re-save work.

Next: Milestone 3. Markdown with goldmark, config loading (embedded `default.json`, `config.json` next to the executable, `DisallowUnknownFields`), and the CLI `md2pwp in.md [-o DIR] [--pitch N] [--dump-config]` plus `md2pwp dump FILE...`.

Milestone 3 also writes README.md in ASD-STE100 style, with no conversational text. It must name the target model (Smith Corona PWP 425) and state the limitations: the character set, no italic, 720 KB disk formatted on the PWP, 8-character document names, untested 15 pitch, wrapped list items go back to the margin, and the warnings for code blocks, tables and HTML.

