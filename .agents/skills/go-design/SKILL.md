---
name: go-design
description: Rules and self-review checklist for designing Go types, interfaces, packages, constructors, and function signatures. Load before writing or proposing any new or changed Go API, including sketches and examples in chat.
---

# Go design

Idiomatic Go, not Java or .NET translated into Go. This skill turns Effective Go,
Go Code Review Comments, the Google Go Style Guide, and the Go Proverbs into
rules you can check.

## Before designing anything

1. Read the repository's architecture docs and `AGENTS.md`.
2. Search for existing types, interfaces, and errors before inventing names.
   Extend the existing vocabulary; don't add parallel types.
3. Name the consumer. If no code calls it yet, don't design it.

## Interfaces

- Declared by the **consumer**, in the package that calls the methods. Never
  in the package that implements them.
- Contain only methods the consumer calls today. 1–5 methods; add a method when
  a caller needs it, not before.
- No interface without a consumer that needs a second implementation (a test
  fake counts). Don't create an interface "for mocking later".
- Implementers return concrete types: `func NewClient(cfg Config) *Client`,
  never `func NewClient(cfg Config) Storer`.
- Signatures use the consumer's domain types. Wire types (protobuf, SDK, HTTP
  DTOs, third-party structs) don't cross the boundary; adapters translate.
- Name by role (`Store`, `Notifier`, single-method `-er` names like `Reader`).
  No `I` prefix, no `Interface`, `Impl`, or `Abstract`.

## Construction and dependencies

- No factories. Build long-lived dependencies once in `main` (the composition
  root). Values that change per call (credentials, tenant, target) are
  **method arguments**, not state captured by a per-call client.
- Inject through struct literals or a constructor that takes everything it
  needs. No globals (OpenTelemetry providers are the exception; see `go-code`),
  `init()` side effects, service locators, DI containers, or
  functional options for a handful of settings.
- No hidden inputs in logic: no `os.Getenv`, `time.Now`, `rand`, or default
  clients. Read config once in `main`; inject time and randomness behind a
  function value or tiny interface when tests need determinism.
- Dependencies point inward: adapters import the domain package, never the
  reverse.
- `cmd/` contains wiring only: parse config, build dependencies, start.

## Names

- Banned in type and package names: `Factory`, `Manager`, `Service`, `Helper`,
  `Util`, `Utils`, `Common`, `Base`, `Impl`, `Wrapper`, and `Handler` outside
  HTTP.
- Package names: short, lowercase, singular, no underscores.
- No stutter: `store.Client`, not `store.StoreClient`.
- No `Get` prefix on getters: `Owner()`, not `GetOwner()`.
- Initialisms keep their case: `UserID`, `APIURL`, `HTTPClient`.
- Short names in small scopes, descriptive names for exported and
  package-level identifiers.

## Types and signatures

- Plain structs with only the fields the consumer reads. Make the zero value
  useful, or obviously "unknown": enums start with `XxxUnknown` at `0`.
- `ctx context.Context` first; never stored in a struct.
- Return `(T, error)`. No out-parameters, no `(T, bool, error)` when a typed
  state or error says it better.
- No boolean parameters that switch behaviour (`Reset(ctx, true, false)`). Use
  separate methods or a small named-field struct.
- Add sentinel errors or error types only when a caller must branch on them.
- No generics unless they remove real duplication across types today.
- No goroutines or channels in an API unless you can state who owns, stops,
  and collects errors from them.

## Worked example

Wrong: provider-owned abstraction, factory, wide interface.

```go
// package payment
type ClientFactory interface {
    ForTenant(ctx context.Context, tenant string) (PaymentService, error)
}
type PaymentService interface { /* 12 methods mirroring the vendor SDK */ }
```

Right: the consumer declares what it calls, in its own types, with per-call
values as arguments; the adapter returns a concrete type.

```go
// package billing (consumer)
type PaymentGateway interface {
    Charge(ctx context.Context, tenant string, amount Money) (Receipt, error)
    Refund(ctx context.Context, tenant string, receiptID string) error
}

// package payment (adapter)
func NewClient(cfg Config) *Client
func (c *Client) Charge(ctx context.Context, tenant string, amount billing.Money) (billing.Receipt, error)

// cmd/server/main.go
svc := &billing.Invoicer{Payments: payment.NewClient(cfg.Payment)}
```

## Self-review before presenting code or a sketch

Answer every question; if one fails, redesign first.

- [ ] Which package calls this interface? Is it declared there?
- [ ] Does every method have a caller today?
- [ ] Do constructors return concrete types?
- [ ] Do wire or SDK types leak into the consumer's package?
- [ ] Any banned name, stutter, or `Get` prefix?
- [ ] Any hidden input (`os.Getenv`, `time.Now`, global)?
- [ ] Any per-call value captured as state?
- [ ] Did I reuse existing types instead of inventing parallel ones?
- [ ] Is there a simpler version with fewer types or less indirection?
