package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var g = syscall.NewLazyDLL("gdi32.dll")
var k = syscall.NewLazyDLL("kernel32.dll")
var m = syscall.NewLazyDLL("winmm.dll")
var getPID = u.NewProc("GetWindowThreadProcessId")
var getFG = u.NewProc("GetForegroundWindow")
var visible = u.NewProc("IsWindowVisible")
var isWindow = u.NewProc("IsWindow")
var getAncestor = u.NewProc("GetAncestor")
var flashProc = u.NewProc("FlashWindowEx")
var iconic = u.NewProc("IsIconic")
var getRect = u.NewProc("GetClientRect")
var getDC = u.NewProc("GetDC")
var releaseDC = u.NewProc("ReleaseDC")
var enumWindows = u.NewProc("EnumWindows")
var createDC = g.NewProc("CreateCompatibleDC")
var deleteDC = g.NewProc("DeleteDC")
var createDIB = g.NewProc("CreateDIBSection")
var selectObj = g.NewProc("SelectObject")
var deleteObj = g.NewProc("DeleteObject")
var bitblt = g.NewProc("BitBlt")
var flush = g.NewProc("GdiFlush")
var open = k.NewProc("OpenProcess")
var query = k.NewProc("QueryFullProcessImageNameW")
var closeH = k.NewProc("CloseHandle")
var play = m.NewProc("PlaySoundW")
var logger *log.Logger
var audioQueue = make(chan packet, 32)
var root string
var windows []win
var enumerationCallback = syscall.NewCallback(func(h, l uintptr) uintptr {
	if len(windows) >= 8 {
		return 0
	}
	if v, _, _ := visible.Call(h); v == 0 {
		return 1
	}
	pid := pidOf(h)
	if pid == 0 {
		return 1
	}
	proc, _, _ := open.Call(0x1000, 0, uintptr(pid))
	if proc == 0 {
		return 1
	}
	defer closeH.Call(proc)
	var buf [32768]uint16
	n := uint32(len(buf))
	r, _, _ := query.Call(proc, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 {
		return 1
	}
	name := filepath.Base(syscall.UTF16ToString(buf[:]))
	if isWoWImage(name) {
		windows = append(windows, win{h, pid, name})
	}
	return 1
})

type win struct {
	h     uintptr
	pid   uint32
	image string
}
type rect struct{ left, top, right, bottom int32 }
type bitmapInfo struct {
	size                   uint32
	width, height          int32
	planes, bitCount       uint16
	compression, sizeImage uint32
	xppm, yppm             int32
	clrUsed, clrImportant  uint32
}

func pidOf(h uintptr) uint32 {
	var pid uint32
	getPID.Call(h, uintptr(unsafe.Pointer(&pid)))
	return pid
}
func find() []win { windows = nil; enumWindows.Call(enumerationCallback, 0); return windows }
func capture(h uintptr) (packet, string) {
	var r rect
	if ok, _, _ := getRect.Call(h, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return packet{}, "no-client-rect"
	}
	w, ht := int(r.right-r.left), int(r.bottom-r.top)
	if w < 64 || ht < 32 {
		return packet{}, "unsupported-size"
	}
	if w > 850 {
		w = 850
	}
	if ht > 160 {
		ht = 160
	}
	dc, _, _ := getDC.Call(h)
	if dc == 0 {
		return packet{}, "no-client-dc"
	}
	defer releaseDC.Call(h, dc)
	mem, _, _ := createDC.Call(dc)
	if mem == 0 {
		return packet{}, "no-memory-dc"
	}
	defer deleteDC.Call(mem)
	info := bitmapInfo{size: 40, width: int32(w), height: -int32(ht), planes: 1, bitCount: 32}
	var ptr uintptr
	bmp, _, _ := createDIB.Call(mem, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if bmp == 0 || ptr == 0 {
		return packet{}, "no-dib"
	}
	defer deleteObj.Call(bmp)
	old, _, _ := selectObj.Call(mem, bmp)
	if old == 0 || old == ^uintptr(0) {
		return packet{}, "select-failed"
	}
	defer selectObj.Call(mem, old)
	b := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), w*ht*4)
	clear(b)
	ok, _, _ := bitblt.Call(mem, 0, 0, uintptr(w), uintptr(ht), dc, 0, 0, 0x00CC0020)
	flush.Call()
	if ok != 0 {
		if p, valid := decode(b, w, ht); valid {
			return p, "BitBlt(client DC)"
		}
	}
	return packet{}, "no-marker"
}

type point struct{ x, y int32 }
type msg struct {
	hwnd           uintptr
	message        uint32
	wparam, lparam uintptr
	time           uint32
	pt             point
	private        uint32
}
type wndClass struct {
	style                                  uint32
	proc                                   uintptr
	clsExtra, wndExtra                     int32
	instance, icon, cursor, bg, menu, name uintptr
}
type notifyIconData struct {
	size                uint32
	hwnd                uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, stateMask    uint32
	info                [256]uint16
	version             uint32
	infoTitle           [64]uint16
	infoFlags           uint32
	guid                [16]byte
	balloonIcon         uintptr
}

const trayMsg = 0x8001

var hwnd, taskbarMsg uintptr
var nid notifyIconData
var windowsCache []win
var refreshAt time.Time
var last = map[uintptr]seen{}

func wstr(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func showError(s string) {
	p := wstr(s)
	t := wstr("NyaScream")
	u.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), 0x10)
	runtime.KeepAlive(p)
	runtime.KeepAlive(t)
}
func trayAdd() bool {
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("Shell_NotifyIconW").Call(0, uintptr(unsafe.Pointer(&nid)))
	return r != 0
}

// Select the client-specific request. Flash client uses the captured window; ordinary client retains the existing root-owner selection.
// Return value is the previous caption state, NOT a success indication.
func flash(h uintptr, pid uint32, image string) {
	if valid, _, _ := isWindow.Call(h); valid == 0 || pidOf(h) != pid {
		logger.Printf("flash skipped: stale hwnd=%x pid=%d", h, pid)
		return
	}
	plan := flashPlanFor(image)
	owner, _, _ := getAncestor.Call(h, 3)
	ownerOK := false
	if owner != 0 && pidOf(owner) == pid {
		v, _, _ := visible.Call(owner)
		ownerOK = v != 0
	}
	target := flashTarget(plan, h, owner, ownerOK)
	fg, _, _ := getFG.Call()
	if fg == 0 || pidOf(fg) == pid {
		logger.Printf("flash skipped: WoW foreground or unknown focus hwnd=%x", target)
		return
	}
	f := struct {
		size                  uint32
		hwnd                  uintptr
		flags, count, timeout uint32
	}{0, target, plan.flags, plan.count, plan.timeout}
	f.size = uint32(unsafe.Sizeof(f))
	r, _, _ := flashProc.Call(uintptr(unsafe.Pointer(&f)))
	logger.Printf("flash requested image=%s hwnd=%x rootowner=%x owner-valid=%v target=%x pid=%d flags=0x%x count=%d timeout=%d previous-caption-active=%v", image, h, owner, ownerOK, target, pid, f.flags, f.count, f.timeout, r != 0)
}
func audioWorker() {
	for p := range audioQueue {
		name := []string{"Nya_100.wav", "Classic.wav", "Custom.wav", ""}[p.Sound]
		if name == "" {
			continue
		}
		path := filepath.Join(root, "Sounds", name)
		b, e := os.ReadFile(path)
		if e == nil {
			b, e = scaleWAV(b, p.Volume)
		}
		if e != nil {
			logger.Printf("sound %s error: %v", name, e)
			continue
		}
		r, _, _ := play.Call(uintptr(unsafe.Pointer(&b[0])), 0, 0x6)
		runtime.KeepAlive(b)
		logger.Printf("audio event=%d sound=%s volume=%d accepted=%v", p.Event, name, p.Volume, r != 0)
	}
}
func poll() {
	now := time.Now()
	if now.After(refreshAt) {
		windowsCache = find()
		refreshAt = now.Add(2 * time.Second)
		if gameSessionMode {
			_, ended := workerSession.update(now, len(windowsCache) > 0)
			if ended || (!workerSession.active && now.Sub(workerStartedAt) > 2*sessionGrace) {
				logger.Print("WoW closed; ending notification session")
				u.NewProc("DestroyWindow").Call(hwnd)
				return
			}
		}
		live := map[uintptr]bool{}
		for _, w := range windowsCache {
			live[w.h] = true
		}
		for h := range last {
			if !live[h] {
				delete(last, h)
			}
		}
	}
	fg, _, _ := getFG.Call()
	fpid := pidOf(fg)
	for _, w := range windowsCache {
		// Avoid stale cached HWNDs after a process has exited/restarted.
		if pidOf(w.h) != w.pid {
			delete(last, w.h)
			continue
		}
		p, mode := capture(w.h)
		if mode != "BitBlt(client DC)" {
			continue
		}
		old, ok := last[w.h]
		if ok && old.pid == w.pid && old.p == p {
			continue
		}
		last[w.h] = seen{w.pid, p}
		focused := fg == 0 || fpid == w.pid
		if !eligible(p, focused) {
			logger.Printf("suppressed hwnd=%x %s (foreground)", w.h, p)
			continue
		}
		logger.Printf("ALERT hwnd=%x pid=%d %s", w.h, w.pid, p)
		if p.Flags&2 != 0 {
			flash(w.h, w.pid, w.image)
		} else {
			logger.Printf("flash disabled by packet flags=%d", p.Flags)
		}
		if p.Flags&1 != 0 && p.Volume > 0 && p.Sound < 3 {
			select {
			case audioQueue <- p:
			default:
				logger.Print("audio queue full")
			}
		}
	}
}
func menu() {
	m, _, _ := u.NewProc("CreatePopupMenu").Call()
	if m == 0 {
		return
	}
	defer u.NewProc("DestroyMenu").Call(m)
	a := u.NewProc("AppendMenuW")
	items := []string{"Настройки: Esc → Интерфейс → Модификации → NyaScream", "Проверить звук (70%)", "Открыть журнал", "Выход"}
	if watchMode {
		items = watcherItems()
	}
	for i, s := range items {
		p := wstr(s)
		fl := uintptr(0)
		if i == 0 {
			fl = 1
		}
		a.Call(m, fl, uintptr(i+1), uintptr(unsafe.Pointer(p)))
		runtime.KeepAlive(p)
	}
	var pos point
	u.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pos)))
	u.NewProc("SetForegroundWindow").Call(hwnd)
	cmd, _, _ := u.NewProc("TrackPopupMenu").Call(m, 0x100|2, uintptr(pos.x), uintptr(pos.y), 0, hwnd, 0)
	if watchMode {
		switch cmd {
		case 2:
			setStartup(true)
		case 3:
			setStartup(false)
		case 4:
			u.NewProc("DestroyWindow").Call(hwnd)
		}
		u.NewProc("PostMessageW").Call(hwnd, 0, 0, 0)
		return
	}
	switch cmd {
	case 2:
		select {
		case audioQueue <- packet{Event: 14, Volume: 70, Sound: 0, Flags: 5}:
		default:
		}
	case 3:
		p := wstr(filepath.Join(root, "NyaScream.log"))
		syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(hwnd, 0, uintptr(unsafe.Pointer(p)), 0, 0, 1)
		runtime.KeepAlive(p)
	case 4:
		u.NewProc("DestroyWindow").Call(hwnd)
	}
	u.NewProc("PostMessageW").Call(hwnd, 0, 0, 0)
}
func wndProc(h, m, a, b uintptr) uintptr {
	switch {
	case m == 0x113:
		if watchMode {
			watchTick()
		} else {
			poll()
		}
		return 0
	case m == taskbarMsg && taskbarMsg != 0:
		trayAdd()
		return 0
	case m == trayMsg:
		if b == 0x205 || b == 0x202 || b == 0x203 {
			menu()
		}
		return 0
	case m == 2:
		u.NewProc("KillTimer").Call(h, 1)
		syscall.NewLazyDLL("shell32.dll").NewProc("Shell_NotifyIconW").Call(2, uintptr(unsafe.Pointer(&nid)))
		u.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := u.NewProc("DefWindowProcW").Call(h, m, a, b)
	return r
}
func main() {
	runtime.LockOSThread()
	exe, e := os.Executable()
	if e != nil {
		return
	}
	root = filepath.Dir(exe)
	watchMode = defaultMode == "watcher"
	quiet, logon := false, false
	for _, arg := range os.Args[1:] {
		switch arg {
		case "--quiet-if-running":
			quiet = true
		case "--game-session":
			gameSessionMode = true
		case "--logon":
			logon = true
		}
	}
	mutexName := "Local\\NyaScreamBridge041"
	if watchMode {
		mutexName = "Local\\NyaScreamWatcher042"
	}
	name := wstr(mutexName)
	mutex, _, err := k.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	runtime.KeepAlive(name)
	if mutex == 0 {
		showError("Не удалось создать мьютекс")
		return
	}
	defer closeH.Call(mutex)
	if err == syscall.Errno(183) {
		if !quiet && !logon {
			showError("NyaScream уже запущен")
		}
		return
	}
	logName := "NyaScream.log"
	if watchMode {
		logName = "NyaScreamWatcher.log"
	}
	f, e := os.OpenFile(filepath.Join(root, logName), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if e != nil {
		showError("Не удалось создать журнал. Распакуйте архив в доступную для записи папку.")
		return
	}
	defer f.Close()
	logger = log.New(f, "", log.LstdFlags|log.Lmicroseconds)
	logger.Printf("NyaScream 0.4.3 Flash compatibility preview; watcher=%v game-session=%v; no game memory, no screenshots saved", watchMode, gameSessionMode)
	instance, _, _ := k.NewProc("GetModuleHandleW").Call(0)
	class := wstr("NyaScreamPacket041")
	title := wstr("NyaScream")
	wc := wndClass{proc: syscall.NewCallback(wndProc), instance: instance, name: uintptr(unsafe.Pointer(class))}
	r, _, _ := u.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 {
		showError("Не удалось зарегистрировать окно")
		return
	}
	hwnd, _, _ = u.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 0, 0, 0, 0, instance, 0)
	runtime.KeepAlive(class)
	runtime.KeepAlive(title)
	if hwnd == 0 {
		showError("Не удалось создать окно")
		return
	}
	taskbar := wstr("TaskbarCreated")
	taskbarMsg, _, _ = u.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(taskbar)))
	runtime.KeepAlive(taskbar)
	ico, _, _ := u.NewProc("LoadIconW").Call(0, 32516)
	nid = notifyIconData{size: uint32(unsafe.Sizeof(notifyIconData{})), hwnd: hwnd, id: 1, flags: 7, callback: trayMsg, icon: ico}
	tip := "NyaScream — уведомления WoW"
	if watchMode {
		tip = "NyaScream — монитор запуска WoW"
	}
	copy(nid.tip[:], syscall.StringToUTF16(tip))
	if !trayAdd() {
		showError("Не удалось создать значок в трее")
		return
	}
	interval := uintptr(250)
	if watchMode {
		interval = 2000
		if !logon {
			offerStartup()
		}
		watchTick()
	} else {
		workerStartedAt = time.Now()
		go audioWorker()
	}
	r, _, _ = u.NewProc("SetTimer").Call(hwnd, 1, interval, 0)
	if r == 0 {
		showError("Не удалось запустить приёмник")
		u.NewProc("DestroyWindow").Call(hwnd)
		return
	}
	if watchMode {
		logger.Print("Waiting for WoW; no capture or audio in watcher")
	} else {
		logger.Print("Listening for visual packets")
	}
	var m msg
	for {
		r, _, _ := u.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		u.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		u.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
}
