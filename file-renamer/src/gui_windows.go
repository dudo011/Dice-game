//go:build windows

package main

// Win32 + GDI+ 를 직접 호출하는 GUI (외부 라이브러리 없음)

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	uxtheme  = syscall.NewLazyDLL("uxtheme.dll")
	gdiplus  = syscall.NewLazyDLL("gdiplus.dll")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pMessageBoxW        = user32.NewProc("MessageBoxW")
	pSendMessageW       = user32.NewProc("SendMessageW")
	pMoveWindow         = user32.NewProc("MoveWindow")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pShowWindow         = user32.NewProc("ShowWindow")
	pUpdateWindow       = user32.NewProc("UpdateWindow")
	pOpenClipboard      = user32.NewProc("OpenClipboard")
	pCloseClipboard     = user32.NewProc("CloseClipboard")
	pGetClipboardData   = user32.NewProc("GetClipboardData")
	pSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	pGetDC              = user32.NewProc("GetDC")
	pReleaseDC          = user32.NewProc("ReleaseDC")
	pSetCursor          = user32.NewProc("SetCursor")
	pBeginPaint         = user32.NewProc("BeginPaint")
	pEndPaint           = user32.NewProc("EndPaint")
	pGetClientRect      = user32.NewProc("GetClientRect")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pFillRect           = user32.NewProc("FillRect")
	pDrawTextW          = user32.NewProc("DrawTextW")
	pEnableWindow       = user32.NewProc("EnableWindow")
	pSetTimer           = user32.NewProc("SetTimer")
	pKillTimer          = user32.NewProc("KillTimer")
	pGetCursorPos       = user32.NewProc("GetCursorPos")
	pWindowFromPoint    = user32.NewProc("WindowFromPoint")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	pCreateActCtxW    = kernel32.NewProc("CreateActCtxW")
	pActivateActCtx   = kernel32.NewProc("ActivateActCtx")

	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pGetDeviceCaps          = gdi32.NewProc("GetDeviceCaps")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pGetTextExtentPoint32W  = gdi32.NewProc("GetTextExtentPoint32W")

	pGetOpenFileNameW = comdlg32.NewProc("GetOpenFileNameW")

	pSHBrowseForFolderW   = shell32.NewProc("SHBrowseForFolderW")
	pSHGetPathFromIDListW = shell32.NewProc("SHGetPathFromIDListW")
	pShellExecuteW        = shell32.NewProc("ShellExecuteW")

	pCoInitializeEx = ole32.NewProc("CoInitializeEx")
	pCoTaskMemFree  = ole32.NewProc("CoTaskMemFree")

	pInitCommonControlsEx = comctl32.NewProc("InitCommonControlsEx")
	pImageListCreate      = comctl32.NewProc("ImageList_Create")

	pSetWindowTheme = uxtheme.NewProc("SetWindowTheme")

	pGdiplusStartup              = gdiplus.NewProc("GdiplusStartup")
	pGdipCreateFromHDC           = gdiplus.NewProc("GdipCreateFromHDC")
	pGdipDeleteGraphics          = gdiplus.NewProc("GdipDeleteGraphics")
	pGdipSetSmoothingMode        = gdiplus.NewProc("GdipSetSmoothingMode")
	pGdipSetPixelOffsetMode      = gdiplus.NewProc("GdipSetPixelOffsetMode")
	pGdipCreatePath              = gdiplus.NewProc("GdipCreatePath")
	pGdipDeletePath              = gdiplus.NewProc("GdipDeletePath")
	pGdipAddPathArcI             = gdiplus.NewProc("GdipAddPathArcI")
	pGdipClosePathFigure         = gdiplus.NewProc("GdipClosePathFigure")
	pGdipCreateSolidFill         = gdiplus.NewProc("GdipCreateSolidFill")
	pGdipDeleteBrush             = gdiplus.NewProc("GdipDeleteBrush")
	pGdipFillPath                = gdiplus.NewProc("GdipFillPath")
	pGdipFillEllipseI            = gdiplus.NewProc("GdipFillEllipseI")
	pGdipFillRectangleI          = gdiplus.NewProc("GdipFillRectangleI")
	pGdipCreateBitmapFromScan0   = gdiplus.NewProc("GdipCreateBitmapFromScan0")
	pGdipGetImageGraphicsContext = gdiplus.NewProc("GdipGetImageGraphicsContext")
	pGdipCreateHICONFromBitmap   = gdiplus.NewProc("GdipCreateHICONFromBitmap")
	pGdipDisposeImage            = gdiplus.NewProc("GdipDisposeImage")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	wsChild            = 0x40000000
	wsTabStop          = 0x00010000
	wsClipChildren     = 0x02000000
	bsOwnerDraw        = 0x0000000B

	wmPaint         = 0x000F
	wmDestroy       = 0x0002
	wmSize          = 0x0005
	wmSetRedraw     = 0x000B
	wmEraseBkgnd    = 0x0014
	wmSetCursor     = 0x0020
	wmGetMinMaxInfo = 0x0024
	wmDrawItem      = 0x002B
	wmSetFont       = 0x0030
	wmNotify        = 0x004E
	wmSetIcon       = 0x0080
	wmCommand       = 0x0111
	wmTimer         = 0x0113

	mbOK          = 0x0
	mbYesNo       = 0x4
	mbYesNoCancel = 0x3
	mbIconError   = 0x10
	mbIconQuest   = 0x20
	mbIconWarning = 0x30
	mbIconInfo    = 0x40
	idYes         = 6
	idNo          = 7

	cfUnicodeText = 13

	ofnPathMustExist = 0x00000800
	ofnFileMustExist = 0x00001000
	ofnExplorer      = 0x00080000
	ofnNoChangeDir   = 0x00000008

	bifReturnOnlyFSDirs = 0x0001
	bifNewDialogStyle   = 0x0040

	idcArrow = 32512
	idcWait  = 32514
	idcHand  = 32649

	odsSelected = 0x1
	odsDisabled = 0x4

	dtCenter       = 0x1
	dtVCenter      = 0x4
	dtSingleLine   = 0x20
	dtNoPrefix     = 0x800
	dtPathEllipsis = 0x4000
	dtEndEllipsis  = 0x8000

	lvsReport           = 0x0001
	lvsShowSelAlways    = 0x0008
	lvsNoSortHeader     = 0x8000
	lvsExFullRowSelect  = 0x00000020
	lvsExLabelTip       = 0x00004000
	lvsExDoubleBuffer   = 0x00010000
	lvmSetImageList     = 0x1003
	lvmDeleteAllItems   = 0x1009
	lvmSetColumnWidth   = 0x101E
	lvmSetExtendedStyle = 0x1036
	lvmInsertItemW      = 0x104D
	lvmInsertColumnW    = 0x1061
	lvmSetItemTextW     = 0x1074

	nmCustomDraw          = 0xFFFFFFF4 // -12
	cddsPrepaint          = 0x00000001
	cddsItemPrepaint      = 0x00010001
	cddsSubItemPrepaint   = 0x00030001
	cdrfDoDefault         = 0x0
	cdrfNewFont           = 0x2
	cdrfNotifyItemDraw    = 0x20
	cdrfNotifySubItemDraw = 0x20

	idMake  = 101
	idExcel = 102
	idPaste = 103
	idRun   = 104
	idUndo  = 105
	idList  = 200
	timerID = 1
)

// ---------- 구조체 ----------

type rect struct{ left, top, right, bottom int32 }
type point struct{ x, y int32 }
type size struct{ cx, cy int32 }

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type msgT struct {
	hwnd     uintptr
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       point
	lPrivate uint32
}

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     rect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type drawItemStruct struct {
	ctlType    uint32
	ctlID      uint32
	itemID     uint32
	itemAction uint32
	itemState  uint32
	hwndItem   uintptr
	hDC        uintptr
	rcItem     rect
	itemData   uintptr
}

type nmhdr struct {
	hwndFrom uintptr
	idFrom   uintptr
	code     uint32
}

type nmLVCustomDraw struct {
	hdr         nmhdr
	dwDrawStage uint32
	hdc         uintptr
	rc          rect
	dwItemSpec  uintptr
	uItemState  uint32
	lItemlParam uintptr
	clrText     uint32
	clrTextBk   uint32
	iSubItem    int32
}

type lvColumnW struct {
	mask       uint32
	fmt        int32
	cx         int32
	pszText    *uint16
	cchTextMax int32
	iSubItem   int32
	iImage     int32
	iOrder     int32
	cxMin      int32
	cxDefault  int32
	cxIdeal    int32
}

type lvItemW struct {
	mask       uint32
	iItem      int32
	iSubItem   int32
	state      uint32
	stateMask  uint32
	pszText    *uint16
	cchTextMax int32
	iImage     int32
	lParam     uintptr
	iIndent    int32
	iGroupID   int32
	cColumns   uint32
	puColumns  uintptr
	piColFmt   uintptr
	iGroup     int32
}

type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

type browseInfoW struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

type minMaxInfo struct {
	ptReserved, ptMaxSize, ptMaxPosition, ptMinTrackSize, ptMaxTrackSize point
}

type actCtxW struct {
	cbSize                 uint32
	dwFlags                uint32
	lpSource               *uint16
	wProcessorArchitecture uint16
	wLangID                uint16
	lpAssemblyDirectory    *uint16
	lpResourceName         *uint16
	lpApplicationName      *uint16
	hModule                uintptr
}

type initCommonControlsEx struct {
	dwSize uint32
	dwICC  uint32
}

type gdiplusStartupInput struct {
	gdiplusVersion           uint32
	debugEventCallback       uintptr
	suppressBackgroundThread int32
	suppressExternalCodecs   int32
}

// ---------- 색상 ----------

type color struct{ r, g, b uint8 }

func (c color) ref() uintptr  { return uintptr(c.r) | uintptr(c.g)<<8 | uintptr(c.b)<<16 } // GDI COLORREF
func (c color) argb() uintptr { return 0xFF000000 | uintptr(c.r)<<16 | uintptr(c.g)<<8 | uintptr(c.b) }

var (
	cBg        = color{0xF4, 0xF6, 0xF9}
	cHeader    = color{0x1E, 0x3A, 0x5F}
	cHeaderSub = color{0xB9, 0xC8, 0xDB}
	cWhite     = color{0xFF, 0xFF, 0xFF}
	cText      = color{0x1F, 0x29, 0x37}
	cMuted     = color{0x6B, 0x72, 0x80}
	cBorder    = color{0xDD, 0xE3, 0xEA}
	cBtnBorder = color{0xC9, 0xD2, 0xDE}
	cBtnHover  = color{0xEE, 0xF2, 0xF7}
	cBtnPress  = color{0xE1, 0xE7, 0xEF}
	cPrimary   = color{0x25, 0x63, 0xEB}
	cPrimaryH  = color{0x1D, 0x4E, 0xD8}
	cPrimaryP  = color{0x1E, 0x40, 0xAF}
	cDisabled  = color{0xB8, 0xC4, 0xD6}
	cLinkHover = color{0xE6, 0xEE, 0xFC}

	cOK     = color{0x15, 0x80, 0x3D}
	cOKBg   = color{0xDC, 0xFC, 0xE7}
	cWarn   = color{0xB4, 0x53, 0x09}
	cWarnBg = color{0xFE, 0xF3, 0xC7}
	cSkip   = color{0x4B, 0x55, 0x63}
	cSkipBg = color{0xE5, 0xE7, 0xEB}
	cFail   = color{0xB9, 0x1C, 0x1C}
	cFailBg = color{0xFE, 0xE2, 0xE2}
	cNew    = color{0x1D, 0x4E, 0xD8}
)

// ---------- 상태 ----------

const appTitle = "파일명 일괄 변경기"

const (
	stOK = iota + 1
	stErr
	stSkip
	stDone
	stFail
)

type viewRow struct {
	status int
	cols   [6]string
}

type chip struct {
	text   string
	fg, bg color
}

type guideT struct {
	title string
	steps []string
	notes []string
}

var (
	hMain, hList uintptr
	buttons      = map[int]uintptr{}
	btnOrder     = []int{idMake, idExcel, idPaste, idUndo, idRun}
	dpi          = 96
	hover        uintptr
	wndProcCB    uintptr
	gdipToken    uintptr

	plan     []Row
	lastDone []Done

	showList   bool
	guide      guideT
	chips      []chip
	statusText string
	footerText string

	rcStatus, rcCard, rcFooter rect

	fTitle, fSub, fBtn, fBtnBold, fBody, fGuideTitle, fStep, fChip, fSmall, fIcon, fNum uintptr
	brushBg                                                                             uintptr
)

func init() { runtime.LockOSThread() }

// ---------- 기본 도우미 ----------

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func u16z(s string) *uint16 {
	b := utf16.Encode([]rune(s))
	b = append(b, 0, 0)
	return &b[0]
}

func sc(v int) int { return v * dpi / 96 }

func mkFont(pt float64, weight int, face string) uintptr {
	h := int32(-math.Round(pt * float64(dpi) / 72))
	f, _, _ := pCreateFontW.Call(uintptr(uint32(h)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(u16(face))))
	return f
}

func msgBox(text string, flags uintptr) int {
	r, _, _ := pMessageBoxW.Call(hMain, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(appTitle))), flags)
	return int(r)
}

func setBusy(b bool) {
	id := uintptr(idcArrow)
	if b {
		id = idcWait
	}
	c, _, _ := pLoadCursorW.Call(0, id)
	pSetCursor.Call(c)
}

func invalidate(h uintptr) { pInvalidateRect.Call(h, 0, 0) }

func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(p)
}

// ---------- GDI / GDI+ 그리기 ----------

func fillRectC(hdc uintptr, r rect, c color) {
	br, _, _ := pCreateSolidBrush.Call(c.ref())
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), br)
	pDeleteObject.Call(br)
}

func textOut(hdc uintptr, s string, r rect, font uintptr, c color, flags uintptr) {
	pSelectObject.Call(hdc, font)
	pSetBkMode.Call(hdc, 1) // TRANSPARENT
	pSetTextColor.Call(hdc, c.ref())
	b := utf16.Encode([]rune(s))
	if len(b) == 0 {
		return
	}
	pDrawTextW.Call(hdc, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&r)), flags|dtNoPrefix)
}

func textWidth(hdc uintptr, s string, font uintptr) int {
	pSelectObject.Call(hdc, font)
	b := utf16.Encode([]rune(s))
	if len(b) == 0 {
		return 0
	}
	var sz size
	pGetTextExtentPoint32W.Call(hdc, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&sz)))
	return int(sz.cx)
}

func f32(v float32) uintptr { return uintptr(math.Float32bits(v)) }

func gdipFrom(hdc uintptr) uintptr {
	var g uintptr
	pGdipCreateFromHDC.Call(hdc, uintptr(unsafe.Pointer(&g)))
	if g != 0 {
		pGdipSetSmoothingMode.Call(g, 4)   // AntiAlias
		pGdipSetPixelOffsetMode.Call(g, 4) // Half
	}
	return g
}

func roundFill(g uintptr, x, y, w, h, r int, c uintptr) {
	if g == 0 || w <= 0 || h <= 0 {
		return
	}
	d := 2 * r
	if d > w {
		d = w
	}
	if d > h {
		d = h
	}
	var path, brush uintptr
	pGdipCreatePath.Call(0, uintptr(unsafe.Pointer(&path)))
	if d <= 0 {
		pGdipCreateSolidFill.Call(c, uintptr(unsafe.Pointer(&brush)))
		pGdipFillRectangleI.Call(g, brush, uintptr(x), uintptr(y), uintptr(w), uintptr(h))
		pGdipDeleteBrush.Call(brush)
		pGdipDeletePath.Call(path)
		return
	}
	pGdipAddPathArcI.Call(path, uintptr(x), uintptr(y), uintptr(d), uintptr(d), f32(180), f32(90))
	pGdipAddPathArcI.Call(path, uintptr(x+w-d), uintptr(y), uintptr(d), uintptr(d), f32(270), f32(90))
	pGdipAddPathArcI.Call(path, uintptr(x+w-d), uintptr(y+h-d), uintptr(d), uintptr(d), f32(0), f32(90))
	pGdipAddPathArcI.Call(path, uintptr(x), uintptr(y+h-d), uintptr(d), uintptr(d), f32(90), f32(90))
	pGdipClosePathFigure.Call(path)
	pGdipCreateSolidFill.Call(c, uintptr(unsafe.Pointer(&brush)))
	pGdipFillPath.Call(g, brush, path)
	pGdipDeleteBrush.Call(brush)
	pGdipDeletePath.Call(path)
}

// 테두리가 있는 둥근 사각형
func roundBox(g uintptr, x, y, w, h, r int, fill, border color) {
	roundFill(g, x, y, w, h, r, border.argb())
	roundFill(g, x+1, y+1, w-2, h-2, max(r-1, 0), fill.argb())
}

func ellipse(g uintptr, x, y, w, h int, c color) {
	var brush uintptr
	pGdipCreateSolidFill.Call(c.argb(), uintptr(unsafe.Pointer(&brush)))
	pGdipFillEllipseI.Call(g, brush, uintptr(x), uintptr(y), uintptr(w), uintptr(h))
	pGdipDeleteBrush.Call(brush)
}

// 프로그램 아이콘 (파란 사각형 + 문서 모양)
func makeIcon(n int) uintptr {
	var bmp, g, hicon uintptr
	pGdipCreateBitmapFromScan0.Call(uintptr(n), uintptr(n), 0, 0x26200A, 0, uintptr(unsafe.Pointer(&bmp)))
	if bmp == 0 {
		return 0
	}
	pGdipGetImageGraphicsContext.Call(bmp, uintptr(unsafe.Pointer(&g)))
	if g != 0 {
		pGdipSetSmoothingMode.Call(g, 4)
		roundFill(g, 0, 0, n, n, n/5, cPrimary.argb())
		dx, dy, dw, dh := n*27/100, n*17/100, n*46/100, n*64/100
		roundFill(g, dx, dy, dw, dh, max(n/16, 1), cWhite.argb())
		lh := max(n/14, 1)
		for i := 0; i < 3; i++ {
			lw := dw * 62 / 100
			if i == 2 {
				lw = dw * 40 / 100
			}
			roundFill(g, dx+dw*19/100, dy+dh*25/100+i*dh*20/100, lw, lh, 0, cPrimary.argb())
		}
		pGdipDeleteGraphics.Call(g)
	}
	pGdipCreateHICONFromBitmap.Call(bmp, uintptr(unsafe.Pointer(&hicon)))
	pGdipDisposeImage.Call(bmp)
	return hicon
}

// ---------- 레이아웃 ----------

const (
	headerH  = 68
	btnH     = 38
	statusH  = 28
	footerH  = 28
	marginX  = 20
	cardPadX = 8
)

type btnSpec struct {
	label string
	icon  rune
	w     int
	kind  int // 0 보조, 1 주요, 2 링크
}

var btnSpecs = map[int]btnSpec{
	idMake:  {"엑셀 만들기", 0xE710, 130, 0},
	idExcel: {"엑셀 불러오기", 0xE8E5, 140, 0},
	idPaste: {"붙여넣기", 0xE77F, 104, 2},
	idUndo:  {"되돌리기", 0xE7A7, 112, 0},
	idRun:   {"실행", 0xE768, 112, 1},
}

func layout(w, h int) {
	m := sc(marginX)
	by := sc(headerH) + sc(16)
	bh := sc(btnH)
	x := m
	for _, id := range []int{idMake, idExcel, idPaste} {
		bw := sc(btnSpecs[id].w)
		pMoveWindow.Call(buttons[id], uintptr(x), uintptr(by), uintptr(bw), uintptr(bh), 1)
		x += bw + sc(8)
	}
	rx := w - m
	for _, id := range []int{idRun, idUndo} {
		bw := sc(btnSpecs[id].w)
		rx -= bw
		pMoveWindow.Call(buttons[id], uintptr(rx), uintptr(by), uintptr(bw), uintptr(bh), 1)
		rx -= sc(8)
	}
	sy := by + bh + sc(12)
	rcStatus = rect{int32(m), int32(sy), int32(w - m), int32(sy + sc(statusH))}
	cy := sy + sc(statusH) + sc(8)
	fy := h - sc(footerH)
	rcCard = rect{int32(m), int32(cy), int32(w - m), int32(max(fy-sc(4), cy+sc(40)))}
	rcFooter = rect{int32(m), int32(fy), int32(w - m), int32(h)}
	p := sc(cardPadX)
	lw := int(rcCard.right-rcCard.left) - 2*p
	lh := int(rcCard.bottom-rcCard.top) - 2*p
	pMoveWindow.Call(hList, uintptr(int(rcCard.left)+p), uintptr(int(rcCard.top)+p), uintptr(max(lw, 10)), uintptr(max(lh, 10)), 1)
	pSendMessageW.Call(hList, lvmSetColumnWidth, 5, ^uintptr(1)) // LVSCW_AUTOSIZE_USEHEADER (-2)
	invalidate(hMain)
}

// ---------- 화면 그리기 ----------

func paintMain(hdc uintptr, w, h int) {
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(w), uintptr(h))
	old, _, _ := pSelectObject.Call(mem, bmp)

	fillRectC(mem, rect{0, 0, int32(w), int32(h)}, cBg)
	// 머리글
	fillRectC(mem, rect{0, 0, int32(w), int32(sc(headerH))}, cHeader)
	m := int32(sc(marginX))
	textOut(mem, appTitle, rect{m, int32(sc(12)), int32(w) - m, int32(sc(42))}, fTitle, cWhite, dtSingleLine|dtVCenter)
	textOut(mem, "엑셀 목록으로 여러 파일의 이름을 한 번에 바꿉니다  ·  하위 폴더 포함  ·  되돌리기 지원",
		rect{m, int32(sc(40)), int32(w) - m, int32(sc(60))}, fSub, cHeaderSub, dtSingleLine|dtVCenter|dtEndEllipsis)

	g := gdipFrom(mem)

	// 상태 줄 (배지 + 설명)
	x := int(rcStatus.left)
	ch := sc(24)
	cyTop := int(rcStatus.top) + (sc(statusH)-ch)/2
	for _, c := range chips {
		tw := textWidth(mem, c.text, fChip)
		cw := tw + sc(22)
		roundFill(g, x, cyTop, cw, ch, ch/2, c.bg.argb())
		textOut(mem, c.text, rect{int32(x), int32(cyTop), int32(x + cw), int32(cyTop + ch)}, fChip, c.fg, dtSingleLine|dtVCenter|dtCenter)
		x += cw + sc(6)
	}
	if statusText != "" {
		if len(chips) > 0 {
			x += sc(6)
		}
		textOut(mem, statusText, rect{int32(x), rcStatus.top, rcStatus.right, rcStatus.bottom}, fBody, cMuted, dtSingleLine|dtVCenter|dtEndEllipsis)
	}

	// 카드
	cw := int(rcCard.right - rcCard.left)
	chh := int(rcCard.bottom - rcCard.top)
	roundBox(g, int(rcCard.left), int(rcCard.top), cw, chh, sc(10), cWhite, cBorder)
	if !showList {
		paintGuide(mem, g)
	}

	// 바닥글
	textOut(mem, footerText, rcFooter, fSmall, cMuted, dtSingleLine|dtVCenter|dtPathEllipsis)

	if g != 0 {
		pGdipDeleteGraphics.Call(g)
	}
	pBitBlt.Call(hdc, 0, 0, uintptr(w), uintptr(h), mem, 0, 0, 0x00CC0020)
	pSelectObject.Call(mem, old)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(mem)
}

func paintGuide(hdc, g uintptr) {
	x := int(rcCard.left) + sc(32)
	y := int(rcCard.top) + sc(26)
	right := int32(int(rcCard.right) - sc(32))
	textOut(hdc, guide.title, rect{int32(x), int32(y), right, int32(y + sc(30))}, fGuideTitle, cText, dtSingleLine|dtVCenter|dtEndEllipsis)
	y += sc(46)
	d := sc(28)
	for i, s := range guide.steps {
		ellipse(g, x, y, d, d, cPrimary)
		textOut(hdc, strconv.Itoa(i+1), rect{int32(x), int32(y), int32(x + d), int32(y + d)}, fNum, cWhite, dtSingleLine|dtVCenter|dtCenter)
		textOut(hdc, s, rect{int32(x + d + sc(14)), int32(y), right, int32(y + d)}, fStep, cText, dtSingleLine|dtVCenter|dtEndEllipsis)
		y += sc(44)
	}
	if len(guide.notes) > 0 {
		y += sc(6)
		fillRectC(hdc, rect{int32(x), int32(y), right, int32(y + 1)}, cBorder)
		y += sc(14)
		for _, s := range guide.notes {
			textOut(hdc, "·  "+s, rect{int32(x), int32(y), right, int32(y + sc(24))}, fBody, cMuted, dtSingleLine|dtVCenter|dtPathEllipsis)
			y += sc(26)
		}
	}
}

func drawButton(dis *drawItemStruct) {
	spec := btnSpecs[int(dis.ctlID)]
	hdc := dis.hDC
	r := dis.rcItem
	w, h := int(r.right-r.left), int(r.bottom-r.top)
	pressed := dis.itemState&odsSelected != 0
	disabled := dis.itemState&odsDisabled != 0
	hov := dis.hwndItem == hover && !disabled

	fillRectC(hdc, r, cBg)
	g := gdipFrom(hdc)
	rad := sc(8)
	var fg color
	font := fBtn
	switch spec.kind {
	case 1: // 주요(실행)
		c := cPrimary
		switch {
		case disabled:
			c = cDisabled
		case pressed:
			c = cPrimaryP
		case hov:
			c = cPrimaryH
		}
		roundFill(g, 0, 0, w, h, rad, c.argb())
		fg = cWhite
		font = fBtnBold
	case 2: // 링크(붙여넣기)
		if hov || pressed {
			roundFill(g, 0, 0, w, h, rad, cLinkHover.argb())
		}
		fg = cPrimary
		if disabled {
			fg = cDisabled
		}
	default: // 보조
		fill, border := cWhite, cBtnBorder
		if pressed {
			fill = cBtnPress
		} else if hov {
			fill, border = cBtnHover, color{0xA9, 0xB6, 0xC8}
		}
		roundBox(g, 0, 0, w, h, rad, fill, border)
		fg = cText
		if disabled {
			fg = cDisabled
		}
	}
	if g != 0 {
		pGdipDeleteGraphics.Call(g)
	}
	icon := string(spec.icon)
	iw := textWidth(hdc, icon, fIcon)
	tw := textWidth(hdc, spec.label, font)
	gap := sc(8)
	sx := (w - iw - gap - tw) / 2
	off := int32(0)
	if pressed {
		off = 1
	}
	textOut(hdc, icon, rect{int32(sx), off, int32(sx + iw), int32(h) + off}, fIcon, fg, dtSingleLine|dtVCenter)
	textOut(hdc, spec.label, rect{int32(sx + iw + gap), off, int32(w), int32(h) + off}, font, fg, dtSingleLine|dtVCenter)
}

// ---------- 목록(표) ----------

var colDefs = []struct {
	title string
	w     int
	fmt   int32
}{
	{"상태", 72, 0}, {"행", 52, 1}, {"폴더", 130, 0}, {"현재 파일명", 260, 0}, {"새 파일명", 260, 0}, {"비고", 220, 0},
}

func setupList() {
	pSendMessageW.Call(hList, lvmSetExtendedStyle, 0, lvsExFullRowSelect|lvsExDoubleBuffer|lvsExLabelTip)
	pSetWindowTheme.Call(hList, uintptr(unsafe.Pointer(u16("Explorer"))), 0)
	if il, _, _ := pImageListCreate.Call(1, uintptr(sc(30)), 0x20, 1, 1); il != 0 {
		pSendMessageW.Call(hList, lvmSetImageList, 1, il) // 행 높이 확보
	}
	for i, c := range colDefs {
		col := lvColumnW{mask: 0x1 | 0x2 | 0x4 | 0x8, fmt: c.fmt, cx: int32(sc(c.w)), pszText: u16(c.title), iSubItem: int32(i)}
		pSendMessageW.Call(hList, lvmInsertColumnW, uintptr(i), uintptr(unsafe.Pointer(&col)))
	}
}

func fillList(rows []viewRow) {
	pSendMessageW.Call(hList, wmSetRedraw, 0, 0)
	pSendMessageW.Call(hList, lvmDeleteAllItems, 0, 0)
	for i, r := range rows {
		it := lvItemW{mask: 0x1 | 0x4, iItem: int32(i), pszText: u16(r.cols[0]), lParam: uintptr(r.status)}
		idx, _, _ := pSendMessageW.Call(hList, lvmInsertItemW, 0, uintptr(unsafe.Pointer(&it)))
		for k := 1; k < len(r.cols); k++ {
			sub := lvItemW{iSubItem: int32(k), pszText: u16(r.cols[k])}
			pSendMessageW.Call(hList, lvmSetItemTextW, idx, uintptr(unsafe.Pointer(&sub)))
		}
	}
	pSendMessageW.Call(hList, wmSetRedraw, 1, 0)
	invalidate(hList)
}

func statusColor(st int) color {
	switch st {
	case stOK, stDone:
		return cOK
	case stErr:
		return cWarn
	case stFail:
		return cFail
	default:
		return cMuted
	}
}

func onCustomDraw(cd *nmLVCustomDraw) uintptr {
	switch cd.dwDrawStage {
	case cddsPrepaint:
		return cdrfNotifyItemDraw
	case cddsItemPrepaint:
		return cdrfNotifySubItemDraw
	case cddsSubItemPrepaint:
		st := int(cd.lItemlParam)
		switch cd.iSubItem {
		case 0:
			cd.clrText = uint32(statusColor(st).ref())
		case 4:
			if st == stOK || st == stDone {
				cd.clrText = uint32(cNew.ref())
			} else {
				cd.clrText = uint32(cText.ref())
			}
		case 5:
			if st == stErr || st == stFail {
				cd.clrText = uint32(statusColor(st).ref())
			} else {
				cd.clrText = uint32(cMuted.ref())
			}
		case 1, 2:
			cd.clrText = uint32(cMuted.ref())
		default:
			cd.clrText = uint32(cText.ref())
		}
		return cdrfNewFont
	}
	return cdrfDoDefault
}

func showGuide(gd guideT) {
	guide = gd
	showList = false
	pShowWindow.Call(hList, 0)
	invalidate(hMain)
}

func showRows(rows []viewRow) {
	fillList(rows)
	showList = true
	pShowWindow.Call(hList, 5)
	invalidate(hMain)
}

func setRunEnabled(on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	pEnableWindow.Call(buttons[idRun], v)
	invalidate(buttons[idRun])
}

func folderOf(p string) string {
	if !strings.ContainsAny(p, `\/`) {
		return ""
	}
	return filepath.Base(filepath.Dir(p))
}

func baseOf(p string) string {
	if !strings.ContainsAny(p, `\/`) {
		return p
	}
	return filepath.Base(p)
}

// ---------- 클립보드 / 대화상자 ----------

func readClipboard() (string, bool) {
	if r, _, _ := pOpenClipboard.Call(hMain); r == 0 {
		return "", false
	}
	defer pCloseClipboard.Call()
	h, _, _ := pGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return "", false
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return "", false
	}
	defer pGlobalUnlock.Call(h)
	var buf []uint16
	for i := 0; ; i++ {
		c := *(*uint16)(unsafe.Add(unsafe.Pointer(p), i*2)) //nolint
		if c == 0 {
			break
		}
		buf = append(buf, c)
	}
	return string(utf16.Decode(buf)), true
}

func openFileDialog(title, filter string) (string, bool) {
	buf := make([]uint16, 4096)
	ofn := openFileNameW{
		hwndOwner:   hMain,
		lpstrFilter: u16z(filter),
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  u16(title),
		flags:       ofnPathMustExist | ofnFileMustExist | ofnExplorer | ofnNoChangeDir,
	}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

func folderDialog(title string) (string, bool) {
	name := make([]uint16, 1024)
	bi := browseInfoW{
		hwndOwner:      hMain,
		pszDisplayName: &name[0],
		lpszTitle:      u16(title),
		ulFlags:        bifReturnOnlyFSDirs | bifNewDialogStyle,
	}
	pidl, _, _ := pSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return "", false
	}
	defer pCoTaskMemFree.Call(pidl)
	buf := make([]uint16, 32768)
	r, _, _ := pSHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	if r == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

// ---------- 버튼 동작 ----------

var startGuide = guideT{
	title: "시작하기",
	steps: []string{
		"[엑셀 만들기]  파일이 있는 상위 폴더를 고르면 하위 폴더까지 목록이 담긴 엑셀이 열립니다.",
		"엑셀 C열(노란 머리글)에 새 파일명을 입력하고 저장합니다.",
		"[엑셀 불러오기]로 저장한 파일을 열어 미리보기를 확인합니다.",
		"[실행]을 누르면 파일명이 바뀝니다. 잘못 바뀌었으면 [되돌리기]를 누르세요.",
	},
	notes: []string{
		"새 파일명에 확장자를 빼면 원래 확장자를 자동으로 붙입니다.",
		"C열이 비어 있는 행, 원본이 없거나 이름이 겹치는 행은 바꾸지 않습니다.",
		"보안(DRM) 엑셀이 열리지 않으면 엑셀에서 A~C열을 복사(Ctrl+C)한 뒤 [붙여넣기]를 누르세요.",
		"한글·워드 등에서 열려 있는 파일은 이름이 바뀌지 않으니 먼저 닫아 주세요.",
	},
}

const defaultFooter = "실행할 때마다 변경 기록 파일이 프로그램 폴더에 저장되어, 나중에도 [되돌리기]로 복원할 수 있습니다."

func safeName(s string) string {
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(invalidChars, r) || r < 32 {
			return '_'
		}
		return r
	}, s)
	if s == "" {
		s = "폴더"
	}
	return s
}

func onMake() {
	dir, ok := folderDialog("파일이 들어 있는 상위 폴더를 선택하세요. 하위 폴더 안의 파일까지 모두 엑셀 목록으로 만듭니다.")
	if !ok {
		return
	}
	setBusy(true)
	files, _ := ListFiles(dir)
	setBusy(false)
	if len(files) == 0 {
		msgBox("선택한 폴더(하위 폴더 포함)에 파일이 없습니다.", mbOK|mbIconWarning)
		return
	}
	name := "파일목록_" + safeName(filepath.Base(dir)) + "_" + time.Now().Format("20060102_150405") + ".xlsx"
	candidates := []string{exeDir()}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, "Documents"), filepath.Join(home, "Desktop"))
	}
	var out string
	var lastErr error
	for _, d := range candidates {
		p := filepath.Join(d, name)
		if err := WriteFileListXLSX(p, files); err == nil {
			out = p
			break
		} else {
			lastErr = err
		}
	}
	if out == "" {
		msgBox("엑셀 파일을 저장하지 못했습니다.\n"+fmt.Sprint(lastErr), mbOK|mbIconError)
		return
	}
	plan = nil
	setRunEnabled(false)
	chips = []chip{{fmt.Sprintf("파일 %d개", len(files)), cNew, cLinkHover}}
	statusText = "엑셀을 만들었습니다 · " + filepath.Base(dir)
	footerText = "저장 위치: " + out
	showGuide(guideT{
		title: fmt.Sprintf("엑셀을 만들었습니다  ·  파일 %d개", len(files)),
		steps: []string{
			"열린 엑셀의 C열(노란 머리글)에 새 파일명을 입력하고 저장(Ctrl+S)합니다.",
			"[엑셀 불러오기]로 방금 저장한 파일을 엽니다.",
			"미리보기를 확인하고 [실행]을 누릅니다.",
		},
		notes: []string{
			"A열(경로)과 B열(현재 파일명)은 고치지 마세요. C열이 빈 행은 바꾸지 않습니다.",
			`C2에 =TEXT(ROW()-1,"000")&"_"&B2 를 넣고 아래로 채우면 001_현재파일명 형식이 됩니다.`,
			"저장 위치: " + out,
		},
	})
	r, _, _ := pShellExecuteW.Call(hMain, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(out))), 0, 0, 1)
	if r <= 32 {
		msgBox("엑셀 파일은 만들었지만 자동으로 열지 못했습니다.\n직접 열어 주세요.\n\n"+out, mbOK|mbIconWarning)
	}
}

func previewRows(rows []Row) []viewRow {
	var errs, oks, skips []viewRow
	for _, r := range rows {
		note := r.Msg
		if r.Note != "" {
			if note != "" {
				note += " · "
			}
			note += r.Note
		}
		v := viewRow{cols: [6]string{"", strconv.Itoa(r.Line), folderOf(r.Src), baseOf(r.Src), r.NewName, note}}
		switch {
		case r.OK:
			v.status, v.cols[0] = stOK, "정상"
			oks = append(oks, v)
		case r.Skip:
			v.status, v.cols[0] = stSkip, "제외"
			skips = append(skips, v)
		default:
			v.status, v.cols[0] = stErr, "확인 필요"
			errs = append(errs, v)
		}
	}
	return append(append(errs, oks...), skips...)
}

func loadPairs(pairs []Pair, source string) {
	if len(pairs) == 0 {
		msgBox("읽은 내용이 없습니다.\nA열에 전체 경로, C열(또는 B열)에 새 파일명이 있는지 확인하세요.", mbOK|mbIconWarning)
		return
	}
	setBusy(true)
	plan = BuildPlan(pairs)
	setBusy(false)
	s := Summarize(plan)
	chips = []chip{
		{fmt.Sprintf("변경 가능 %d", s.OK), cOK, cOKBg},
		{fmt.Sprintf("확인 필요 %d", s.Err), cWarn, cWarnBg},
		{fmt.Sprintf("제외 %d", s.Skip), cSkip, cSkipBg},
	}
	if s.Err > 0 {
		statusText = "'확인 필요' 행은 실행되지 않습니다. 엑셀을 고친 뒤 다시 불러오세요."
	} else if s.OK > 0 {
		statusText = "미리보기를 확인한 뒤 [실행]을 누르세요."
	} else {
		statusText = "바꿀 항목이 없습니다. C열에 새 파일명을 입력했는지 확인하세요."
	}
	footerText = "불러온 곳: " + source
	setRunEnabled(s.OK > 0)
	showRows(previewRows(plan))
}

func onExcel() {
	p, ok := openFileDialog("새 파일명을 입력한 엑셀 파일 선택", "엑셀 파일 (*.xlsx)\x00*.xlsx\x00모든 파일 (*.*)\x00*.*\x00")
	if !ok {
		return
	}
	pairs, err := ParseXLSX(p)
	if err != nil {
		if err == ErrNotXLSX {
			msgBox("엑셀 파일을 읽을 수 없습니다.\n\n"+
				"· 보안(DRM)이 적용된 파일이면 이 프로그램이 읽지 못할 수 있습니다.\n"+
				"· 예전 형식(.xls)은 지원하지 않습니다.\n\n"+
				"대신 엑셀에서 A~C열을 선택해 복사(Ctrl+C)한 뒤 [붙여넣기]를 누르세요.", mbOK|mbIconWarning)
		} else {
			msgBox("엑셀 파일을 읽는 중 오류가 났습니다.\n"+err.Error(), mbOK|mbIconError)
		}
		return
	}
	loadPairs(pairs, p)
}

func onPaste() {
	s, ok := readClipboard()
	if !ok || strings.TrimSpace(s) == "" {
		msgBox("클립보드에 글자가 없습니다.\n엑셀에서 A~C열을 선택해 복사(Ctrl+C)한 뒤 다시 누르세요.", mbOK|mbIconWarning)
		return
	}
	loadPairs(ParseClipboardText(s), "클립보드 (엑셀에서 복사한 내용)")
}

func resultRows(done []Done, fails []Fail, doneLabel string, reverse bool) []viewRow {
	var out []viewRow
	for _, f := range fails {
		out = append(out, viewRow{stFail, [6]string{"실패", "", folderOf(f.Path), baseOf(f.Path), "", f.Reason}})
	}
	for _, d := range done {
		from, to := d.Old, d.New
		if reverse {
			from, to = d.New, d.Old
		}
		out = append(out, viewRow{stDone, [6]string{doneLabel, "", folderOf(to), baseOf(from), baseOf(to), ""}})
	}
	return out
}

func onRun() {
	s := Summarize(plan)
	if len(plan) == 0 || s.OK == 0 {
		msgBox("먼저 [엑셀 불러오기]로 목록을 불러오세요.", mbOK|mbIconInfo)
		return
	}
	q := fmt.Sprintf("%d건의 파일명을 변경합니다.", s.OK)
	if s.Err > 0 {
		q += fmt.Sprintf("\n('확인 필요' %d건은 변경하지 않습니다.)", s.Err)
	}
	q += "\n\n진행할까요?"
	if msgBox(q, mbYesNo|mbIconQuest) != idYes {
		return
	}
	setBusy(true)
	done, fails := Execute(plan)
	setBusy(false)
	plan = nil
	setRunEnabled(false)

	logNote := ""
	if len(done) > 0 {
		lastDone = done
		lp, err := WriteLog(exeDir(), done, time.Now())
		if err != nil {
			lp, err = WriteLog(filepath.Dir(done[0].New), done, time.Now())
		}
		if err == nil {
			logNote = "변경 기록: " + lp
		} else {
			logNote = "변경 기록 파일을 저장하지 못했습니다. 프로그램을 닫기 전에만 [되돌리기]가 가능합니다."
		}
	}
	chips = []chip{{fmt.Sprintf("성공 %d", len(done)), cOK, cOKBg}}
	if len(fails) > 0 {
		chips = append(chips, chip{fmt.Sprintf("실패 %d", len(fails)), cFail, cFailBg})
		statusText = "실패한 항목의 사유를 확인하세요."
	} else {
		statusText = "모든 파일명을 변경했습니다."
	}
	footerText = logNote
	showRows(resultRows(done, fails, "완료", false))
	icon := uintptr(mbIconInfo)
	if len(fails) > 0 {
		icon = mbIconWarning
	}
	msgBox(fmt.Sprintf("성공 %d건, 실패 %d건", len(done), len(fails)), mbOK|icon)
}

func onUndo() {
	list := lastDone
	src := "방금 실행한 변경"
	if len(list) > 0 {
		r := msgBox(fmt.Sprintf("방금 변경한 %d건을 원래 이름으로 되돌릴까요?\n\n"+
			"[아니요]를 누르면 다른 변경 기록 파일을 선택할 수 있습니다.", len(list)), mbYesNoCancel|mbIconQuest)
		switch r {
		case idYes:
		case idNo:
			list = nil
		default:
			return
		}
	}
	if len(list) == 0 {
		p, ok := openFileDialog("되돌릴 변경 기록 파일 선택 (파일명변경기록_....txt)", "변경 기록 (파일명변경기록_*.txt)\x00파일명변경기록_*.txt\x00텍스트 파일 (*.txt)\x00*.txt\x00")
		if !ok {
			return
		}
		l, err := ReadLog(p)
		if err != nil {
			msgBox("기록 파일을 읽을 수 없습니다.\n"+err.Error(), mbOK|mbIconError)
			return
		}
		if msgBox(fmt.Sprintf("기록 파일의 %d건을 원래 이름으로 되돌릴까요?", len(l)), mbYesNo|mbIconQuest) != idYes {
			return
		}
		list, src = l, p
	}
	setBusy(true)
	ok, fails := Undo(list)
	setBusy(false)
	lastDone = nil
	plan = nil
	setRunEnabled(false)
	chips = []chip{{fmt.Sprintf("되돌림 %d", len(ok)), cOK, cOKBg}}
	if len(fails) > 0 {
		chips = append(chips, chip{fmt.Sprintf("실패 %d", len(fails)), cFail, cFailBg})
	}
	statusText = "원래 이름으로 되돌렸습니다."
	footerText = "되돌린 기록: " + src
	showRows(resultRows(ok, fails, "복원", true))
	msgBox(fmt.Sprintf("되돌리기 성공 %d건, 실패 %d건", len(ok), len(fails)), mbOK|mbIconInfo)
}

// ---------- 창 프로시저 ----------

func isOurButton(h uintptr) bool {
	for _, b := range buttons {
		if b == h {
			return true
		}
	}
	return false
}

func setHover(h uintptr) {
	if h == hover {
		return
	}
	old := hover
	hover = h
	if old != 0 {
		invalidate(old)
	}
	if h != 0 {
		invalidate(h)
		pSetTimer.Call(hMain, timerID, 80, 0)
	} else {
		pKillTimer.Call(hMain, timerID)
	}
}

func wndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmSize:
		layout(int(lParam&0xFFFF), int((lParam>>16)&0xFFFF))
		return 0
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		var rc rect
		pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		if rc.right > 0 && rc.bottom > 0 {
			paintMain(hdc, int(rc.right), int(rc.bottom))
		}
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmDrawItem:
		dis := (*drawItemStruct)(unsafe.Pointer(lParam)) //nolint
		if dis.ctlType == 4 {                            // ODT_BUTTON
			drawButton(dis)
			return 1
		}
	case wmNotify:
		hdr := (*nmhdr)(unsafe.Pointer(lParam)) //nolint
		if hdr.hwndFrom == hList && hdr.code == nmCustomDraw {
			return onCustomDraw((*nmLVCustomDraw)(unsafe.Pointer(lParam))) //nolint
		}
	case wmSetCursor:
		if isOurButton(wParam) {
			setHover(wParam)
			c, _, _ := pLoadCursorW.Call(0, idcHand)
			pSetCursor.Call(c)
			return 1
		}
		setHover(0)
	case wmTimer:
		if wParam == timerID && hover != 0 {
			var pt point
			pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			w, _, _ := pWindowFromPoint.Call(uintptr(uint32(pt.x)) | uintptr(uint32(pt.y))<<32)
			if w != hover {
				setHover(0)
			}
		}
		return 0
	case wmGetMinMaxInfo:
		mmi := (*minMaxInfo)(unsafe.Pointer(lParam)) //nolint
		mmi.ptMinTrackSize = point{int32(sc(820)), int32(sc(520))}
		return 0
	case wmCommand:
		if (wParam>>16)&0xFFFF == 0 || (wParam>>16)&0xFFFF == 5 { // BN_CLICKED / BN_DOUBLECLICKED
			switch int(wParam & 0xFFFF) {
			case idMake:
				onMake()
			case idExcel:
				onExcel()
			case idPaste:
				onPaste()
			case idRun:
				onRun()
			case idUndo:
				onUndo()
			}
		}
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

// 최신 Windows 컨트롤 스타일(Common Controls v6) 사용
func enableVisualStyles() {
	const manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
<dependency><dependentAssembly><assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/></dependentAssembly></dependency>
</assembly>`
	p := filepath.Join(os.TempDir(), "kkim_file_renamer_v6.manifest")
	if err := os.WriteFile(p, []byte(manifest), 0644); err != nil {
		return
	}
	ac := actCtxW{lpSource: u16(p)}
	ac.cbSize = uint32(unsafe.Sizeof(ac))
	h, _, _ := pCreateActCtxW.Call(uintptr(unsafe.Pointer(&ac)))
	if h == 0 || h == ^uintptr(0) {
		return
	}
	var cookie uintptr
	pActivateActCtx.Call(h, uintptr(unsafe.Pointer(&cookie)))
}

func main() {
	enableVisualStyles()
	pCoInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED (폴더 선택 창에 필요)
	pSetProcessDPIAware.Call()
	if hdc, _, _ := pGetDC.Call(0); hdc != 0 {
		if v, _, _ := pGetDeviceCaps.Call(hdc, 90); v > 0 { // LOGPIXELSY
			dpi = int(v)
		}
		pReleaseDC.Call(0, hdc)
	}
	icc := initCommonControlsEx{dwICC: 0x1} // ICC_LISTVIEW_CLASSES
	icc.dwSize = uint32(unsafe.Sizeof(icc))
	pInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc)))
	si := gdiplusStartupInput{gdiplusVersion: 1}
	pGdiplusStartup.Call(uintptr(unsafe.Pointer(&gdipToken)), uintptr(unsafe.Pointer(&si)), 0)

	const ui = "맑은 고딕"
	fTitle = mkFont(15, 700, ui)
	fSub = mkFont(9.5, 400, ui)
	fBtn = mkFont(10, 400, ui)
	fBtnBold = mkFont(10, 700, ui)
	fBody = mkFont(9.5, 400, ui)
	fGuideTitle = mkFont(13, 700, ui)
	fStep = mkFont(10.5, 400, ui)
	fChip = mkFont(9, 700, ui)
	fSmall = mkFont(9, 400, ui)
	fNum = mkFont(10, 700, ui)
	fIcon = mkFont(10.5, 400, "Segoe MDL2 Assets")

	hInst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, idcArrow)
	iconBig := makeIcon(sc(32))
	iconSmall := makeIcon(sc(16))
	wndProcCB = syscall.NewCallback(wndProc)
	className := u16("KkimFileRenamer2")
	wc := wndClassExW{
		style:         0x0003, // CS_HREDRAW | CS_VREDRAW
		lpfnWndProc:   wndProcCB,
		hInstance:     hInst,
		hIcon:         iconBig,
		hCursor:       cursor,
		lpszClassName: className,
		hIconSm:       iconSmall,
	}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hMain, _, _ = pCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(u16(appTitle))),
		wsOverlappedWindow|wsClipChildren, 0x80000000, 0x80000000, uintptr(sc(1040)), uintptr(sc(700)),
		0, 0, hInst, 0)
	if hMain == 0 {
		return
	}
	if iconBig != 0 {
		pSendMessageW.Call(hMain, wmSetIcon, 1, iconBig)
	}
	if iconSmall != 0 {
		pSendMessageW.Call(hMain, wmSetIcon, 0, iconSmall)
	}

	for _, id := range btnOrder {
		h, _, _ := pCreateWindowExW.Call(0,
			uintptr(unsafe.Pointer(u16("BUTTON"))), uintptr(unsafe.Pointer(u16(btnSpecs[id].label))),
			wsChild|wsVisible|wsTabStop|bsOwnerDraw, 0, 0, 10, 10, hMain, uintptr(id), hInst, 0)
		buttons[id] = h
	}
	hList, _, _ = pCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(u16("SysListView32"))), 0,
		wsChild|wsTabStop|lvsReport|lvsShowSelAlways|lvsNoSortHeader, 0, 0, 10, 10, hMain, idList, hInst, 0)
	pSendMessageW.Call(hList, wmSetFont, fBody, 1)
	setupList()

	guide = startGuide
	statusText = "목록을 불러오면 이곳에 미리보기 요약이 표시됩니다."
	footerText = defaultFooter
	setRunEnabled(false)

	pShowWindow.Call(hMain, 5)
	pUpdateWindow.Call(hMain)

	var m msgT
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
