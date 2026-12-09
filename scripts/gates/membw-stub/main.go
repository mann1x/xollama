//go:build windows

// membw-stub stands in for opencoti's oc-membw-svc.exe until it ships: a
// Windows service that publishes the agreed 128-byte block (opencoti #2685)
// in Global\opencoti-membw-v1 with made-up, moving numbers. It lets the
// installer's elevated step (app/xollama-membw.ps1), the owner check and the
// reader (internal/membw) be tested end to end on a real machine.
//
//	go build -o oc-membw-svc.exe ./scripts/gates/membw-stub
//
// Run by the service control manager it is a service; run from a console it
// writes until killed.
package main

import (
	"encoding/binary"
	"log"
	"math"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

const (
	name = `Global\opencoti-membw-v1`
	// The owner is set to SYSTEM explicitly: a LocalSystem process's default
	// owner is BUILTIN\Administrators, and only SYSTEM itself may name SYSTEM
	// as owner, so O:SY is what proves the block came from a service.
	sddlService = "O:SYD:P(A;;GA;;;SY)(A;;GR;;;AU)"
	// From a console (an admin, for the refusal test) the owner stays the
	// default, which readers must refuse.
	sddlConsole = "D:P(A;;GA;;;SY)(A;;GR;;;AU)"
	size        = 128
)

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	qpc      = kernel32.NewProc("QueryPerformanceCounter")
	qpf      = kernel32.NewProc("QueryPerformanceFrequency")
)

func publish(sddl string, stop <-chan struct{}) error {
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	sa := &windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	n, _ := windows.UTF16PtrFromString(name)
	h, err := windows.CreateFileMapping(windows.InvalidHandle, sa, windows.PAGE_READWRITE, 0, size, n)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	view, err := windows.MapViewOfFile(h, windows.FILE_MAP_WRITE, 0, 0, size)
	if err != nil {
		return err
	}
	defer windows.UnmapViewOfFile(view)
	base := *(*unsafe.Pointer)(unsafe.Pointer(&view))
	b := unsafe.Slice((*byte)(base), size)
	seq := (*uint64)(unsafe.Add(base, 8))
	var freq int64
	qpf.Call(uintptr(unsafe.Pointer(&freq)))
	le := binary.LittleEndian
	var readTotal, writeTotal uint64
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for i := 0; ; i++ {
		var now int64
		qpc.Call(uintptr(unsafe.Pointer(&now)))
		r := float32(20 + 10*math.Sin(float64(i)/8))
		w := r / 2
		readTotal += uint64(float64(r) * 0.25 * 1e9)
		writeTotal += uint64(float64(w) * 0.25 * 1e9)
		atomic.AddUint64(seq, 1) // odd: writing
		copy(b[0:], "OCMB")
		le.PutUint32(b[4:], 1)
		le.PutUint64(b[16:], uint64(now))
		le.PutUint64(b[24:], uint64(freq))
		le.PutUint64(b[32:], readTotal)
		le.PutUint64(b[40:], writeTotal)
		le.PutUint32(b[48:], math.Float32bits(r))
		le.PutUint32(b[52:], math.Float32bits(w))
		le.PutUint32(b[56:], math.Float32bits(51.2))
		le.PutUint32(b[60:], 1)
		le.PutUint32(b[64:], 250)
		le.PutUint32(b[68:], 0)
		le.PutUint32(b[80:], math.Float32bits(65))
		le.PutUint32(b[84:], math.Float32bits(float32(math.NaN())))
		le.PutUint32(b[88:], 0xFFFF) // a stub, not a real service version
		le.PutUint32(b[92:], 1)
		atomic.AddUint64(seq, 1) // even: stable
		select {
		case <-stop:
			return nil
		case <-tick.C:
		}
	}
}

type service struct{}

func (service) Execute(_ []string, req <-chan svc.ChangeRequest, st chan<- svc.Status) (bool, uint32) {
	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- publish(sddlService, stop) }()
	st <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for {
		select {
		case err := <-done:
			if err != nil {
				return true, 1
			}
			return false, 0
		case c := <-req:
			if c.Cmd == svc.Stop || c.Cmd == svc.Shutdown {
				st <- svc.Status{State: svc.StopPending}
				close(stop)
				<-done
				return false, 0
			}
			st <- c.CurrentStatus
		}
	}
}

func main() {
	if is, _ := svc.IsWindowsService(); is {
		if err := svc.Run("xOllamaMemBW", service{}); err != nil {
			log.Fatal(err)
		}
		return
	}
	log.Fatal(publish(sddlConsole, make(chan struct{})))
}
