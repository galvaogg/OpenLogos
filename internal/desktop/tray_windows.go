package desktop

import (
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	trayMessage = 0x8001 // WM_APP + 1
	trayIconID  = 1

	wmDestroy      = 0x0002
	wmClose        = 0x0010
	wmContextMenu  = 0x007b
	wmSysCommand   = 0x0112
	wmLButtonUp    = 0x0202
	wmRButtonUp    = 0x0205
	scClose        = 0xf060
	ninSelect      = 0x0400
	ninKeySelect   = 0x0401
	trayIconAdd    = 0
	trayIconModify = 1
	trayIconDelete = 2
	trayIconFocus  = 3
	traySetVersion = 4
	trayVersion    = 4
)

var (
	trayUser32 = windows.NewLazySystemDLL("user32.dll")
	trayShell  = windows.NewLazySystemDLL("shell32.dll")
	trayComctl = windows.NewLazySystemDLL("comctl32.dll")

	getModuleHandle      = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW")
	loadIconImage        = trayUser32.NewProc("LoadImageW")
	loadDefaultIcon      = trayUser32.NewProc("LoadIconW")
	postWindowMessage    = trayUser32.NewProc("PostMessageW")
	registerWindowMsg    = trayUser32.NewProc("RegisterWindowMessageW")
	showTrayWindow       = trayUser32.NewProc("ShowWindow")
	isIconic             = trayUser32.NewProc("IsIconic")
	setForegroundWindow  = trayUser32.NewProc("SetForegroundWindow")
	invalidateTrayWindow = trayUser32.NewProc("InvalidateRect")
	createTrayMenu       = trayUser32.NewProc("CreatePopupMenu")
	appendTrayMenu       = trayUser32.NewProc("AppendMenuW")
	trackTrayMenu        = trayUser32.NewProc("TrackPopupMenu")
	destroyTrayMenu      = trayUser32.NewProc("DestroyMenu")
	getTrayCursor        = trayUser32.NewProc("GetCursorPos")
	shellNotifyIcon      = trayShell.NewProc("Shell_NotifyIconW")
	shellNotifyIconRect  = trayShell.NewProc("Shell_NotifyIconGetRect")
	setTraySubclass      = trayComctl.NewProc("SetWindowSubclass")
	removeTraySubclass   = trayComctl.NewProc("RemoveWindowSubclass")
	defTraySubclass      = trayComctl.NewProc("DefSubclassProc")
)

// Match the native NOTIFYICONDATAW layout, including pointer alignment.
type trayIconData struct {
	size            uint32
	hwnd            uintptr
	id              uint32
	flags           uint32
	callbackMessage uint32
	icon            uintptr
	tip             [128]uint16
	state           uint32
	stateMask       uint32
	info            [256]uint16
	version         uint32
	infoTitle       [64]uint16
	infoFlags       uint32
	guid            windows.GUID
	balloonIcon     uintptr
}

type notificationTray struct {
	data           trayIconData
	callback       uintptr
	taskbarCreated uint32
	registered     bool
	version4       bool
	userClose      bool
	hidden         atomic.Bool // Read by Gio's frame loop on the application goroutine.
}

func loadOpenLogosIcon(pixels uintptr) uintptr {
	module, _, _ := getModuleHandle.Call(0)
	const iconGroupID, imageIcon, lrShared = 101, 1, 0x8000
	icon, _, _ := loadIconImage.Call(module, iconGroupID, imageIcon, pixels, pixels, lrShared)
	return icon
}

func (t *notificationTray) install(hwnd uintptr) {
	if t.data.hwnd != 0 {
		return
	}
	icon := loadOpenLogosIcon(16)
	if icon == 0 {
		const idiApplication = 32512
		icon, _, _ = loadDefaultIcon.Call(0, idiApplication)
	}
	if icon == 0 {
		return
	}
	t.callback = windows.NewCallback(t.windowProc)
	ok, _, _ := setTraySubclass.Call(hwnd, t.callback, trayIconID, 0)
	if ok == 0 {
		return
	}
	taskbar, _, _ := registerWindowMsg.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("TaskbarCreated"))))
	t.taskbarCreated = uint32(taskbar)
	const nifMessage, nifIcon, nifTip, nifShowTip = 1, 2, 4, 0x80
	t.data = trayIconData{
		size: uint32(unsafe.Sizeof(t.data)),
		hwnd: hwnd, id: trayIconID, icon: icon, callbackMessage: trayMessage,
		flags: nifMessage | nifIcon | nifTip | nifShowTip, version: trayVersion,
	}
	copy(t.data.tip[:], windows.StringToUTF16("OpenLogos"))
	t.register()
}

func (t *notificationTray) notify(action uintptr) bool {
	ok, _, _ := shellNotifyIcon.Call(action, uintptr(unsafe.Pointer(&t.data)))
	return ok != 0
}

func (t *notificationTray) register() {
	t.registered = t.notify(trayIconAdd) || t.notify(trayIconModify)
	t.version4 = t.registered && t.notify(traySetVersion)
}

func (t *notificationTray) hideOnClose() bool {
	if !t.userClose || t.data.hwnd == 0 {
		return false
	}
	if !t.registered {
		t.register()
		if !t.registered {
			return false
		}
	}
	t.hidden.Store(true)
	const swHide = 0
	showTrayWindow.Call(t.data.hwnd, swHide)
	return true
}

func (t *notificationTray) show() {
	const swShow, swRestore = 5, 9
	mode := uintptr(swShow)
	if minimized, _, _ := isIconic.Call(t.data.hwnd); minimized != 0 {
		mode = swRestore
	}
	t.hidden.Store(false)
	showTrayWindow.Call(t.data.hwnd, mode)
	setForegroundWindow.Call(t.data.hwnd)
	invalidateTrayWindow.Call(t.data.hwnd, 0, 0)
}

func (t *notificationTray) windowProc(hwnd uintptr, msg uint32, wParam, lParam, _, _ uintptr) uintptr {
	switch msg {
	case wmSysCommand:
		// Gio also sends WM_CLOSE for renderer failures. Only the native Close action hides the window.
		if wParam&0xfff0 == scClose {
			t.userClose = true
			defer func() { t.userClose = false }()
		}
	case trayMessage:
		switch trayNotification(t.version4, wParam, lParam) {
		case ninSelect, ninKeySelect, wmLButtonUp:
			t.show()
		case wmContextMenu:
			t.menu()
		}
		return 0
	case wmDestroy:
		if t.registered {
			t.notify(trayIconDelete)
			t.registered = false
		}
		removeTraySubclass.Call(hwnd, t.callback, trayIconID)
	default:
		if t.taskbarCreated != 0 && msg == t.taskbarCreated {
			t.register()
			if !t.registered && t.hidden.Load() {
				t.show()
			}
		}
	}
	result, _, _ := defTraySubclass.Call(hwnd, uintptr(msg), wParam, lParam)
	return result
}

func trayNotification(version4 bool, wParam, lParam uintptr) uint32 {
	if version4 {
		if lParam>>16&0xffff == trayIconID {
			return uint32(lParam & 0xffff)
		}
		return 0
	}
	if wParam != trayIconID {
		return 0
	}
	if lParam == wmRButtonUp {
		return wmContextMenu
	}
	return uint32(lParam)
}

func (t *notificationTray) menu() {
	menu, _, _ := createTrayMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyTrayMenu.Call(menu)
	const open, exit = 1, 2
	for _, item := range []struct {
		id    uintptr
		label string
	}{{open, "Abrir OpenLogos"}, {exit, "Sair do OpenLogos"}} {
		ok, _, _ := appendTrayMenu.Call(menu, 0, item.id, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(item.label))))
		if ok == 0 {
			return
		}
	}
	x, y := t.menuAnchor()
	const tpmRightButton, tpmBottomAlign, tpmNoNotify, tpmReturnCmd = 2, 0x20, 0x80, 0x100
	setForegroundWindow.Call(t.data.hwnd)
	choice, _, _ := trackTrayMenu.Call(menu, tpmRightButton|tpmBottomAlign|tpmNoNotify|tpmReturnCmd,
		uintptr(x), uintptr(y), 0, t.data.hwnd, 0)
	// Win32 requires a benign queued message after a notification menu closes.
	postWindowMessage.Call(t.data.hwnd, 0, 0, 0)
	switch choice {
	case open:
		t.show()
	case exit:
		postWindowMessage.Call(t.data.hwnd, wmClose, 0, 0)
	default:
		t.notify(trayIconFocus)
	}
}

func (t *notificationTray) menuAnchor() (int32, int32) {
	var id struct {
		size uint32
		hwnd uintptr
		id   uint32
		guid windows.GUID
	}
	id.size, id.hwnd, id.id = uint32(unsafe.Sizeof(id)), t.data.hwnd, t.data.id
	var rect struct{ left, top, right, bottom int32 }
	result, _, _ := shellNotifyIconRect.Call(uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&rect)))
	if int32(result) >= 0 {
		return rect.left, rect.top
	}
	var cursor struct{ x, y int32 }
	getTrayCursor.Call(uintptr(unsafe.Pointer(&cursor)))
	return cursor.x, cursor.y
}
