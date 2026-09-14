package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
)

const defaultMax = int64(1_000_000_000)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	limit, err := maxFromEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	fs := flag.NewFlagSet("gcdlcm", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOut := fs.Bool("json", false, "print a JSON object")
	gcdOnly := fs.Bool("gcd", false, "print only the GCD")
	lcmOnly := fs.Bool("lcm", false, "print only the LCM")
	maxValue := fs.Int64("max", limit, "largest accepted input magnitude")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: gcdlcm [flags] <int> [int...]")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *maxValue <= 0 {
		fmt.Fprintln(stderr, "-max must be positive")
		return 2
	}
	if *gcdOnly && *lcmOnly {
		fmt.Fprintln(stderr, "pick either -gcd or -lcm, not both")
		return 2
	}
	if *jsonOut && (*gcdOnly || *lcmOnly) {
		fmt.Fprintln(stderr, "-json cannot be combined with -gcd or -lcm")
		return 2
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return 2
	}

	values := make([]int64, 0, fs.NArg())
	for _, raw := range fs.Args() {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			fmt.Fprintf(stderr, "invalid integer %q\n", raw)
			return 2
		}
		if value > *maxValue || value < -*maxValue {
			fmt.Fprintf(stderr, "value %d is outside max %d\n", value, *maxValue)
			return 2
		}
		values = append(values, value)
	}

	gcd, lcm, err := Compute(values)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	switch {
	case *jsonOut:
		fmt.Fprintf(stdout, "{\"gcd\":%d,\"lcm\":%d}\n", gcd, lcm)
	case *gcdOnly:
		fmt.Fprintln(stdout, gcd)
	case *lcmOnly:
		fmt.Fprintln(stdout, lcm)
	default:
		fmt.Fprintf(stdout, "gcd=%d\nlcm=%d\n", gcd, lcm)
	}
	return 0
}

func maxFromEnv() (int64, error) {
	raw := os.Getenv("GCDLCM_MAX")
	if raw == "" {
		return defaultMax, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("GCDLCM_MAX must be a positive integer")
	}
	return value, nil
}
