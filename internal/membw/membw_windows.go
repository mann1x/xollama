package membw

import (
	"fmt"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32              = windows.NewLazySystemDLL("kernel32.dll")
	procOpenFileMappingW  = kernel32.NewProc("OpenFileMappingW")
	procQueryPerfCounter  = kernel32.NewProc("QueryPerformanceCounter")
	systemSID, systemSIDE = windows.CreateWellKnownSid(windows.WinLocalSystemSid)
)

// Reader keeps the mapping open between reads.
type Reader struct {
	h    windows.Handle
	view uintptr
}

type mapped struct{ base unsafe.Pointer }

// The view is page aligned, so seq at offset 8 is aligned for the atomic.
func (m mapped) seq() uint64 { return atomic.LoadUint64((*uint64)(unsafe.Add(m.base, 8))) }

func (m mapped) copyTo(dst []byte) { copy(dst, unsafe.Slice((*byte)(m.base), Size)) }

// viewPointer turns MapViewOfFile's address into a pointer. Read through the
// variable's own address, which go vet accepts for memory the Go heap does
// not own.
func viewPointer(view *uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(view)) }

// open maps the block read-only and checks that SYSTEM owns it. The service
// names SYSTEM as the owner itself (O:SY, opencoti #2686): a LocalSystem
// process's default owner is BUILTIN\Administrators, which an elevated
// process gets too, and only SYSTEM may name SYSTEM. So a block an admin
// console made, or one a user squatted, is not the service's and is never
// read (measured on eleven2go, 2026-12-08).
func (r *Reader) open() error {
	if r.view != 0 {
		return nil
	}
	name, err := windows.UTF16PtrFromString(Name)
	if err != nil {
		return err
	}
	// Not there (no service, or one not running): absent, quietly.
	// READ_CONTROL too: the owner cannot be read without it. The service's
	// security grants authenticated users generic read, which includes it.
	h, _, _ := procOpenFileMappingW.Call(windows.FILE_MAP_READ|windows.READ_CONTROL, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return ErrAbsent
	}
	handle := windows.Handle(h)
	if systemSIDE != nil {
		windows.CloseHandle(handle)
		return systemSIDE
	}
	sd, err := windows.GetSecurityInfo(handle, windows.SE_KERNEL_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		windows.CloseHandle(handle)
		return fmt.Errorf("%w: its owner cannot be read: %v", ErrForeign, err)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil || !owner.Equals(systemSID) {
		windows.CloseHandle(handle)
		return fmt.Errorf("%w: owned by %v, not SYSTEM", ErrForeign, owner)
	}
	view, err := windows.MapViewOfFile(handle, windows.FILE_MAP_READ, 0, 0, Size)
	if err != nil {
		windows.CloseHandle(handle)
		return ErrAbsent
	}
	r.h, r.view = handle, view
	return nil
}

// Read returns the latest consistent sample and the counter it is aged
// against.
func (r *Reader) Read() (Block, uint64, error) {
	if err := r.open(); err != nil {
		return Block{}, 0, err
	}
	b, err := read(mapped{viewPointer(&r.view)})
	if err != nil {
		return Block{}, 0, err
	}
	var now int64
	procQueryPerfCounter.Call(uintptr(unsafe.Pointer(&now)))
	return b, uint64(now), nil
}

// Close unmaps the block.
func (r *Reader) Close() {
	if r.view != 0 {
		windows.UnmapViewOfFile(r.view)
		r.view = 0
	}
	if r.h != 0 {
		windows.CloseHandle(r.h)
		r.h = 0
	}
}

// WriteDenied reports whether this process is refused write access to the
// block, as every reader must be (only SYSTEM writes). A gate check.
func WriteDenied() (bool, error) {
	name, err := windows.UTF16PtrFromString(Name)
	if err != nil {
		return false, err
	}
	h, _, callErr := procOpenFileMappingW.Call(windows.FILE_MAP_WRITE, 0, uintptr(unsafe.Pointer(name)))
	if h != 0 {
		windows.CloseHandle(windows.Handle(h))
		return false, nil
	}
	if callErr == windows.ERROR_ACCESS_DENIED {
		return true, nil
	}
	return false, callErr
}
