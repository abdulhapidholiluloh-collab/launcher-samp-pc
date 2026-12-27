//go:build windows && 386

// Program pembantu 32-bit: menjalankan gta_sa.exe lalu memuat samp.dll.
// Pemakaian: inject <folder GTA> <nama> <ip> <port> [file.asi...]
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	k32    = syscall.NewLazyDLL("kernel32.dll")
	alloc  = k32.NewProc("VirtualAllocEx")
	write  = k32.NewProc("WriteProcessMemory")
	thread = k32.NewProc("CreateRemoteThread")
	resume = k32.NewProc("ResumeThread")
	code   = k32.NewProc("GetExitCodeThread")
	load   = k32.NewProc("LoadLibraryW")
)

func run(dir, name, ip, port string, asi []string) error {
	exe := filepath.Join(dir, "gta_sa.exe")
	app, _ := syscall.UTF16PtrFromString(exe)
	cwd, _ := syscall.UTF16PtrFromString(dir)
	line, err := syscall.UTF16PtrFromString(fmt.Sprintf(`"%s" -c -n %s -h %s -p %s`, exe, name, ip, port))
	if err != nil {
		return err
	}
	si := syscall.StartupInfo{}
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi syscall.ProcessInformation
	const suspended = 0x4
	if err := syscall.CreateProcess(app, line, nil, nil, false, suspended, nil, cwd, &si, &pi); err != nil {
		return fmt.Errorf("gta_sa.exe gagal dijalankan: %v", err)
	}
	defer syscall.CloseHandle(pi.Process)
	defer syscall.CloseHandle(pi.Thread)
	if err := inject(pi.Process, filepath.Join(dir, "samp.dll")); err != nil {
		syscall.TerminateProcess(pi.Process, 1)
		return err
	}
	// Plugin yang gagal tidak membatalkan game, hanya dilaporkan.
	var failed []string
	for _, f := range asi {
		if inject(pi.Process, f) != nil {
			failed = append(failed, filepath.Base(f))
		}
	}
	resume.Call(uintptr(pi.Thread))
	if len(failed) > 0 {
		return fmt.Errorf("Game dibuka, tapi gagal memuat: %s", strings.Join(failed, ", "))
	}
	return nil
}

func inject(p syscall.Handle, dll string) error {
	path, err := syscall.UTF16FromString(dll)
	if err != nil {
		return err
	}
	size := uintptr(len(path) * 2)
	mem, _, e := alloc.Call(uintptr(p), 0, size, 0x3000, 0x04)
	if mem == 0 {
		return fmt.Errorf("gagal menyiapkan memori: %v", e)
	}
	if ok, _, e := write.Call(uintptr(p), mem, uintptr(unsafe.Pointer(&path[0])), size, 0); ok == 0 {
		return fmt.Errorf("gagal menulis memori: %v", e)
	}
	t, _, e := thread.Call(uintptr(p), 0, 0, load.Addr(), mem, 0, 0)
	if t == 0 {
		return fmt.Errorf("gagal memuat %s: %v", filepath.Base(dll), e)
	}
	defer syscall.CloseHandle(syscall.Handle(t))
	if s, _ := syscall.WaitForSingleObject(syscall.Handle(t), 10000); s != syscall.WAIT_OBJECT_0 {
		return fmt.Errorf("%s terlalu lama dimuat", filepath.Base(dll))
	}
	var module uint32
	code.Call(t, uintptr(unsafe.Pointer(&module)))
	if module == 0 {
		return fmt.Errorf("%s gagal dimuat", filepath.Base(dll))
	}
	return nil
}

func main() {
	if len(os.Args) < 5 {
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Args[3], os.Args[4], os.Args[5:]); err != nil {
		fmt.Print(err)
		os.Exit(1)
	}
}
