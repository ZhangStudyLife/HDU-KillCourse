package main

import (
	"context"
	"net"
	"unsafe"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

func pipe() (string, string, error) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", "", err
	}
	sid := u.User.Sid.String()
	return `\\.\pipe\hdu-course-` + sid, `D:P(D;;GA;;;NU)(A;;GA;;;` + sid + ")", nil
}

func listenLocal() (net.Listener, error) {
	name, acl, e := pipe()
	if e != nil {
		return nil, e
	}
	return winio.ListenPipe(name, &winio.PipeConfig{SecurityDescriptor: acl})
}

func dialLocal(ctx context.Context) (net.Conn, error) {
	name, _, e := pipe()
	if e != nil {
		return nil, e
	}
	return winio.DialPipeContext(ctx, name)
}

func memoryMB() float64 {
	var m struct {
		Size, Faults  uint32
		Peak, Working uintptr
		Rest          [6]uintptr
	}
	m.Size = uint32(unsafe.Sizeof(m))
	proc := windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")
	proc.Call(uintptr(windows.CurrentProcess()), uintptr(unsafe.Pointer(&m)), uintptr(m.Size))
	return float64(m.Working>>10) / 1024
}
