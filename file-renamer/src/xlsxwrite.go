package main

// 폴더 목록 엑셀 파일 만들기 (A: 경로, B: 현재 파일명, C: 새 파일명 입력란)

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func xmlEsc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func inlineCell(ref, text string, style int) string {
	st := ""
	if style > 0 {
		st = fmt.Sprintf(` s="%d"`, style)
	}
	return fmt.Sprintf(`<c r="%s"%s t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, st, xmlEsc(text))
}

func WriteFileListXLSX(p string, files []string) error {
	var sh strings.Builder
	sh.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	sh.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`)
	sh.WriteString(fmt.Sprintf(`<dimension ref="A1:C%d"/>`, len(files)+1))
	sh.WriteString(`<sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="C2" activePane="bottomLeft" state="frozen"/><selection pane="bottomLeft" activeCell="C2" sqref="C2"/></sheetView></sheetViews>`)
	sh.WriteString(`<sheetFormatPr defaultRowHeight="16.5"/>`)
	sh.WriteString(`<cols><col min="1" max="1" width="70" customWidth="1"/><col min="2" max="2" width="45" customWidth="1"/><col min="3" max="3" width="45" customWidth="1"/></cols>`)
	sh.WriteString(`<sheetData>`)
	sh.WriteString(`<row r="1">` + inlineCell("A1", "경로 (수정하지 마세요)", 1) + inlineCell("B1", "현재 파일명", 1) + inlineCell("C1", "새 파일명 (여기에 입력)", 2) + `</row>`)
	for i, f := range files {
		r := i + 2
		sh.WriteString(fmt.Sprintf(`<row r="%d">`, r))
		sh.WriteString(inlineCell(fmt.Sprintf("A%d", r), f, 3))
		sh.WriteString(inlineCell(fmt.Sprintf("B%d", r), filepath.Base(f), 0))
		sh.WriteString(`</row>`)
	}
	sh.WriteString(`</sheetData>`)
	sh.WriteString(fmt.Sprintf(`<autoFilter ref="A1:C%d"/>`, len(files)+1))
	sh.WriteString(`<pageMargins left="0.7" right="0.7" top="0.75" bottom="0.75" header="0.3" footer="0.3"/>`)
	sh.WriteString(`</worksheet>`)

	parts := []struct{ name, body string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
			`<Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
			`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
			`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
			`</Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>` +
			`</Relationships>`},
		{"xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">` +
			`<sheets><sheet name="파일목록" sheetId="1" r:id="rId1"/></sheets>` +
			`<definedNames><definedName name="_xlnm._FilterDatabase" localSheetId="0" hidden="1">'파일목록'!$A$1:$C$` + fmt.Sprint(len(files)+1) + `</definedName></definedNames>` +
			`</workbook>`},
		{"xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
			`</Relationships>`},
		{"xl/styles.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
			`<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
			`<fonts count="3">` +
			`<font><sz val="11"/><name val="맑은 고딕"/><family val="3"/><charset val="129"/></font>` +
			`<font><b/><sz val="11"/><name val="맑은 고딕"/><family val="3"/><charset val="129"/></font>` +
			`<font><sz val="11"/><color rgb="FF808080"/><name val="맑은 고딕"/><family val="3"/><charset val="129"/></font>` +
			`</fonts>` +
			`<fills count="4">` +
			`<fill><patternFill patternType="none"/></fill>` +
			`<fill><patternFill patternType="gray125"/></fill>` +
			`<fill><patternFill patternType="solid"><fgColor rgb="FFD9D9D9"/><bgColor indexed="64"/></patternFill></fill>` +
			`<fill><patternFill patternType="solid"><fgColor rgb="FFFFF2CC"/><bgColor indexed="64"/></patternFill></fill>` +
			`</fills>` +
			`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>` +
			`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
			`<cellXfs count="4">` +
			`<xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>` +
			`<xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"/>` +
			`<xf numFmtId="0" fontId="1" fillId="3" borderId="0" xfId="0" applyFont="1" applyFill="1"/>` +
			`<xf numFmtId="0" fontId="2" fillId="0" borderId="0" xfId="0" applyFont="1"/>` +
			`</cellXfs>` +
			`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles>` +
			`</styleSheet>`},
		{"xl/worksheets/sheet1.xml", sh.String()},
	}

	f, err := os.Create(p)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	for _, pt := range parts {
		w, err := zw.Create(pt.name)
		if err != nil {
			f.Close()
			return err
		}
		if _, err := w.Write([]byte(pt.body)); err != nil {
			f.Close()
			return err
		}
	}
	if err := zw.Close(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
