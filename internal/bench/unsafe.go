package bench

import (
	"runtime"
	"unsafe"
)

func unsafePointer(p *byte) unsafe.Pointer {
	return unsafe.Pointer(p)
}

func runtimeKeep(sink byte) {
	runtime.KeepAlive(sink)
}
