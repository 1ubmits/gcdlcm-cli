package main

import (
	"bytes"
	"errors"
	"math"
	"strings"
	"testing"
)

func TestGCDTable(t *testing.T) {
	tests := []struct {
		name string
		a    int64
		b    int64
		want int64
	}{
		{"positive", 12, 18, 6},
		{"negative", -12, 18, 6},
		{"both negative", -12, -18, 6},
		{"zero and value", 0, 9, 9},
		{"zeros", 0, 0, 0},
		{"coprime", 14, 25, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := GCD(tc.a, tc.b); got != tc.want {
				t.Fatalf("GCD(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestLCMTable(t *testing.T) {
	tests := []struct {
		name    string
		a       int64
		b       int64
		want    int64
		wantErr error
	}{
		{"positive", 12, 18, 36, nil},
		{"negative", -4, 6, 12, nil},
		{"zero", 0, 5, 0, nil},
		{"coprime", 7, 13, 91, nil},
		{"overflow", math.MaxInt64, 2, 0, ErrOverflow},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := LCM(tc.a, tc.b)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("LCM(%d, %d) error = %v, want %v", tc.a, tc.b, err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("LCM(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestComputeTable(t *testing.T) {
	tests := []struct {
		name    string
		values  []int64
		wantGCD int64
		wantLCM int64
		wantErr error
	}{
		{"three values", []int64{12, 18, 24}, 6, 72, nil},
		{"negative values", []int64{-12, 18, 24}, 6, 72, nil},
		{"zero in list", []int64{0, 5, 10}, 5, 0, nil},
		{"empty", nil, 0, 0, ErrNoValues},
		{"overflow", []int64{math.MaxInt64, 2}, 0, 0, ErrOverflow},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gcd, lcm, err := Compute(tc.values)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Compute(%v) error = %v, want %v", tc.values, err, tc.wantErr)
			}
			if gcd != tc.wantGCD || lcm != tc.wantLCM {
				t.Fatalf("Compute(%v) = (%d, %d), want (%d, %d)", tc.values, gcd, lcm, tc.wantGCD, tc.wantLCM)
			}
		})
	}
}

func TestRunTable(t *testing.T) {
	t.Setenv("GCDLCM_MAX", "")
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantOutput string
		wantError  string
	}{
		{"default", []string{"12", "18", "24"}, 0, "gcd=6\nlcm=72\n", ""},
		{"json", []string{"-json", "12", "18"}, 0, "{\"gcd\":6,\"lcm\":36}\n", ""},
		{"gcd only", []string{"-gcd", "12", "18"}, 0, "6\n", ""},
		{"lcm only", []string{"-lcm", "4", "6"}, 0, "12\n", ""},
		{"no args", nil, 2, "", "usage: gcdlcm"},
		{"bad integer", []string{"12", "x"}, 2, "", "invalid integer"},
		{"both single flags", []string{"-gcd", "-lcm", "12", "18"}, 2, "", "pick either"},
		{"json and single flag", []string{"-json", "-gcd", "12", "18"}, 2, "", "-json cannot"},
		{"max guard", []string{"-max", "10", "11"}, 2, "", "outside max"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, &stdout, &stderr)
			if code != tc.wantCode {
				t.Fatalf("code = %d, want %d", code, tc.wantCode)
			}
			if stdout.String() != tc.wantOutput {
				t.Fatalf("stdout = %q, want %q", stdout.String(), tc.wantOutput)
			}
			if tc.wantError != "" && !strings.Contains(stderr.String(), tc.wantError) {
				t.Fatalf("stderr = %q, want substring %q", stderr.String(), tc.wantError)
			}
		})
	}
}

func TestRunMaxFromEnv(t *testing.T) {
	t.Setenv("GCDLCM_MAX", "5")
	var stdout, stderr bytes.Buffer
	code := run([]string{"6"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "outside max 5") {
		t.Fatalf("stderr = %q, want range error", stderr.String())
	}
}
