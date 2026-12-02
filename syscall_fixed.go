// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build darwin || freebsd || illumos || linux || netbsd || windows

package purego

import (
	"math"
	"runtime"
	"unsafe"
)

// Syscall15 calls fn with up to 15 integer-class arguments. It does not
// allocate per call once its argument pool is warm. Unused arguments must be 0. Unlike SyscallN it does not use a
// variadic argument slice. Like SyscallN, a uintptr converted from an
// unsafe.Pointer in the call expression keeps its object alive and un-moved
// for the duration of the call (go:uintptrescapes); the object escapes to
// the heap. The C function must not retain the pointer after returning.
// Mixed integer/float arguments are not supported, as for SyscallN.
//
//go:uintptrescapes
func Syscall15(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15 uintptr) (r1, r2, err uintptr) {
	if fn == 0 {
		panic("purego: fn is nil")
	}
	if runtime.GOOS == "windows" {
		return syscall_syscallN(fn, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15)
	}
	// Must not live on the goroutine stack: a Go callback made by fn can move
	// that stack, and syscallX would store results through the stale address.
	s := thePool.Get().(*syscallArgs)
	*s = syscallArgs{
		fn: fn, a1: a1, a2: a2, a3: a3, a4: a4, a5: a5,
		a6: a6, a7: a7, a8: a8, a9: a9, a10: a10,
		a11: a11, a12: a12, a13: a13, a14: a14, a15: a15,
	}
	runtime_cgocall(syscallXABI0, unsafe.Pointer(s))
	r1, r2, err = s.a1, s.a2, s.a3
	thePool.Put(s)
	return r1, r2, err
}

// SyscallF6 calls fn with up to six integer-class arguments and returns its
// float64 result. Unused arguments must be 0. Float arguments are not supported.
// It does not allocate per call once its argument pool is warm. Like Syscall15,
// pointer-derived uintptr arguments keep their objects alive and cause them to
// escape; the C function must not retain those pointers after returning.
// SyscallF6 is supported only on non-Windows amd64 and arm64 platforms and
// panics with "not supported" on other platforms.
//
//go:uintptrescapes
func SyscallF6(fn, a1, a2, a3, a4, a5, a6 uintptr) float64 {
	if runtime.GOOS == "windows" || (runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64") {
		panic("not supported")
	}
	if fn == 0 {
		panic("purego: fn is nil")
	}
	// Keep the arguments off the goroutine stack, which a Go callback can move.
	s := thePool.Get().(*syscallArgs)
	*s = syscallArgs{fn: fn, a1: a1, a2: a2, a3: a3, a4: a4, a5: a5, a6: a6}
	runtime_cgocall(syscallXABI0, unsafe.Pointer(s))
	result := math.Float64frombits(uint64(s.f1))
	thePool.Put(s)
	return result
}

// Syscall6 is Syscall15 with six arguments. Like Syscall15, pointer-derived
// uintptr arguments keep their objects alive and cause them to escape.
//
//go:uintptrescapes
func Syscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, err uintptr) {
	return Syscall15(fn, a1, a2, a3, a4, a5, a6, 0, 0, 0, 0, 0, 0, 0, 0, 0)
}
