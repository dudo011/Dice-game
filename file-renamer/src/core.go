package main

// 플랫폼 독립 핵심 로직: 입력 파싱(xlsx/클립보드), 검증, 이름 변경, 되돌리기, 기록 파일

import (
	"archive/zip"
	"bufio"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Pair : 엑셀 한 행(A열 경로, B열 새 파일명)
type Pair struct {
	Line    int
	A, B, C string
}

// NewName : C열(새 파일명)이 있으면 C열, 없으면 B열을 새 파일명으로 사용
// (A·B·C 양식: B=현재 파일명, C=새 파일명 / A·B 양식: B=새 파일명)
func (p Pair) NewName() string {
	if p.C != "" {
		return p.C
	}
	return p.B
}

// Row : 검증을 마친 변경 계획 한 건
type Row struct {
	Line    int
	Src     string // 원래 전체 경로
	NewName string // 최종 새 파일명
	Dst     string // 새 전체 경로
	OK      bool   // 실행 대상 여부
	Skip    bool   // 제외(머리글, 빈 칸, 변경 없음)
	Msg     string // 오류·제외 사유
	Note    string // 참고(확장자 자동 추가 등)
}

// Done : 실행된 변경 한 건 (되돌리기용)
type Done struct {
	Old, New string
}

func cleanCell(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "\"")
	return strings.TrimSpace(s)
}

// ---------- 입력: 클립보드(엑셀에서 복사한 탭 구분 텍스트) ----------

func ParseClipboardText(s string) []Pair {
	var out []Pair
	s = strings.ReplaceAll(s, "\r\n", "\n")
	for i, line := range strings.Split(s, "\n") {
		cols := strings.Split(line, "\t")
		p := Pair{Line: i + 1, A: cleanCell(cols[0])}
		if len(cols) > 1 {
			p.B = cleanCell(cols[1])
		}
		if len(cols) > 2 {
			p.C = cleanCell(cols[2])
		}
		if p.A == "" && p.B == "" && p.C == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}

// ---------- 입력: xlsx (첫 번째 시트의 A, B열) ----------

type xRel struct {
	ID     string `xml:"Id,attr"`
	Target string `xml:"Target,attr"`
}
type xRels struct {
	Rels []xRel `xml:"Relationship"`
}
type xWorkbook struct {
	Sheets []struct {
		Name string `xml:"name,attr"`
		RID  string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
	} `xml:"sheets>sheet"`
}
type xText struct {
	T  string `xml:"t"`
	Rs []struct {
		T string `xml:"t"`
	} `xml:"r"`
}

func (x xText) String() string {
	if len(x.Rs) == 0 {
		return x.T
	}
	var b strings.Builder
	b.WriteString(x.T)
	for _, r := range x.Rs {
		b.WriteString(r.T)
	}
	return b.String()
}

type xSST struct {
	SI []xText `xml:"si"`
}
type xCell struct {
	R  string `xml:"r,attr"`
	T  string `xml:"t,attr"`
	V  string `xml:"v"`
	IS *xText `xml:"is"`
}
type xSheet struct {
	Rows []struct {
		R     int     `xml:"r,attr"`
		Cells []xCell `xml:"c"`
	} `xml:"sheetData>row"`
}

func readZipFile(zr *zip.ReadCloser, name string) ([]byte, error) {
	for _, f := range zr.File {
		if strings.EqualFold(f.Name, name) {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return io.ReadAll(rc)
		}
	}
	return nil, fs.ErrNotExist
}

func colIndex(ref string) int { // "B12" -> 1
	n := 0
	for _, c := range ref {
		if c >= 'A' && c <= 'Z' {
			n = n*26 + int(c-'A'+1)
		} else if c >= 'a' && c <= 'z' {
			n = n*26 + int(c-'a'+1)
		} else {
			break
		}
	}
	return n - 1
}

var ErrNotXLSX = errors.New("not xlsx")

func ParseXLSX(p string) ([]Pair, error) {
	zr, err := zip.OpenReader(p)
	if err != nil {
		return nil, ErrNotXLSX
	}
	defer zr.Close()

	// 첫 번째 시트 경로 찾기
	sheetPath := "xl/worksheets/sheet1.xml"
	if wbData, err := readZipFile(zr, "xl/workbook.xml"); err == nil {
		var wb xWorkbook
		if xml.Unmarshal(wbData, &wb) == nil && len(wb.Sheets) > 0 {
			if relData, err := readZipFile(zr, "xl/_rels/workbook.xml.rels"); err == nil {
				var rels xRels
				if xml.Unmarshal(relData, &rels) == nil {
					for _, r := range rels.Rels {
						if r.ID == wb.Sheets[0].RID {
							t := strings.ReplaceAll(r.Target, "\\", "/")
							if strings.HasPrefix(t, "/") {
								sheetPath = strings.TrimPrefix(t, "/")
							} else {
								sheetPath = path.Clean("xl/" + t)
							}
						}
					}
				}
			}
		}
	}

	var sst xSST
	if d, err := readZipFile(zr, "xl/sharedStrings.xml"); err == nil {
		_ = xml.Unmarshal(d, &sst)
	}
	data, err := readZipFile(zr, sheetPath)
	if err != nil {
		return nil, fmt.Errorf("시트를 찾을 수 없습니다: %v", err)
	}
	var sh xSheet
	if err := xml.Unmarshal(data, &sh); err != nil {
		return nil, fmt.Errorf("시트를 읽을 수 없습니다: %v", err)
	}

	val := func(c xCell) string {
		switch c.T {
		case "s":
			i, err := strconv.Atoi(strings.TrimSpace(c.V))
			if err == nil && i >= 0 && i < len(sst.SI) {
				return sst.SI[i].String()
			}
			return ""
		case "inlineStr":
			if c.IS != nil {
				return c.IS.String()
			}
			return ""
		case "e":
			return ""
		default:
			return c.V
		}
	}

	var out []Pair
	for ri, row := range sh.Rows {
		line := row.R
		if line == 0 {
			line = ri + 1
		}
		var a, b, c3 string
		for ci, c := range row.Cells {
			idx := ci
			if c.R != "" {
				idx = colIndex(c.R)
			}
			switch idx {
			case 0:
				a = val(c)
			case 1:
				b = val(c)
			case 2:
				c3 = val(c)
			}
		}
		a, b, c3 = cleanCell(a), cleanCell(b), cleanCell(c3)
		if a == "" && b == "" && c3 == "" {
			continue
		}
		out = append(out, Pair{Line: line, A: a, B: b, C: c3})
	}
	return out, nil
}

// ---------- 검증 ----------

const invalidChars = `\/:*?"<>|`

var reserved = map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true}

func checkName(n string) string {
	if strings.ContainsAny(n, invalidChars) {
		return `새 파일명에 사용할 수 없는 문자( \ / : * ? " < > | )가 있음`
	}
	for _, r := range n {
		if r < 32 {
			return "새 파일명에 제어 문자가 있음"
		}
	}
	if strings.HasSuffix(n, ".") || strings.HasSuffix(n, " ") {
		return "새 파일명이 마침표나 공백으로 끝남"
	}
	base := strings.ToUpper(strings.TrimSuffix(n, filepath.Ext(n)))
	if reserved[base] {
		return "Windows 예약어는 파일명으로 쓸 수 없음"
	}
	if len([]rune(n)) > 240 {
		return "새 파일명이 너무 김"
	}
	return ""
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func BuildPlan(pairs []Pair) []Row {
	rows := make([]Row, 0, len(pairs))
	for _, p := range pairs {
		r := Row{Line: p.Line, Src: p.A}
		switch {
		case p.A == "":
			r.Skip, r.Msg = true, "A열(경로)이 비어 있음"
		case !strings.ContainsAny(p.A, `\/`):
			r.Skip, r.Msg = true, "A열이 경로가 아님(머리글로 보고 제외)"
		case p.NewName() == "":
			r.Skip, r.Msg = true, "새 파일명이 비어 있음"
		}
		if r.Skip {
			rows = append(rows, r)
			continue
		}
		name := p.NewName()
		if msg := checkName(name); msg != "" {
			r.Msg = msg
			rows = append(rows, r)
			continue
		}
		if ext := filepath.Ext(p.A); ext != "" && !strings.EqualFold(filepath.Ext(name), ext) {
			name += ext
			r.Note = "확장자 " + ext + " 자동 추가"
		}
		r.NewName = name
		r.Dst = filepath.Join(filepath.Dir(p.A), name)
		switch {
		case !isFile(p.A):
			r.Msg = "원본 파일이 없음(경로 확인 필요)"
		case filepath.Base(p.A) == name:
			r.Skip, r.Msg = true, "현재 이름과 같음(변경 없음)"
		case exists(r.Dst) && !strings.EqualFold(r.Dst, p.A):
			r.Msg = "같은 이름의 파일이 이미 있음"
		default:
			r.OK = true
		}
		rows = append(rows, r)
	}

	// 중복 검사: 같은 원본이 두 번, 또는 서로 다른 원본이 같은 새 이름
	srcCount, dstCount := map[string]int{}, map[string]int{}
	for _, r := range rows {
		if r.OK {
			srcCount[strings.ToLower(r.Src)]++
			dstCount[strings.ToLower(r.Dst)]++
		}
	}
	for i := range rows {
		r := &rows[i]
		if !r.OK {
			continue
		}
		if srcCount[strings.ToLower(r.Src)] > 1 {
			r.OK, r.Msg = false, "같은 원본 파일이 목록에 두 번 이상 있음"
		} else if dstCount[strings.ToLower(r.Dst)] > 1 {
			r.OK, r.Msg = false, "새 파일명이 다른 행과 겹침"
		}
	}
	return rows
}

type Summary struct{ Total, OK, Err, Skip int }

func Summarize(rows []Row) Summary {
	s := Summary{Total: len(rows)}
	for _, r := range rows {
		switch {
		case r.OK:
			s.OK++
		case r.Skip:
			s.Skip++
		default:
			s.Err++
		}
	}
	return s
}

func PreviewText(rows []Row) string {
	s := Summarize(rows)
	var b strings.Builder
	fmt.Fprintf(&b, "총 %d행  |  변경 가능 %d건  |  확인 필요 %d건  |  제외 %d건\n", s.Total, s.OK, s.Err, s.Skip)
	if s.Err > 0 {
		b.WriteString("※ '확인 필요' 행은 실행되지 않습니다. 엑셀을 고친 뒤 다시 불러오세요.\n")
	}
	b.WriteString(strings.Repeat("─", 60) + "\n")
	write := func(r Row, tag string) {
		fmt.Fprintf(&b, "[%s] %d행  %s", tag, r.Line, filepath.Base(r.Src))
		if r.NewName != "" {
			fmt.Fprintf(&b, "  →  %s", r.NewName)
		}
		if r.Msg != "" {
			fmt.Fprintf(&b, "   ← %s", r.Msg)
		}
		if r.Note != "" {
			fmt.Fprintf(&b, "   (%s)", r.Note)
		}
		b.WriteString("\n")
	}
	if s.Err > 0 {
		b.WriteString("\n■ 확인 필요\n")
		for _, r := range rows {
			if !r.OK && !r.Skip {
				write(r, "확인")
			}
		}
	}
	if s.OK > 0 {
		b.WriteString("\n■ 변경 예정\n")
		for _, r := range rows {
			if r.OK {
				write(r, "정상")
			}
		}
	}
	if s.Skip > 0 {
		b.WriteString("\n■ 제외\n")
		for _, r := range rows {
			if r.Skip {
				write(r, "제외")
			}
		}
	}
	return b.String()
}

// ---------- 실행 / 되돌리기 ----------

type Fail struct {
	Path, Reason string
}

func Execute(rows []Row) (done []Done, fails []Fail) {
	for _, r := range rows {
		if !r.OK {
			continue
		}
		if exists(r.Dst) && !strings.EqualFold(r.Dst, r.Src) {
			fails = append(fails, Fail{r.Src, "같은 이름의 파일이 이미 있음"})
			continue
		}
		if err := os.Rename(r.Src, r.Dst); err != nil {
			fails = append(fails, Fail{r.Src, errText(err)})
			continue
		}
		done = append(done, Done{Old: r.Src, New: r.Dst})
	}
	return
}

func Undo(list []Done) (ok []Done, fails []Fail) {
	for i := len(list) - 1; i >= 0; i-- {
		d := list[i]
		if !isFile(d.New) {
			fails = append(fails, Fail{d.New, "바뀐 파일이 없음(이동·삭제되었는지 확인)"})
			continue
		}
		if exists(d.Old) && !strings.EqualFold(d.Old, d.New) {
			fails = append(fails, Fail{d.New, "원래 이름의 파일이 이미 있음"})
			continue
		}
		if err := os.Rename(d.New, d.Old); err != nil {
			fails = append(fails, Fail{d.New, errText(err)})
			continue
		}
		ok = append(ok, d)
	}
	return
}

func errText(err error) string {
	var pe *os.LinkError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	if errors.Is(err, fs.ErrPermission) {
		return "권한 없음 또는 파일이 열려 있음(한글·워드 등에서 닫고 다시 시도)"
	}
	return err.Error()
}

// ---------- 변경 기록 파일 ----------

const logHeader = "# 파일명 일괄 변경 기록 (원래 경로<TAB>새 경로)"

func WriteLog(dir string, list []Done, now time.Time) (string, error) {
	name := "파일명변경기록_" + now.Format("20060102_150405") + ".txt"
	p := filepath.Join(dir, name)
	var b strings.Builder
	b.WriteString("\ufeff" + logHeader + "\r\n")
	b.WriteString("# " + now.Format("2006-01-02 15:04:05") + "\r\n")
	for _, d := range list {
		b.WriteString(d.Old + "\t" + d.New + "\r\n")
	}
	return p, os.WriteFile(p, []byte(b.String()), 0644)
}

func ReadLog(p string) ([]Done, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Done
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimPrefix(strings.TrimRight(sc.Text(), "\r"), "\ufeff")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		out = append(out, Done{Old: parts[0], New: parts[1]})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, errors.New("기록 파일에 되돌릴 항목이 없습니다")
	}
	return out, nil
}

// ---------- 폴더 목록 (하위 폴더 포함) ----------

func ListFiles(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // 접근 불가 폴더는 건너뜀
		}
		if d.IsDir() {
			return nil
		}
		n := d.Name()
		// 임시·시스템 파일 제외
		if strings.HasPrefix(n, "~$") || strings.EqualFold(n, "Thumbs.db") || strings.EqualFold(n, "desktop.ini") {
			return nil
		}
		if strings.HasPrefix(n, "파일명변경기록_") && strings.HasSuffix(n, ".txt") {
			return nil
		}
		if strings.HasPrefix(n, "파일목록_") && strings.HasSuffix(strings.ToLower(n), ".xlsx") {
			return nil
		}
		out = append(out, p)
		return nil
	})
	sort.Slice(out, func(i, j int) bool {
		di, dj := filepath.Dir(out[i]), filepath.Dir(out[j])
		if di != dj {
			return di < dj
		}
		return out[i] < out[j]
	})
	return out, err
}
