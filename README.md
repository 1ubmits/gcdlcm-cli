# gcdlcm-cli

`gcdlcm` computes the greatest common divisor and least common multiple for a list of integers. It uses signed 64-bit math and reports overflow instead of returning a wrapped value.

## Quick start

```sh
go install github.com/1ubmits/gcdlcm-cli@latest
gcdlcm 12 18 24
```

Output:

```text
gcd=6
lcm=72
```

Pass one or more decimal integers. Negative values are accepted; the result is always non-negative.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-json` | `false` | Print a single JSON object. |
| `-gcd` | `false` | Print only the GCD. |
| `-lcm` | `false` | Print only the LCM. |
| `-max` | `1000000000` | Largest accepted input magnitude. |

`-gcd` and `-lcm` are mutually exclusive. `-json` cannot be combined with either single-output flag.

## Environment

| Variable | Description |
| --- | --- |
| `GCDLCM_MAX` | Default for `-max`; must be a positive integer. |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Computation completed. |
| `1` | LCM overflowed `int64`. |
| `2` | Usage, parse, or range error. |

## Examples

JSON output:

```sh
gcdlcm -json -4 6
```

```json
{"gcd":2,"lcm":12}
```

GCD only:

```sh
gcdlcm -gcd 21 14 7
```

```text
7
```

## Tests

```sh
go test ./...
```

The tests cover negative inputs, zero handling, overflow, JSON output, and the input range guard.
