//go:build windows

package main

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

// Resolve the system directory using the native API rather than the process PATH.
func systemDirectory() (string, error) {
	p := syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW")
	b := make([]uint16, 32768)
	n, _, _ := p.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if n == 0 || n >= uintptr(len(b)) {
		return "", errors.New("cannot resolve system directory")
	}
	return syscall.UTF16ToString(b[:n]), nil
}

func collectWindowsEvents() ([]byte, error) {
	return collectWindowsChannel("System", `*[System[TimeCreated[timediff(@SystemTime) <= 172800000] and (EventID=41 or EventID=6008 or EventID=1074 or EventID=1001 or EventID=19 or EventID=12 or (Provider[@Name='Microsoft-Windows-WHEA-Logger'] and (EventID=17 or EventID=18)) or ((Provider[@Name='disk'] or Provider[@Name='Disk']) and (EventID=7 or EventID=51 or EventID=153)))]]`)
}
func collectApplicationEvents() ([]byte, error) {
	return collectWindowsChannel("Application", `*[System[TimeCreated[timediff(@SystemTime) <= 172800000] and ((Provider[@Name='Application Error'] and EventID=1000) or (Provider[@Name='Windows Error Reporting'] and EventID=1001) or (Provider[@Name='Application Hang'] and EventID=1002))]]`)
}
func collectWindowsChannel(channel, query string) ([]byte, error) {
	dir, e := systemDirectory()
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "wevtutil.exe"), "qe", channel, "/q:"+query, "/rd:true", "/c:100", "/f:xml", "/e:Events", "/uni:false")
	var out cappedOutput
	cmd.Stdout = &out
	if e = cmd.Run(); e != nil {
		return nil, errors.New("Windows event collection failed; check authorized local log access and query support")
	}
	return out.buf.Bytes(), nil
}
