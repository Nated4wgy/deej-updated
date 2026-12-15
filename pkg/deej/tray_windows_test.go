package deej

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

// Render off-screen without starting a second mixer or claiming a COM port.
func TestTrayRendering(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for _, dark := range []bool{false, true} {
		for _, dpi := range []uint32{96, 120, 144, 192} {
			popup := newTrayPopup(dpi, "dev-precision-tray", dpi != 120)
			popup.dark = dark
			var width, height int32
			var items []win.DRAWITEMSTRUCT
			for _, row := range popup.rows {
				m := win.MEASUREITEMSTRUCT{ItemID: int32(row.id)}
				if !popup.measure(&m) || m.ItemHeight < 30*dpi/96 || m.ItemWidth < 260*dpi/96 {
					t.Fatal("invalid menu dimensions", m)
				}
				width = int32(m.ItemWidth)
				item := win.DRAWITEMSTRUCT{ItemID: m.ItemID, RcItem: win.RECT{Left: 0, Top: height, Right: width, Bottom: height + int32(m.ItemHeight)}}
				if row.id == trayRefresh {
					item.ItemState = 1
				}
				items = append(items, item)
				height = item.RcItem.Bottom
			}
			bmp, err := walk.NewBitmap(walk.Size{Width: int(width), Height: int(height)})
			if err != nil {
				t.Fatal(err)
			}
			defer bmp.Dispose()
			canvas, err := walk.NewCanvasFromImage(bmp)
			if err != nil {
				t.Fatal(err)
			}
			for _, item := range items {
				item.HDC = canvas.HDC()
				if !popup.draw(&item) {
					t.Fatal("unknown item", item.ItemID)
				}
			}
			canvas.Dispose()
			img, err := bmp.ToImage()
			if err != nil {
				t.Fatal(err)
			}
			for i := 3; i < len(img.Pix); i += 4 {
				img.Pix[i] = 255
			}
			if c := img.RGBAAt(1, int(items[2].RcItem.Top)+5); c.R != 235 || c.G != 108 || c.B != 55 {
				t.Fatalf("selection accent %v", c)
			}
			if c := img.RGBAAt(2, 2); (c.R < 100) != dark {
				t.Fatalf("incorrect tray theme %v", c)
			}
			if dir := os.Getenv("DEEJ_TRAY_PREVIEW"); dir != "" {
				f, err := os.Create(filepath.Join(dir, fmt.Sprintf("tray-%d-dark-%t.png", dpi, dark)))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(f, img)
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
		}
	}

}
func TestTrayMenuCommands(t *testing.T) {
	for _, custom := range []bool{true, false} {
		menu := win.CreatePopupMenu()
		if menu == 0 {
			t.Fatal("CreatePopupMenu failed")
		}
		defer win.DestroyMenu(menu)
		if !newTrayPopup(96, "v1", true).populate(menu, custom) {
			t.Fatal("InsertMenuItem failed")
		}
		want := []trayAction{trayHeader, traySettings, trayRefresh, trayReconnect, trayQuit, trayHeader + 1}
		if win.GetMenuItemCount(menu) != int32(len(want)) {
			t.Fatal("missing rows")
		}
		for i, id := range want {
			m := win.MENUITEMINFO{FMask: win.MIIM_ID | win.MIIM_STATE | win.MIIM_FTYPE}
			m.CbSize = uint32(unsafe.Sizeof(m))
			if !win.GetMenuItemInfo(menu, uint32(i), 1, &m) || m.WID != uint32(id) || (m.FState&win.MFS_DISABLED != 0) != (id >= trayHeader) || (m.FType&win.MFT_OWNERDRAW != 0) != custom {
				t.Fatalf("custom %v item %d: %+v", custom, i, m)
			}
		}
	}
}
