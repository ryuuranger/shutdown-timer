//go:build windows

package main

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strconv"
    "strings"
    "syscall"
    "time"
    "unsafe"
)

var (
    user = syscall.NewLazyDLL("user32.dll")
    kernel = syscall.NewLazyDLL("kernel32.dll")
    gdi = syscall.NewLazyDLL("gdi32.dll")
    registerClass = user.NewProc("RegisterClassExW")
    createWindow = user.NewProc("CreateWindowExW")
    defWindow = user.NewProc("DefWindowProcW")
    getMessage = user.NewProc("GetMessageW")
    translateMessage = user.NewProc("TranslateMessage")
    dispatchMessage = user.NewProc("DispatchMessageW")
    postQuit = user.NewProc("PostQuitMessage")
    showWindow = user.NewProc("ShowWindow")
    updateWindow = user.NewProc("UpdateWindow")
    sendMessage = user.NewProc("SendMessageW")
    setText = user.NewProc("SetWindowTextW")
    getText = user.NewProc("GetWindowTextW")
    setFocus = user.NewProc("SetFocus")
    getFocus = user.NewProc("GetFocus")
    enableWindow = user.NewProc("EnableWindow")
    setTimer = user.NewProc("SetTimer")
    killTimer = user.NewProc("KillTimer")
    messageBox = user.NewProc("MessageBoxW")
    getSystemMetrics = user.NewProc("GetSystemMetrics")
    loadCursor = user.NewProc("LoadCursorW")
    loadIcon = user.NewProc("LoadIconW")
    getModuleHandle = kernel.NewProc("GetModuleHandleW")
    getStockObject = gdi.NewProc("GetStockObject")
    mainWindow, edit, status, scheduleButton, cancelButton uintptr
    instance, font uintptr
    deadline time.Time
)

const (
    wmDestroy = 0x0002
    wmCommand = 0x0111
    wmTimer = 0x0113
    wmKeyDown = 0x0100
    wmSetFont = 0x0030
    wsChild = 0x40000000
    wsVisible = 0x10000000
    wsTabStop = 0x00010000
    wsCaption = 0x00C00000
    wsSysMenu = 0x00080000
    wsMinimizeBox = 0x00020000
    wsExClientEdge = 0x00000200
    esNumber = 0x2000
    esAutoHScroll = 0x0080
    idSchedule = 1001
    idCancel = 1002
)

type point struct { X, Y int32 }
type msg struct { Hwnd uintptr; Message uint32; WParam, LParam uintptr; Time uint32; Pt point; LPrivate uint32 }
type wndClass struct {
    Size, Style uint32
    WndProc uintptr
    ClsExtra, WndExtra int32
    Instance, Icon, Cursor, Background uintptr
    MenuName, ClassName *uint16
    IconSm uintptr
}

func w(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func ptr(p *uint16) uintptr { return uintptr(unsafe.Pointer(p)) }
func text(h uintptr, s string) { setText.Call(h, ptr(w(s))) }
func dialog(s string, flags uintptr) { messageBox.Call(mainWindow, ptr(w(s)), ptr(w("Shutdown Timer")), flags) }
func control(class, label string, style, ex uintptr, x,y,width,height int, id uintptr) uintptr {
    h, _, _ := createWindow.Call(ex, ptr(w(class)), ptr(w(label)), wsChild|wsVisible|style, uintptr(x), uintptr(y), uintptr(width), uintptr(height), mainWindow, id, instance, 0)
    if h != 0 { sendMessage.Call(h, wmSetFont, font, 1) }
    return h
}
func shutdown(args ...string) error {
    root := os.Getenv("SystemRoot")
    if root == "" { root = `C:\Windows` }
    cmd := exec.Command(filepath.Join(root, "System32", "shutdown.exe"), args...)
    cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow:true, CreationFlags:0x08000000}
    output, err := cmd.CombinedOutput()
    if err != nil { return fmt.Errorf("%v\n%s", err, strings.TrimSpace(string(output))) }
    return nil
}
func updateCountdown() {
    if deadline.IsZero() { return }
    remaining := time.Until(deadline)
    if remaining <= 0 { text(status, "Shutdown time reached."); deadline = time.Time{}; enableWindow.Call(scheduleButton, 1); return }
    secs := int64((remaining + time.Second - 1) / time.Second)
    text(status, fmt.Sprintf("Shutting down in %02d:%02d:%02d", secs/3600, secs/60%60, secs%60))
}
func schedule() {
    if !deadline.IsZero() { return }
    var buf [64]uint16
    getText.Call(edit, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
    n, err := strconv.ParseInt(strings.TrimSpace(syscall.UTF16ToString(buf[:])), 10, 64)
    if err != nil || n < 1 || n > 10080 { dialog("Enter a whole number from 1 to 10080 minutes (7 days).", 0x30); return }
    if err := shutdown("/s", "/t", strconv.FormatInt(n*60,10)); err != nil { dialog("Windows could not schedule the shutdown.\nIf a shutdown is already pending, cancel it first.\n\n"+err.Error(), 0x10); return }
    deadline = time.Now().Add(time.Duration(n)*time.Minute)
    enableWindow.Call(scheduleButton, 0)
    updateCountdown()
}
func cancel() {
    if err := shutdown("/a"); err != nil { dialog("Windows could not cancel a shutdown. There may be no pending shutdown, or it may already be in progress.\n\n"+err.Error(), 0x30); return }
    deadline = time.Time{}
    enableWindow.Call(scheduleButton, 1)
    text(status, "Shutdown cancelled. You can schedule another.")
}
func windowProc(h uintptr, m uint32, wp, lp uintptr) uintptr {
    switch m {
    case wmCommand:
        if (wp>>16)&0xffff == 0 {
            switch wp&0xffff { case idSchedule: schedule(); return 0; case idCancel: cancel(); return 0 }
        }
    case wmTimer:
        updateCountdown(); return 0
    case wmDestroy:
        killTimer.Call(h,1); postQuit.Call(0); return 0
    }
    r,_,_ := defWindow.Call(h,uintptr(m),wp,lp); return r
}
func main() {
    runtime.LockOSThread()
    instance,_,_ = getModuleHandle.Call(0)
    font,_,_ = getStockObject.Call(17)
    cursor,_,_ := loadCursor.Call(0,32512)
    icon,_,_ := loadIcon.Call(0,32512)
    className := w("PortableShutdownTimerWin32")
    wc := wndClass{WndProc:syscall.NewCallback(windowProc),Instance:instance,Icon:icon,Cursor:cursor,Background:16,ClassName:className,IconSm:icon}
    wc.Size = uint32(unsafe.Sizeof(wc))
    if r,_,_ := registerClass.Call(uintptr(unsafe.Pointer(&wc))); r == 0 { dialog("Unable to register the window.",0x10); return }
    sw,_,_ := getSystemMetrics.Call(0); sh,_,_ := getSystemMetrics.Call(1)
    const width,height=440,300
    x,y := (int(sw)-width)/2,(int(sh)-height)/2
    mainWindow,_,_ = createWindow.Call(0,ptr(className),ptr(w("Shutdown Timer")),wsCaption|wsSysMenu|wsMinimizeBox,uintptr(x),uintptr(y),width,height,0,0,instance,0)
    if mainWindow == 0 { dialog("Unable to create the window.",0x10); return }
    control("STATIC","How many minutes until shutdown?",0,0,22,20,380,24,0)
    edit = control("EDIT","30",wsTabStop|esNumber|esAutoHScroll,wsExClientEdge,22,49,150,28,0)
    sendMessage.Call(edit,0x00C5,5,0) // EM_SETLIMITTEXT
    control("STATIC","minutes",0,0,182,54,100,22,0)
    scheduleButton = control("BUTTON","Schedule shutdown",wsTabStop|1,0,22,91,180,34,idSchedule)
    cancelButton = control("BUTTON","Cancel shutdown",wsTabStop,0,212,91,180,34,idCancel)
    status = control("STATIC","Ready. No timer started in this app.",0,0,22,144,390,28,0)
    control("STATIC","The timer stays active even if you close this app.\r\nReopen the app and click Cancel shutdown to stop it.\r\nSave your work: Windows may force apps to close.",0,0,22,180,392,65,0)
    if edit == 0 || scheduleButton == 0 || cancelButton == 0 || status == 0 { dialog("Unable to create all controls.",0x10); return }
    setTimer.Call(mainWindow,1,1000,0)
    showWindow.Call(mainWindow,5); updateWindow.Call(mainWindow)
    setFocus.Call(edit); sendMessage.Call(edit,0x00B1,0,^uintptr(0)) // select default text
    var message msg
    for {
        r,_,_ := getMessage.Call(uintptr(unsafe.Pointer(&message)),0,0,0)
        if int32(r) <= 0 { break }
        if message.Message == wmKeyDown && message.WParam == 13 {
            f,_,_ := getFocus.Call()
            if f == cancelButton { cancel(); continue }
            if f == edit || f == scheduleButton { schedule(); continue }
        }
        // Native tab navigation between the editable field and buttons.
        if message.Message == wmKeyDown && message.WParam == 9 {
            f,_,_ := getFocus.Call(); key,_,_ := user.NewProc("GetKeyState").Call(0x10)
            reverse := int16(key)<0
            target := edit
            if deadline.IsZero() {
                if !reverse { if f==edit { target=scheduleButton } else if f==scheduleButton { target=cancelButton } } else { if f==edit {target=cancelButton} else if f==cancelButton {target=scheduleButton} }
            } else if f==edit { target=cancelButton }
            setFocus.Call(target); continue
        }
        translateMessage.Call(uintptr(unsafe.Pointer(&message))); dispatchMessage.Call(uintptr(unsafe.Pointer(&message)))
    }
}
