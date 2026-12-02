// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build darwin || freebsd || illumos || linux || netbsd || windows

package purego

import "reflect"

// MaxArgs re-exports maxArgs for external tests.
const MaxArgs = maxArgs

// NumOfIntegerRegisters re-exports numOfIntegerRegisters for external tests.
func NumOfIntegerRegisters() int {
	return numOfIntegerRegisters()
}

// EstimateStackBytes re-exports estimateStackBytes for external tests.
func EstimateStackBytes(ty reflect.Type) int {
	return estimateStackBytes(ty)
}

// StructReturnInMemory re-exports structReturnInMemory for external tests.
func StructReturnInMemory(outType reflect.Type) bool {
	return structReturnInMemory(outType)
}
