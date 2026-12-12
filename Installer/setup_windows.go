package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

//go:embed payload.zip
var archive []byte
var u = syscall.NewLazyDLL("user32.dll")
var sh = syscall.NewLazyDLL("shell32.dll")
var ole = syscall.NewLazyDLL("ole32.dll")
var k = syscall.NewLazyDLL("kernel32.dll")
var adv = syscall.NewLazyDLL("advapi32.dll")

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const runValue = "NyaScreamWatcher"

func w(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func msg(s string, flags uintptr) uintptr {
	a, b := w(s), w("NyaScream 0.4.3 — установка")
	r, _, _ := u.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), flags)
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	return r
}
func errbox(e error) { msg("Операция не завершена:\n"+e.Error(), 0x10) }

type browseInfo struct {
	owner, root, display, title uintptr
	flags                       uint32
	callback, param             uintptr
	image                       int32
}

func pick() string {
	r, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(r) < 0 {
		return ""
	}
	defer ole.NewProc("CoUninitialize").Call()
	var display, buf [32768]uint16
	title := w("Выберите папку World of Warcraft (где находится Wow.exe)")
	bi := browseInfo{display: uintptr(unsafe.Pointer(&display[0])), title: uintptr(unsafe.Pointer(title)), flags: 0x41}
	pidl, _, _ := sh.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&bi)))
	runtime.KeepAlive(title)
	if pidl == 0 {
		return ""
	}
	defer ole.NewProc("CoTaskMemFree").Call(pidl)
	ok, _, _ := sh.NewProc("SHGetPathFromIDListW").Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:])
}
func startupEntry() (string, error) {
	var h syscall.Handle
	e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, w(runKey), 0, 1, &h)
	if e == syscall.Errno(2) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	defer syscall.RegCloseKey(h)
	var b [1024]uint16
	size := uint32(len(b) * 2)
	var typ uint32
	e = syscall.RegQueryValueEx(h, w(runValue), nil, &typ, (*byte)(unsafe.Pointer(&b[0])), &size)
	if e == syscall.Errno(2) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	if typ != 1 {
		return "", fmt.Errorf("неожиданный тип записи автозапуска")
	}
	return syscall.UTF16ToString(b[:]), nil
}
func setStartup(path string) error {
	var h syscall.Handle
	e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, w(runKey), 0, 2, &h)
	if e == syscall.Errno(2) && path == "" {
		return nil
	}
	if e != nil {
		return e
	}
	defer syscall.RegCloseKey(h)
	name := w(runValue)
	if path == "" {
		r, _, _ := adv.NewProc("RegDeleteValueW").Call(uintptr(h), uintptr(unsafe.Pointer(name)))
		runtime.KeepAlive(name)
		if r != 0 && r != 2 {
			return syscall.Errno(r)
		}
		return nil
	}
	cmd := `"` + path + `" --logon`
	d := syscall.StringToUTF16(cmd)
	if len(d) > 260 {
		return fmt.Errorf("путь автозапуска слишком длинный")
	}
	r, _, _ := adv.NewProc("RegSetValueExW").Call(uintptr(h), uintptr(unsafe.Pointer(name)), 0, 1, uintptr(unsafe.Pointer(&d[0])), uintptr(len(d)*2))
	runtime.KeepAlive(d)
	runtime.KeepAlive(name)
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}
func running() (names []string, root string, e error) {
	snap, e := syscall.CreateToolhelp32Snapshot(2, 0)
	if e != nil {
		return nil, "", e
	}
	defer syscall.CloseHandle(snap)
	p := syscall.ProcessEntry32{Size: uint32(unsafe.Sizeof(syscall.ProcessEntry32{}))}
	e = syscall.Process32First(snap, &p)
	for e == nil {
		n := strings.ToLower(syscall.UTF16ToString(p.ExeFile[:]))
		switch n {
		case "wow.exe", "wowflashwindow.exe", "wow-64.exe", "nyascream.exe", "nyascreamwatcher.exe":
			names = append(names, n)
			if strings.HasPrefix(n, "wow") && root == "" {
				h, er := syscall.OpenProcess(0x1000, false, p.ProcessID)
				if er == nil {
					var b [32768]uint16
					sz := uint32(len(b))
					r, _, _ := k.NewProc("QueryFullProcessImageNameW").Call(uintptr(h), 0, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&sz)))
					syscall.CloseHandle(h)
					if r != 0 {
						root = filepath.Dir(syscall.UTF16ToString(b[:]))
					}
				}
			}
		}
		e = syscall.Process32Next(snap, &p)
	}
	if e != syscall.Errno(18) {
		return nil, "", e
	}
	return names, root, nil
}
func waitClosed() bool {
	for {
		n, _, e := running()
		if e != nil {
			errbox(e)
			return false
		}
		if len(n) == 0 {
			return true
		}
		if msg("Закройте все клиенты WoW и оба компонента NyaScream через трей.\n\nОбнаружены: "+strings.Join(n, ", ")+"\n\nЗатем нажмите «Повтор».", 0x15) != 4 {
			return false
		}
	}
}
func previousWatcher(entry string) string {
	if strings.HasPrefix(entry, `"`) {
		p := strings.SplitN(entry, `"`, 3)
		if len(p) > 1 && filepath.IsAbs(p[1]) && strings.EqualFold(filepath.Base(p[1]), "NyaScreamWatcher.exe") {
			return p[1]
		}
	}
	return ""
}
func existingRoot(entry string) string {
	p := previousWatcher(entry)
	if p == "" {
		return ""
	}
	d := filepath.Dir(p)
	if strings.EqualFold(filepath.Base(d), "NyaScream") {
		return filepath.Dir(d)
	}
	return ""
}
func choose(exe, entry string) string {
	d := filepath.Dir(exe)
	c := []string{}
	if strings.EqualFold(filepath.Base(d), "NyaScream") {
		c = append(c, filepath.Dir(d))
	}
	c = append(c, existingRoot(entry))
	_, r, _ := running()
	c = append(c, r)
	for _, v := range c {
		if validRoot(v) {
			a := msg("Найдена папка WoW:\n"+v+"\n\nИспользовать её? «Нет» — выбрать вручную.", 0x23)
			if a == 6 {
				return v
			}
			if a == 2 {
				return ""
			}
			break
		}
	}
	return pick()
}
func launch(path string, args ...string) error {
	c := exec.Command(path, args...)
	c.Dir = filepath.Dir(path)
	if e := c.Start(); e != nil {
		return e
	}
	return c.Process.Release()
}
func main() {
	runtime.LockOSThread()
	exe, e := os.Executable()
	if e != nil {
		errbox(e)
		return
	}
	files, e := payload(archive)
	if e != nil {
		errbox(e)
		return
	}
	files["NyaScream/NyaScreamSetup.exe"] = nil
	if len(os.Args) == 4 && os.Args[1] == "--remove-after-parent" {
		pid, e := strconv.ParseUint(os.Args[3], 10, 32)
		if e != nil || pid == 0 {
			return
		}
		if h, e := syscall.OpenProcess(0x100000, false, uint32(pid)); e == nil {
			r, _ := syscall.WaitForSingleObject(h, 15000)
			syscall.CloseHandle(h)
			if r != 0 {
				errbox(fmt.Errorf("установщик ещё работает"))
				return
			}
		}
		uninstall(os.Args[2], files)
		return
	}
	choice := msg("Установить или обновить NyaScream 0.4.3?\n\nДа — установка / обновление.\nНет — удаление.\nОтмена — выход.", 0x23)
	if choice != 6 && choice != 7 {
		return
	}
	entry, e := startupEntry()
	if e != nil {
		errbox(e)
		return
	}
	root := choose(exe, entry)
	if root == "" {
		return
	}
	if !validRoot(root) {
		errbox(fmt.Errorf("в выбранной папке не найден клиент WoW"))
		return
	}
	if !waitClosed() {
		return
	}
	if choice == 7 {
		if msg("Удалить NyaScream из:\n"+root+"\n\nНастройки WTF, собственные звуки и прочие файлы сохраняются. Отключается автозапуск, если он относится к этой папке.", 0x24) != 6 {
			return
		}
		installed := filepath.Join(root, "NyaScream", "NyaScreamSetup.exe")
		if strings.EqualFold(filepath.Clean(exe), filepath.Clean(installed)) {
			tmp, e := os.MkdirTemp("", "NyaScreamUninstall-")
			if e != nil {
				errbox(e)
				return
			}
			b, e := os.ReadFile(exe)
			if e != nil {
				errbox(e)
				return
			}
			p := filepath.Join(tmp, "NyaScreamRemove.exe")
			if e = os.WriteFile(p, b, 0700); e == nil {
				e = launch(p, "--remove-after-parent", root, strconv.Itoa(os.Getpid()))
			}
			if e != nil {
				errbox(e)
			}
			return
		}
		uninstall(root, files)
		return
	}
	a := msg("Включить автоматический запуск монитора при входе в Windows?\n\nДа — запуск уведомлений при открытии обычного или Flash-клиента WoW.\nНет — только текущий сеанс; старый автозапуск NyaScream будет отключён.\nОтмена — ничего не устанавливать.", 0x23)
	if a != 6 && a != 7 {
		return
	}
	watch := filepath.Join(root, "NyaScream", "NyaScreamWatcher.exe")
	if a == 6 && len(syscall.StringToUTF16(`"`+watch+`" --logon`)) > 260 {
		errbox(fmt.Errorf("слишком длинный путь WoW для автозапуска"))
		return
	}
	files["NyaScream/NyaScreamSetup.exe"], e = os.ReadFile(exe)
	if e != nil {
		errbox(e)
		return
	}
	if strings.EqualFold(filepath.Clean(exe), filepath.Clean(filepath.Join(root, "NyaScream", "NyaScreamSetup.exe"))) {
		delete(files, "NyaScream/NyaScreamSetup.exe")
	} // running installer cannot replace itself
	// Copy the old custom sound only when discovered through the previous startup path and the destination has no custom file.
	if old := previousWatcher(entry); old != "" && !strings.EqualFold(filepath.Clean(old), filepath.Clean(watch)) {
		const n = "NyaScream/Sounds/Custom.wav"
		dst, er := safePath(root, n)
		if er != nil {
			errbox(er)
			return
		}
		if _, er = os.Stat(dst); os.IsNotExist(er) {
			src := filepath.Join(filepath.Dir(old), "Sounds", "Custom.wav")
			if st, er := os.Stat(src); er == nil && st.Mode().IsRegular() && st.Size() <= 20<<20 {
				if b, er := os.ReadFile(src); er == nil {
					files[n] = b
				} else {
					errbox(er)
					return
				}
			}
		}
	}
	if e = deploy(root, files); e != nil {
		errbox(e)
		return
	}
	path := ""
	if a == 6 {
		path = watch
	}
	if e = setStartup(path); e != nil {
		errbox(fmt.Errorf("файлы установлены, но автозапуск не изменён: %w", e))
		return
	}
	if e = launch(watch, "--logon"); e != nil {
		errbox(fmt.Errorf("файлы установлены, но монитор не запущен: %w", e))
		return
	}
	msg("NyaScream установлен в папку WoW.\n\nВременную распакованную папку можно удалить, если она не является выбранной папкой WoW. Запускайте игру привычным ярлыком. Для удаления откройте NyaScreamSetup.exe в папке WoW\\NyaScream.", 0x40)
}
func uninstall(root string, files map[string][]byte) {
	if !waitClosed() {
		return
	}
	entry, e := startupEntry()
	if e != nil {
		errbox(e)
		return
	}
	if strings.EqualFold(filepath.Clean(existingRoot(entry)), filepath.Clean(root)) {
		if e = setStartup(""); e != nil {
			errbox(e)
			return
		}
	}
	for _, n := range []string{"NyaScream/NyaScream.log", "NyaScream/NyaScreamWatcher.log"} {
		files[n] = nil
	}
	if e = removeFiles(root, files); e != nil {
		errbox(e)
		return
	}
	msg("NyaScream удалён. WTF и пользовательские файлы сохранены. Если был запущен временный помощник удаления, его копия останется во временной папке Windows.", 0x40)
}
