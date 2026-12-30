package main

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

// Password dienkripsi dengan DPAPI: hanya bisa dibuka oleh akun Windows yang sama.
type blob struct {
	n uint32
	p *byte
}

var (
	crypt32    = syscall.NewLazyDLL("crypt32.dll")
	procEnc    = crypt32.NewProc("CryptProtectData")
	procDec    = crypt32.NewProc("CryptUnprotectData")
	procFree   = syscall.NewLazyDLL("kernel32.dll").NewProc("LocalFree")
	procMsgBox = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
)

func dpapi(p *syscall.LazyProc, in []byte) ([]byte, error) {
	src := blob{uint32(len(in)), &in[0]}
	var dst blob
	r, _, err := p.Call(uintptr(unsafe.Pointer(&src)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&dst)))
	if r == 0 {
		return nil, err
	}
	out := append([]byte(nil), unsafe.Slice(dst.p, dst.n)...)
	procFree.Call(uintptr(unsafe.Pointer(dst.p)))
	return out, nil
}

func protect(b []byte) ([]byte, error)   { return dpapi(procEnc, b) }
func unprotect(b []byte) ([]byte, error) { return dpapi(procDec, b) }

func openURL(u string)    { exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start() }
func openFolder(p string) { exec.Command("explorer", p).Start() }
func fatalBox(text string) {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString("SMDR Monitor")
	procMsgBox.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
}

func drives() []string {
	out := []string{}
	for d := 'C'; d <= 'Z'; d++ {
		if _, err := os.Stat(string(d) + ":\\"); err == nil {
			out = append(out, string(d)+":\\")
		}
	}
	return out
}
