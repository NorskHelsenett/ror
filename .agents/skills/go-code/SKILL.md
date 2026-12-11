---
name: go-code
description: Everyday Go coding rules for style, errors, context, concurrency, logging, and dependencies. Load when writing or changing Go code.
---

# Go code

Write code a tired colleague can read and change at 3am. Simple, boring,
idiomatic Go beats clever Go. When two solutions work, pick the one with fewer
concepts, less indirection, and less magic. Solve today's problem; no
abstractions, options, or generics for hypothetical needs.

## Before finishing

Run these and fix the cause of any failure:

- `gofmt -s -w .` (or `goimports`)
- `go vet ./...`
- the repository's linter (usually `golangci-lint run`)
- `go test -race ./...`
- `go mod tidy` only when dependencies changed

Don't silence linters with `//nolint` unless the comment says why. Report what
you ran and the result.

## Style

- Small, focused functions. Early return; keep the happy path left-aligned.
  No deep nesting, no `else` after `return`.
- Prefer concrete types and plain structs.
- Comments explain why, not what. Every exported identifier has a doc comment
  starting with its name.
- No dead code, no commented-out code.
- TODOs use exactly `// TODO: <what and why>`.
- Make the smallest change that solves the task. Don't refactor or reformat
  code you aren't otherwise touching.
- Never edit generated files or `vendor/`; change the source and regenerate.

## Errors

- Return errors. Don't panic outside `main` or for anything but programmer
  errors that can't be recovered from.
- Wrap with what you were doing and on what:
  `fmt.Errorf("loading invoice %s: %w", id, err)`. Lowercase, no trailing
  punctuation, no "failed to" or "error" noise.
- Handle an error once: return it or log it, never both.
- Branch with `errors.Is` and `errors.As` (`errors.AsType` from Go 1.26).
  Never string-match `err.Error()` when a typed error or status code exists.
- Never drop an error silently. If discarding is intended, write `_ =` with a
  comment saying why.
- Think about who reads an error before showing it. `err.Error()` is fine in
  logs, CLI output, and internal tools. At trust boundaries (public API
  responses, end-user UI, persisted status) a wrapped error can leak
  credentials, internal hostnames, or upstream response bodies; return a fixed
  message there and log the details.

## Context and concurrency

- `ctx context.Context` is the first parameter, named `ctx`. Never store it in
  a struct. Every outbound call gets `ctx`, with a timeout where the callee can
  hang.
- No goroutine without a reason you can state. Each has an owner, a way to
  stop, and a way to report errors (`errgroup` is fine).
- The sender closes channels. Use a `sync.Mutex` before reaching for clever
  lock-free designs.
- Never `time.Sleep` to wait for something; use a timer with `select` on
  `ctx.Done()`, or let the caller retry.

## Logging

- `log/slog` with key/value attributes. Inject `*slog.Logger`, or take it from
  `ctx` where the framework provides it. Don't call `slog.Default()` or
  package-level loggers from library code.
- If logs are exported through OpenTelemetry, install the bridge handler
  (`otelslog`) in `main`; the rest of the code still uses `*slog.Logger`.
- Log where the error is handled, not at every layer.
- Messages start with a capital letter, have no trailing period, use past tense
  for failures (`"Could not send email"`), and name the object.

## Telemetry (OpenTelemetry)

OpenTelemetry keeps its providers in globals by design. That is the accepted
exception to "no globals":

- Configure providers once in `main` (`otel.SetTracerProvider`,
  `otel.SetMeterProvider`, `otel.SetTextMapPropagator`) and shut them down on
  exit so buffered data is flushed.
- Code gets tracers and meters by instrumentation name:
  `otel.Tracer("example.com/billing")`, `otel.Meter("example.com/billing")`.
- Create instruments (counters, histograms) once, in a constructor or
  package-level `var`, not on every call.
- Propagate spans through `ctx`; never store a span in a struct.
- Tests don't depend on global provider state. The default no-op providers are
  fine; when a test asserts on telemetry, inject a provider (for example a
  meter provider with a `ManualReader`) into the code under test.
- Keep attribute values low-cardinality: no user IDs, request IDs, or raw
  errors as metric attributes.

## Dependencies

- Standard library first: `log/slog`, `encoding/json`, `errors`, `context`,
  `testing`, `slices`, `maps`, `cmp`, `sync`, `net/http`, `time`.
- A little copying is better than a little dependency. Don't add a third-party
  module without asking; say what it replaces and why the standard library
  falls short.
- No assertion or mocking frameworks, no DI containers, no config frameworks
  like Viper. Parse config once in `main` (e.g. `LoadConfig(os.LookupEnv)`).
