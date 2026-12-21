// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build darwin || linux

package purego_test

import (
	"runtime"
	"testing"
	"weak"

	"bnema.dev/purego"
)

// newFnPtrCallback registers a function variable that only purego can keep alive.
//
//go:noinline
func newFnPtrCallback() (uintptr, weak.Pointer[func() uintptr]) {
	fn := func() uintptr { return 1 }
	fnPtr := new(func() uintptr)
	*fnPtr = fn
	return purego.NewCallbackFnPtr(fnPtr), weak.Make(fnPtr)
}

// TestNewCallbackFnPtrKeepsVariableAlive checks that the address identifying a
// callback stays reserved while the callback exists. If the variable were
// collected, a new one could reuse its address and get the old callback.
func TestNewCallbackFnPtrKeepsVariableAlive(t *testing.T) {
	cb, variable := newFnPtrCallback()
	runtime.GC()
	if variable.Value() == nil {
		t.Fatal("function variable was collected while its callback is registered")
	}

	if err := purego.UnrefCallback(cb); err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	if variable.Value() != nil {
		t.Fatal("function variable is still retained after UnrefCallback")
	}
}

func TestUnrefCallbackFnPtrReleasesVariable(t *testing.T) {
	_, variable := newFnPtrCallback()
	if err := purego.UnrefCallbackFnPtr(variable.Value()); err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	if variable.Value() != nil {
		t.Fatal("function variable is still retained after UnrefCallbackFnPtr")
	}
}
