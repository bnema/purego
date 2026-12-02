// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

package purego_test

import (
	"reflect"
	"testing"

	"bnema.dev/purego"
)

// TestEstimateStackBytesDarwinArm64 checks that registration measures stack
// arguments with the same register and packing rules as the call.
func TestEstimateStackBytesDarwinArm64(t *testing.T) {
	type pair struct{ A, B int64 }
	type hfa2 struct{ A, B float64 }
	type big struct{ A, B, C int64 }
	i32 := reflect.TypeFor[int32]()
	i64 := reflect.TypeFor[int64]()
	f64 := reflect.TypeFor[float64]()
	repeat := func(ty reflect.Type, n int) []reflect.Type {
		out := make([]reflect.Type, n)
		for i := range out {
			out[i] = ty
		}
		return out
	}
	sig := func(groups ...[]reflect.Type) reflect.Type {
		var in []reflect.Type
		for _, g := range groups {
			in = append(in, g...)
		}
		return reflect.FuncOf(in, nil, false)
	}
	one := func(ty reflect.Type) []reflect.Type { return []reflect.Type{ty} }

	for _, tc := range []struct {
		name string
		ty   reflect.Type
		want int
	}{
		{"no_stack", sig(repeat(i64, 8)), 0},
		{"int32s_pack", sig(repeat(i64, 8), repeat(i32, 3)), 16},
		// A spilled array is one pointer, not its 256 bytes.
		{"large_array_is_one_pointer", sig(repeat(i64, 8), one(reflect.TypeFor[[256]byte]())), 8},
		// Each pointer after an int32 starts on an 8-byte boundary.
		{"pointer_after_int32_is_aligned", sig(repeat(i64, 8), one(i32), one(reflect.TypeFor[[1]byte]()), one(i32), one(reflect.TypeFor[[]string]())), 32},
		// The two-word struct spills whole; the next int64 still takes x7.
		{"pair_spills_next_int_uses_register", sig(repeat(i64, 7), one(reflect.TypeFor[pair]()), repeat(i64, 24)), 200},
		{"pair_spills_at_limit", sig(repeat(i64, 7), one(reflect.TypeFor[pair]()), repeat(i64, 23)), 192},
		// An HFA uses float registers even when the integer ones are full.
		{"hfa_in_float_registers", sig(repeat(i64, 8), one(reflect.TypeFor[hfa2]())), 0},
		{"hfa_spills_when_floats_full", sig(repeat(f64, 8), one(reflect.TypeFor[hfa2]())), 16},
		// A struct over 16 bytes is passed as a pointer in a register.
		{"big_struct_by_pointer", sig(repeat(i64, 7), one(reflect.TypeFor[big]())), 0},
		{"zero_size_struct", sig(repeat(i64, 8), one(reflect.TypeFor[struct{}]())), 0},
		{"string_and_func_are_pointers", sig(repeat(i64, 8), one(reflect.TypeFor[string]()), one(reflect.TypeFor[func()]())), 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := purego.EstimateStackBytes(tc.ty); got != tc.want {
				t.Errorf("EstimateStackBytes = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestRegisterFuncStackLimitDarwinArm64 checks the stack limit at
// registration around a spilled two-word struct.
func TestRegisterFuncStackLimitDarwinArm64(t *testing.T) {
	type pair struct{ A, B int64 }
	in := make([]reflect.Type, 0, 32)
	for range 7 {
		in = append(in, reflect.TypeFor[int64]())
	}
	in = append(in, reflect.TypeFor[pair]())
	for range 23 {
		in = append(in, reflect.TypeFor[int64]())
	}
	register := func(in []reflect.Type) (r any) {
		defer func() { r = recover() }()
		fn := reflect.New(reflect.FuncOf(in, nil, false))
		purego.RegisterFunc(fn.Interface(), 1)
		return nil
	}
	if r := register(in); r != nil {
		t.Fatalf("192 stack bytes: unexpected panic %v", r)
	}
	if r := register(append(in, reflect.TypeFor[int64]())); r != "purego: too many stack arguments" {
		t.Fatalf("200 stack bytes: panic = %v, want too many stack arguments", r)
	}
}
