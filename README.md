# dux_go

A Go port of [dux](https://codeberg.org/eugenelf/dux), a radix-tree HTTP router
originally written in Zig. The Go code keeps the Zig matching algorithm and
behavior, with language-appropriate changes.

## Features

- Static, parameter (`{id}`), and wildcard (`{*rest}`) routes
- Ambiguous static/dynamic siblings with backtracking
- Generic value type: `Router[T any]`
- Method-specific trees via `HttpRouter[T]`, with `http.Handler` support
- Route parameters available through `Match` or `ParamsFromContext`

## Install

```bash
go get github.com/eugenelf10/dux_go@v0.1.0
```

## Usage

```go
var r duxgo.Router[string]
_ = r.Insert("/users/{id}", "user")

v, params, ok := r.Match("/users/42")
fmt.Println(ok, v, params[0].Value())
```
See `ExampleRouter_Match` and `ExampleHttpRouter_ServeHTTP` for runnable examples.

## Benchmark

`Match` vs `httprouter.Lookup`, same 130 routes and paths, Go 1.27, Ryzen 5600X:

|           | µs/op | B/op | allocs/op |
|-----------|-------|------|-----------|
| dux_go    | ~11.6 | 8320 | 103 |
| httprouter | ~9.4 | 8320 | 103 |

This compares lookup only, not `ServeHTTP`. The Zig original is ~4 µs/op.

The gap is mostly a feature cost, not an algorithmic one. `dux_go` resolves
ambiguous static/dynamic siblings with backtracking on every lookup, even when
no ambiguous route exists; `httprouter` rejects such routes outright.

In experiments with that check removed, `dux_go` lands about 4% behind
`httprouter` - but ambiguous routes then match incorrectly. I kept correctness
over those last few percent and stopped micro-optimizing here.

## Scope

Faithful port of the core design. Intentionally omitted:
fuzzer, `nest` (pending a design change in Zig), and HTTP
features such as custom NotFound and panic handlers.

Dynamic-sibling backtracking uses a small inline buffer falling back on heap
allocation, and params are allocated lazily with a per-node upper bound,
so a child small-buffer optimization was not needed.

## Testing

```bash
go test ./...
cd bench && go test -bench .
```
