package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var defaultMode = "worker" // watcher build sets this at link time
var watchMode, gameSessionMode bool
var watchSession, workerSession sessionState
var workerStartedAt time.Time

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const runValue = "NyaScreamWatcher"

var adv = syscall.NewLazyDLL("advapi32.dll")

func startupCommand() (string, error) {
	exe, e := os.Executable()
	if e != nil {
		return "", e
	}
	cmd := `"` + exe + `" --logon`
	if len(syscall.StringToUTF16(cmd)) > 260 {
		return "", fmt.Errorf("слишком длинный путь: переместите комплект в более короткую папку")
	}
	return cmd, nil
}
func startupEntry() (string, error) {
	var key syscall.Handle
	if e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, wstr(runKey), 0, 1, &key); e != nil {
		return "", e
	}
	defer syscall.RegCloseKey(key)
	var buf [1024]uint16
	size := uint32(len(buf) * 2)
	var typ uint32
	e := syscall.RegQueryValueEx(key, wstr(runValue), nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &size)
	if e == syscall.Errno(2) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	if typ != 1 {
		return "", fmt.Errorf("неожиданный тип записи автозапуска")
	}
	return syscall.UTF16ToString(buf[:]), nil
}
func changeStartup(enable bool) error {
	var key syscall.Handle
	if e := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, wstr(runKey), 0, 2, &key); e != nil {
		return e
	}
	defer syscall.RegCloseKey(key)
	name := wstr(runValue)
	if !enable {
		r, _, _ := adv.NewProc("RegDeleteValueW").Call(uintptr(key), uintptr(unsafe.Pointer(name)))
		runtime.KeepAlive(name)
		if r != 0 && r != 2 {
			return syscall.Errno(r)
		}
		return nil
	}
	cmd, e := startupCommand()
	if e != nil {
		return e
	}
	data := syscall.StringToUTF16(cmd)
	r, _, _ := adv.NewProc("RegSetValueExW").Call(uintptr(key), uintptr(unsafe.Pointer(name)), 0, 1, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
	runtime.KeepAlive(name)
	runtime.KeepAlive(data)
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}
func message(s string, flags uintptr) uintptr {
	p, t := wstr(s), wstr("NyaScream — монитор запуска")
	r, _, _ := u.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), flags)
	runtime.KeepAlive(p)
	runtime.KeepAlive(t)
	return r
}
func offerStartup() {
	current, e := startupEntry()
	cmd, ce := startupCommand()
	if e != nil || ce != nil {
		logger.Printf("startup read: %v %v", e, ce)
		return
	}
	if current == cmd {
		return
	}
	if message("Разрешить монитору NyaScream запускаться при входе в Windows?\n\nОн будет ожидать запуска Wow.exe или WowFlashWindow.exe и запускать уведомления только во время игры. Вы можете отключить автозапуск в меню значка монитора.\n\nНет — монитор работает только до завершения текущего сеанса Windows.", 0x4|0x20|0x100) == 6 {
		setStartup(true)
	}
}
func setStartup(enable bool) {
	if e := changeStartup(enable); e != nil {
		logger.Printf("startup change failed: %v", e)
		showError("Не удалось изменить автозапуск: " + e.Error())
		return
	}
	logger.Printf("startup enabled=%v (current user, explicit choice)", enable)
	if enable {
		message("Автозапуск монитора включён для текущего пользователя.", 0x40)
	} else {
		message("Автозапуск монитора отключён. Чтобы прекратить мониторинг сейчас, выберите «Выход».", 0x40)
	}
}
func watchTick() {
	now := time.Now()
	started, ended := watchSession.update(now, len(find()) > 0)
	if ended {
		logger.Print("WoW session ended; waiting")
	}
	if !started {
		return
	}
	path := filepath.Join(root, "NyaScream.exe")
	if _, e := os.Stat(path); e != nil {
		logger.Printf("worker missing: %v", e)
		showError("Не найден NyaScream.exe рядом с монитором.")
		return
	}
	verb, file, args, dir := wstr("open"), wstr(path), wstr("--game-session --quiet-if-running"), wstr(root)
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)), uintptr(unsafe.Pointer(args)), uintptr(unsafe.Pointer(dir)), 1)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(file)
	runtime.KeepAlive(args)
	runtime.KeepAlive(dir)
	logger.Printf("WoW session started; launch result=%d", r)
	if r <= 32 {
		showError(fmt.Sprintf("Не удалось запустить NyaScream.exe (код %d). Проверьте файл и разрешения Windows; можно запустить вручную.", r))
	}
}
func watcherItems() []string {
	return []string{"Монитор NyaScream — ожидает запуск WoW", "Включить автозапуск монитора", "Отключить автозапуск монитора", "Выход из монитора"}
}
