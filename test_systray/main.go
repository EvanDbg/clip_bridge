package main

import (
	"fmt"
	"log"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	u32               = windows.NewLazySystemDLL("User32.dll")
	pRegisterClass    = u32.NewProc("RegisterClassExW")
	pCreateWindowEx   = u32.NewProc("CreateWindowExW")
	pDefWindowProc    = u32.NewProc("DefWindowProcW")
	pLoadIcon         = u32.NewProc("LoadIconW")
	pLoadCursor       = u32.NewProc("LoadCursorW")

	k32              = windows.NewLazySystemDLL("Kernel32.dll")
	pGetModuleHandle = k32.NewProc("GetModuleHandleW")

	s32              = windows.NewLazySystemDLL("Shell32.dll")
	pShellNotifyIcon = s32.NewProc("Shell_NotifyIconW")
)

type wndClassEx struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background windows.Handle
	MenuName, ClassName                *uint16
	IconSm                             windows.Handle
}

func wndProc(hWnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	ret, _, _ := pDefWindowProc.Call(uintptr(hWnd), uintptr(message), wParam, lParam)
	return ret
}

func main() {
	log.Println("Step 1: Getting module handle...")
	instanceHandle, _, err := pGetModuleHandle.Call(0)
	if instanceHandle == 0 {
		log.Fatalf("GetModuleHandle failed: %v", err)
	}
	log.Printf("Step 1 OK: instanceHandle = 0x%X", instanceHandle)

	log.Println("Step 2: Loading default icon...")
	iconHandle, _, err := pLoadIcon.Call(0, uintptr(32512)) // IDI_APPLICATION
	if iconHandle == 0 {
		log.Fatalf("LoadIcon failed: %v", err)
	}
	log.Printf("Step 2 OK: iconHandle = 0x%X", iconHandle)

	log.Println("Step 3: Loading default cursor...")
	cursorHandle, _, err := pLoadCursor.Call(0, uintptr(32512)) // IDC_ARROW
	if cursorHandle == 0 {
		log.Fatalf("LoadCursor failed: %v", err)
	}
	log.Printf("Step 3 OK: cursorHandle = 0x%X", cursorHandle)

	log.Println("Step 4: Creating class name...")
	className, err := windows.UTF16PtrFromString("DebugSystrayClass")
	if err != nil {
		log.Fatalf("UTF16PtrFromString failed: %v", err)
	}
	log.Println("Step 4 OK: className created")

	log.Println("Step 5: Registering window class...")
	wcex := &wndClassEx{
		Style:      0x0002 | 0x0001, // CS_HREDRAW | CS_VREDRAW
		WndProc:    windows.NewCallback(wndProc),
		Instance:   windows.Handle(instanceHandle),
		Icon:       windows.Handle(iconHandle),
		Cursor:     windows.Handle(cursorHandle),
		Background: windows.Handle(6), // COLOR_WINDOW + 1
		ClassName:  className,
		IconSm:     windows.Handle(iconHandle),
	}
	wcex.Size = uint32(unsafe.Sizeof(*wcex))

	res, _, err := pRegisterClass.Call(uintptr(unsafe.Pointer(wcex)))
	if res == 0 {
		log.Fatalf("RegisterClassEx failed: %v (error code: %d)", err, err.(windows.Errno))
	}
	log.Printf("Step 5 OK: class registered, res = %d", res)

	log.Println("Step 6: Creating window...")
	windowNamePtr, _ := windows.UTF16PtrFromString("")
	windowHandle, _, err := pCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(windowNamePtr)),
		0x00CF0000, // WS_OVERLAPPEDWINDOW
		0x80000000, // CW_USEDEFAULT
		0x80000000,
		0x80000000,
		0x80000000,
		0,
		0,
		instanceHandle,
		0,
	)
	if windowHandle == 0 {
		log.Fatalf("CreateWindowEx failed: %v (error code: %d)", err, err.(windows.Errno))
	}
	log.Printf("Step 6 OK: window created, handle = 0x%X", windowHandle)

	log.Println("===== ALL STEPS PASSED! =====")
	fmt.Println("Press Enter to exit...")
	fmt.Scanln()
}
