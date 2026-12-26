package vbtest

import (
	"reflect"
	"testing"

	"github.com/spf13/pflag"
)

func newFlagSet() (*pflag.FlagSet, *[]uint) {
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	return fs, fs.UintSlice("nums", nil, "")
}

func TestUintSliceBasePrefixes(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []uint
		str  string
	}{
		{"hex", []string{"--nums=0xff"}, []uint{255}, "[255]"},
		{"uppercase hex", []string{"--nums=0XFF"}, []uint{255}, "[255]"},
		{"octal", []string{"--nums=0o17"}, []uint{15}, "[15]"},
		{"binary", []string{"--nums=0b101"}, []uint{5}, "[5]"},
		{"mixed prefixes", []string{"--nums=0x10,0o17,0b101"}, []uint{16, 15, 5}, "[16,15,5]"},
		{"prefixed and decimal", []string{"--nums=10,0x10"}, []uint{10, 16}, "[10,16]"},
		{"decimal", []string{"--nums=1,2,3"}, []uint{1, 2, 3}, "[1,2,3]"},
		{"zero", []string{"--nums=0,0x0"}, []uint{0, 0}, "[0,0]"},
		{"repeated flag", []string{"--nums=0x1,2", "--nums=0b11"}, []uint{1, 2, 3}, "[1,2,3]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs, nums := newFlagSet()
			if err := fs.Parse(tt.args); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(*nums, tt.want) {
				t.Errorf("got %v, want %v", *nums, tt.want)
			}
			if got := fs.Lookup("nums").Value.String(); got != tt.str {
				t.Errorf("String() = %q, want %q", got, tt.str)
			}
			got, err := fs.GetUintSlice("nums")
			if err != nil {
				t.Fatalf("GetUintSlice: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetUintSlice = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUintSliceInvalid(t *testing.T) {
	for _, val := range []string{"", "0x", "0xzz", "0o8", "0b2", "ff", "-1", "-0x1", "1,,2", "1,0xg", "0x1ffffffffffffffff"} {
		t.Run(val, func(t *testing.T) {
			fs, nums := newFlagSet()
			if err := fs.Set("nums", val); err == nil {
				t.Fatalf("expected an error for %q, got %v", val, *nums)
			}
			if len(*nums) != 0 {
				t.Errorf("value changed by failed Set: %v", *nums)
			}
		})
	}
}

// Base detection must agree with the scalar Uint flag, including for the
// legacy leading-zero octal form.
func TestUintSliceMatchesUint(t *testing.T) {
	for _, val := range []string{"42", "0x2a", "0o52", "052", "0b101010", "08"} {
		t.Run(val, func(t *testing.T) {
			fs, nums := newFlagSet()
			num := fs.Uint("num", 0, "")
			scalarErr := fs.Set("num", val)
			sliceErr := fs.Set("nums", val)
			if (scalarErr == nil) != (sliceErr == nil) {
				t.Fatalf("Uint error = %v, UintSlice error = %v", scalarErr, sliceErr)
			}
			if scalarErr == nil && !reflect.DeepEqual(*nums, []uint{*num}) {
				t.Errorf("UintSlice = %v, Uint = %d", *nums, *num)
			}
		})
	}
}

func TestUintSliceValueBasePrefixes(t *testing.T) {
	fs, nums := newFlagSet()
	sv, ok := fs.Lookup("nums").Value.(pflag.SliceValue)
	if !ok {
		t.Fatal("UintSlice value does not implement SliceValue")
	}
	if err := sv.Replace([]string{"0xff", "7"}); err != nil {
		t.Fatalf("Replace: %v", err)
	}
	if err := sv.Append("0b101"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if want := []uint{255, 7, 5}; !reflect.DeepEqual(*nums, want) {
		t.Errorf("got %v, want %v", *nums, want)
	}
	if got, want := sv.GetSlice(), []string{"255", "7", "5"}; !reflect.DeepEqual(got, want) {
		t.Errorf("GetSlice = %v, want %v", got, want)
	}
}

// rawUintSlice reports its text verbatim, so that GetUintSlice hands prefixed
// input to the uintSliceConv helper.
type rawUintSlice string

func (r *rawUintSlice) String() string     { return string(*r) }
func (r *rawUintSlice) Set(s string) error { *r = rawUintSlice(s); return nil }
func (r *rawUintSlice) Type() string       { return "uintSlice" }

func TestUintSliceConvBasePrefixes(t *testing.T) {
	raw := rawUintSlice("[0x10,0o17,0b101,9]")
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.Var(&raw, "raw", "")

	got, err := fs.GetUintSlice("raw")
	if err != nil {
		t.Fatalf("GetUintSlice: %v", err)
	}
	if want := []uint{16, 15, 5, 9}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	raw = "[0xzz]"
	if _, err := fs.GetUintSlice("raw"); err == nil {
		t.Error("expected an error for invalid hex")
	}
}
