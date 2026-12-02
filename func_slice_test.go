// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 The Ebitengine Authors

//go:build darwin || freebsd || illumos || linux || netbsd

package purego_test

import (
	"path/filepath"
	"slices"
	"testing"

	"bnema.dev/purego"
	"bnema.dev/purego/internal/load"
	"bnema.dev/purego/internal/testlib"
)

func TestRegisterFuncStringSliceAndArray(t *testing.T) {
	libFileName := filepath.Join(t.TempDir(), "slicetest.so")
	if err := testlib.BuildSharedLib(t, "CC", libFileName, filepath.Join("testdata", "slicetest", "slice_test.c")); err != nil {
		t.Fatal(err)
	}
	lib, err := load.OpenLibrary(libFileName)
	if err != nil {
		t.Fatalf("Dlopen(%q) failed: %v", libFileName, err)
	}
	defer load.CloseLibrary(lib)

	var join func([]string) string
	purego.RegisterLibFunc(&join, lib, "join_strings")
	var get func(int32) []string
	purego.RegisterLibFunc(&get, lib, "get_strings")
	var sum func([4]float32) float32
	purego.RegisterLibFunc(&sum, lib, "sum_floats4")

	t.Run("[]string argument", func(t *testing.T) {
		if got := join([]string{"a", "bc", "def"}); got != "a,bc,def" {
			t.Errorf("join = %q, want %q", got, "a,bc,def")
		}
		if got := join([]string{}); got != "" {
			t.Errorf("join(empty) = %q, want empty", got)
		}
		if got := join(nil); got != "(null)" {
			t.Errorf("join(nil) = %q, want %q", got, "(null)")
		}
	})

	t.Run("[]string return", func(t *testing.T) {
		if got, want := get(0), []string{"alpha", "beta", "gamma"}; !slices.Equal(got, want) {
			t.Errorf("get = %q, want %q", got, want)
		}
		if got := get(1); got != nil {
			t.Errorf("get(NULL) = %q, want nil", got)
		}
	})

	t.Run("array argument", func(t *testing.T) {
		if got := sum([4]float32{1, 2, 3, 4.5}); got != 10.5 {
			t.Errorf("sum = %v, want 10.5", got)
		}
	})

	// The eight leading integers fill the arm64 integer registers, so the
	// remaining arguments are passed on the stack. Darwin arm64 packs stack
	// arguments separately from the register path, and the int32 before each
	// pointer checks that the pointer is aligned to 8 bytes.
	t.Run("[]string stack argument", func(t *testing.T) {
		var fn func(a1, a2, a3, a4, a5, a6, a7, a8 int, before int32, strs []string, after int32) string
		purego.RegisterLibFunc(&fn, lib, "stack_join_strings")
		for _, tc := range []struct {
			name string
			strs []string
			want string
		}{
			{"values", []string{"a", "bc"}, "a,bc"},
			{"empty", []string{}, ""},
			{"nil", nil, "(null)"},
		} {
			if got := fn(1, 2, 3, 4, 5, 6, 7, 8, 7, tc.strs, 9); got != tc.want {
				t.Errorf("%s: stack join = %q, want %q", tc.name, got, tc.want)
			}
		}
	})

	t.Run("array stack argument", func(t *testing.T) {
		var fn func(a1, a2, a3, a4, a5, a6, a7, a8 int, before int32, v [4]int32, after int32) int32
		purego.RegisterLibFunc(&fn, lib, "stack_sum_ints4")
		if got := fn(1, 2, 3, 4, 5, 6, 7, 8, 7, [4]int32{10, 20, 30, 40}, 9); got != 136 {
			t.Errorf("stack sum = %d, want 136", got)
		}
	})
}
