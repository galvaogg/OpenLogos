package desktop

import (
	"testing"
	"unsafe"
)

func TestTrayIconDataSize(t *testing.T) {
	const size32, size64 = 956, 976
	want := uintptr(size32)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		want = size64
	}
	if got := unsafe.Sizeof(trayIconData{}); got != want {
		t.Fatalf("NOTIFYICONDATAW size = %d, want %d", got, want)
	}
}

func TestTrayNotification(t *testing.T) {
	for _, tc := range []struct {
		name           string
		version4       bool
		wParam, lParam uintptr
		want           uint32
	}{
		{"v4 keyboard activation", true, 0, trayIconID<<16 | ninKeySelect, ninKeySelect},
		{"v4 mouse activation", true, 0, trayIconID<<16 | ninSelect, ninSelect},
		{"v4 context menu", true, 0, trayIconID<<16 | wmContextMenu, wmContextMenu},
		{"v4 wrong icon", true, 0, 2<<16 | ninSelect, 0},
		{"legacy mouse activation", false, trayIconID, wmLButtonUp, wmLButtonUp},
		{"legacy context menu", false, trayIconID, wmRButtonUp, wmContextMenu},
		{"legacy wrong icon", false, 2, wmLButtonUp, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := trayNotification(tc.version4, tc.wParam, tc.lParam); got != tc.want {
				t.Fatalf("notification = %#x, want %#x", got, tc.want)
			}
		})
	}
}

func TestTrayLeavesWindowCloseAvailable(t *testing.T) {
	tray := notificationTray{registered: true, data: trayIconData{hwnd: 1}}
	if tray.hideOnClose() || tray.hidden.Load() {
		t.Fatal("programmatic close was intercepted")
	}
	unavailable := notificationTray{userClose: true}
	if unavailable.hideOnClose() || unavailable.hidden.Load() {
		t.Fatal("the window was hidden without a tray icon")
	}
}
