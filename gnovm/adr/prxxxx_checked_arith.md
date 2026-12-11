# Checked integer arithmetic; wrapping via `math/wrap` types

## Context

Gno follows Go: sized integer arithmetic wraps silently, so `balance -= 10`
on a `uint64` holding 5 yields 18446744073709551611 instead of an error.
The only guard is opt-in (`math/overflow`), and few packages use it.

## Decision

1. On every sized integer type (`int`…`int64`, `uint`…`uint64`, `byte`),
   these panic with `runtime error: integer overflow`:
   `+ - *`, `+= -= *=`, `++ --`, unary `-`, and `MinIntN / -1` (`/` and `/=`).
   The checks live in `gnovm/pkg/gnolang/op_checked.go` and run before the
   result is written.
2. Shifts, bit operations and conversions are unchanged (they still cut).
3. A new stdlib package `math/wrap` declares `wrap.Int…wrap.Uint64`. An
   operation whose left operand has one of these types keeps Go's wrapping
   behaviour. The opt-in sits at the type declaration, not at each operator
   or in a block, and mixing it with a plain integer is already a type error.

Code that wraps on purpose (hashes, PRNGs, bignum carries, time arithmetic)
was rewritten to convert into a `wrap` type locally, e.g.
`uint32(wrap.Uint32(h)*5 + 0xe6546b64)`; unsigned negation became `^u + 1`;
wrap-then-compare overflow checks became `math/bits` carries.
Exported APIs are unchanged.

Touched: stdlibs (`math/bits`, `math`, `math/rand`, `internal/bytealg`,
`bytes`, `strings`, `strconv`, `fmt`, `time`, `crypto/chacha20`, tests in
`bufio`, `unicode`, `encoding/binary`), and examples (`demo/entropy`,
`murmur3`, `wyhaines/rand/*`, `thox/snowflake`, `onbloc/{uint256,int256}`,
a `cford32` test loop). Five `types/shift_d*` filetests now expect the
overflow panic: they multiply a shifted `uint64` constant past its range.

## Alternatives considered

- `unchecked { … }` block (Solidity): new syntax, and the meaning of `+`
  depends on every enclosing block.
- Wrapping operators `&+` (Swift): `a &+b` already parses in Go as `a & (+b)`.
- Functions `wrap.Add64(a, b)` (Rust): no VM change, but ~30 functions with
  no generics, and hash rounds become unreadable. Can be added later.
- Keep wrapping: every amount needs `math/overflow`.

## Consequences

- Changes the result of deployed code. This proof of concept checks always;
  the real rollout gates the check on the package's `gno` version.
- Not done here:
  - `gnovm/stdlibs/generated.go` must list `math/wrap` in its load order
    (needs `go generate`); until then the keeper and integration suites
    cannot load stdlibs that import it.
  - `math/overflow` wraps then compares, so it now panics where it returned
    `false`; its generator (`gen.go`, `template.go.tpl`) must be rewritten
    to compute in `wrap` types. `allowancesender` fails until then.
  - Conversions (`int64(x)` out of range) stay unchecked; a separate decision.
- Cost: one range test per checked operation; not yet measured.
