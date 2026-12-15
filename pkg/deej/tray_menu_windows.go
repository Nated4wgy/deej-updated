package deej

import (
	"syscall"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

type trayRow struct {
	id           trayAction
	label, glyph string
	height       int32
}

const trayHeader trayAction = 10

type trayPopup struct {
	dpi       int32
	connected bool
	dark      bool
	status    string
	rows      []trayRow
}

func newTrayPopup(dpi uint32, version string, connected bool) *trayPopup {
	if dpi == 0 {
		dpi = 96
	}
	status := "Disconnected"
	if connected {
		status = "Connected"
	}
	return &trayPopup{int32(dpi), connected, false, status, []trayRow{
		{trayHeader, "Deej  •  " + status, "", 56},
		{traySettings, "Settings", "\uE713", 43},
		{trayRefresh, "Re-scan audio sessions", "\uE72C", 39},
		{trayReconnect, "Reconnect controller", "\uE71B", 43},
		{trayQuit, "Quit Deej", "\uE7E8", 46},
		{trayHeader + 1, version, "", 30},
	}}
}

func (p *trayPopup) px(n int32) int32 { return (n*p.dpi + 48) / 96 }
func (p *trayPopup) row(id int32) *trayRow {
	for i := range p.rows {
		if int32(p.rows[i].id) == id {
			return &p.rows[i]
		}
	}
	return nil
}
func (p *trayPopup) measure(m *win.MEASUREITEMSTRUCT) bool {
	row := p.row(m.ItemID)
	if row == nil {
		return false
	}
	m.ItemWidth = uint32(p.px(264))
	m.ItemHeight = uint32(p.px(row.height))
	return true
}

func highContrast() bool {
	var hc struct {
		size, flags uint32
		scheme      *uint16
	}
	hc.size = uint32(unsafe.Sizeof(hc))
	const spiGetHighContrast = 0x42
	return win.SystemParametersInfo(spiGetHighContrast, hc.size, unsafe.Pointer(&hc), 0) && hc.flags&1 != 0
}

func (p *trayPopup) populate(menu win.HMENU, custom bool) bool {
	for i, r := range p.rows {
		if r.label == "" {
			continue
		}
		item := win.MENUITEMINFO{FMask: win.MIIM_ID | win.MIIM_STRING | win.MIIM_STATE | win.MIIM_FTYPE, WID: uint32(r.id), DwTypeData: trayText(r.label)}
		item.CbSize = uint32(unsafe.Sizeof(item))
		if r.id >= trayHeader {
			item.FState = win.MFS_DISABLED
		}
		if custom {
			item.FType = win.MFT_OWNERDRAW
			// Let arrow keys skip the decorative header and version.
			if r.id >= trayHeader {
				item.FType |= win.MFT_SEPARATOR
			}
		}
		if !win.InsertMenuItem(menu, uint32(i), true, &item) {
			return false
		}
	}
	return true
}

func (p *trayPopup) show(owner win.HWND, pt win.POINT) trayAction {
	menu := win.CreatePopupMenu()
	if menu == 0 {
		return 0
	}
	defer win.DestroyMenu(menu)
	if !p.populate(menu, !highContrast()) {
		return 0
	}
	win.SetForegroundWindow(owner)
	id := win.TrackPopupMenuEx(menu, win.TPM_RETURNCMD|win.TPM_RIGHTBUTTON|win.TPM_RIGHTALIGN, pt.X, pt.Y, owner, nil)
	win.PostMessage(owner, win.WM_NULL, 0, 0)
	return trayAction(id)
}

var fillTrayRect = windows.NewLazySystemDLL("user32.dll").NewProc("FillRect")

func trayRect(left, top, right, bottom int32) win.RECT {
	return win.RECT{Left: left, Top: top, Right: right, Bottom: bottom}
}

func trayFill(dc win.HDC, r win.RECT, c win.COLORREF) {
	b := win.CreateBrushIndirect(&win.LOGBRUSH{LbColor: c})
	if b == 0 {
		return
	}
	fillTrayRect.Call(uintptr(dc), uintptr(unsafe.Pointer(&r)), uintptr(b))
	win.DeleteObject(win.HGDIOBJ(b))
}

func (p *trayPopup) draw(item *win.DRAWITEMSTRUCT) bool {
	row := p.row(item.ItemID)
	if row == nil {
		return false
	}
	dc, r := item.HDC, item.RcItem
	ink, muted := win.RGB(34, 37, 41), win.RGB(81, 89, 97)
	paper, edge := win.RGB(248, 249, 250), win.RGB(201, 205, 210)
	footer := win.RGB(233, 235, 237)
	if p.dark {
		ink, muted = win.RGB(241, 242, 244), win.RGB(182, 189, 196)
		paper, edge = win.RGB(40, 43, 47), win.RGB(60, 65, 71)
		footer = win.RGB(27, 29, 32)
	}
	orange := win.RGB(235, 108, 55)
	const selected = 1 // ODS_SELECTED for menu items
	active := row.id < trayHeader && item.ItemState&selected != 0
	if active {
		paper = win.RGB(41, 45, 50)
		if p.dark {
			paper = win.RGB(18, 20, 23)
		}
		ink = win.RGB(255, 255, 255)
	}
	trayFill(dc, r, paper)
	x := func(n int32) int32 { return r.Left + p.px(n) }
	line := func(y int32) { trayFill(dc, trayRect(x(14), y, r.Right-p.px(14), y+1), edge) }
	if active {
		trayFill(dc, trayRect(r.Left, r.Top, x(4), r.Bottom), orange)
	}
	oldMode := win.SetBkMode(dc, win.TRANSPARENT)
	defer win.SetBkMode(dc, oldMode)
	text := func(s, face string, size, weight, left int32, color win.COLORREF, right bool) int32 {
		lf := win.LOGFONT{LfHeight: -p.px(size), LfWeight: weight, LfQuality: 5}
		copy(lf.LfFaceName[:], syscall.StringToUTF16(face))
		f := win.CreateFontIndirect(&lf)
		if f == 0 {
			return 0
		}
		defer win.DeleteObject(win.HGDIOBJ(f))
		defer win.SelectObject(dc, win.SelectObject(dc, win.HGDIOBJ(f)))
		defer win.SetTextColor(dc, win.SetTextColor(dc, color))
		box := trayRect(x(left), r.Top, r.Right-p.px(16), r.Bottom)
		flags := uint32(win.DT_SINGLELINE | win.DT_VCENTER | win.DT_NOPREFIX | win.DT_END_ELLIPSIS)
		if right {
			flags |= win.DT_RIGHT
		}
		str := syscall.StringToUTF16(s)
		win.DrawTextEx(dc, &str[0], int32(len(str)-1), &box, flags, nil)
		var extent win.SIZE
		win.GetTextExtentPoint32(dc, &str[0], int32(len(str)-1), &extent)
		return extent.CX
	}
	switch row.id {
	case trayHeader:
		line(r.Bottom - 1)
		end := x(17) + text("deej", "Arial Black", 27, 900, 14, ink, false)
		trayFill(dc, trayRect(end, r.Top+p.px(31), end+p.px(8), r.Top+p.px(39)), orange)
		lamp := win.RGB(172, 79, 18)
		if p.connected {
			lamp = win.RGB(68, 153, 116)
		}
		width := text(p.status, "Consolas", 13, 400, 96, ink, true)
		left := r.Right - p.px(31) - width
		trayFill(dc, trayRect(left, r.Top+p.px(24), left+p.px(8), r.Top+p.px(32)), lamp)
	case trayHeader + 1:
		trayFill(dc, r, footer)
		line(r.Top)
		text(row.label, "Consolas", 12, 400, 16, muted, false)
	default:
		if row.id == trayQuit {
			line(r.Top)
		}
		glyph := ink
		if active {
			glyph = orange
		}
		text(row.glyph, "Segoe MDL2 Assets", 16, 400, 17, glyph, false)
		text(row.label, "Segoe UI", 14, 600, 48, ink, false)
	}
	return true
}
