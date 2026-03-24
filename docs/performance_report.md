# Performance Report

## Benchmark setup

- Command: `go test ./internal/service -run ^$ -bench BenchmarkCreateCredit -benchmem -count=3`
- Date: 2026-03-24

## Benchmark results

Results:

```text
BenchmarkCreateCredit-6    178156  6874 ns/op  1280 B/op  19 allocs/op
BenchmarkCreateCredit-6    149726  7426 ns/op  1280 B/op  19 allocs/op
BenchmarkCreateCredit-6    181412  7301 ns/op  1280 B/op  19 allocs/op
```

Summary:

- Latency range: `6.87-7.43 us/op`
- Memory per op: `1280 B/op`
- Allocations per op: `19 allocs/op`

## Profiling setup

- CPU profile command:
  `go test ./internal/service -run ^$ -bench BenchmarkCreateCredit -cpuprofile profiles/cpu.out -benchmem`
- Memory profile command:
  `go test ./internal/service -run ^$ -bench BenchmarkCreateCredit -memprofile profiles/mem.out -benchmem`
- Analysis command:
  `go tool pprof -top profiles/cpu.out`
  `go tool pprof -top -alloc_space profiles/mem.out`

## pprof summary

CPU top highlights:

- `runtime.stdcall1`: `16.56%` flat
- `runtime.stdcall0`: `8.28%` flat
- `github.com/codefuentes/credit-service/internal/service.(*CreditService).CreateCredit`: `31.85%` cumulative

Memory allocation top highlights (`alloc_space`):

- `CreateCredit`: `157.51MB` flat (`62.31%`) / `216.52MB` cumulative (`85.65%`)
- `context.WithDeadlineCause`: `26MB` flat (`10.29%`)
- `fakeClientRepo.GetByID`: `25.50MB` flat (`10.09%`)

Main observations:

- Most benchmark cost is expected goroutine/channel/context orchestration inside `CreateCredit`.
- UUID generation and timer/context creation are visible contributors.
- Current path is fast enough for the scope, but allocation volume can be reduced with object reuse and avoiding per-request timeout objects when not needed.
