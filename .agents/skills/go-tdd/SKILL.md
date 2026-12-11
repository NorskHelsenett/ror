---
name: go-tdd
description: Test-driven workflow for Go with table-driven stdlib tests and hand-written fakes. Load whenever adding, changing, fixing, or refactoring behaviour, before writing production code.
---

# Test-driven Go

## Workflow (red, green, refactor)

1. **Red.** Add one test case describing one behaviour: inputs, fake state,
   expected result and error. Run it and see it fail for the expected reason,
   not a compile error or nil-pointer panic.
2. **Green.** Write the least production code that makes it pass.
3. **Refactor.** Clean up with all tests green. Run with `-race`.
4. Repeat per behaviour. A bug fix starts with a test that reproduces the bug.
5. **Prove the test bites.** If a test passed without you seeing it red (for
   example, written after the code), briefly break the code it guards and
   watch it fail. A test that can't fail is worse than none.

No production code without a test asking for it.

Iterate on one test: `go test -race ./internal/foo -run TestCharge/refund`.

## Test shape

- Stdlib `testing` only. Plain comparisons (`if got != want`), `errors.Is`
  and `errors.As` for errors, `cmp.Diff` from `go-cmp` only if the repo
  already uses it.
- Table-driven with `t.Run` subtests; `t.Parallel()` where tests share no state.
- Use `t.Helper()`, `t.TempDir()`, `t.Cleanup()`, and `t.Context()`.
- Test behaviour through the exported API. Don't test private helpers
  directly, or constants, getters, or language features.
- One table case per return branch of the code under test.

```go
func TestInvoicerCharge(t *testing.T) {
    t.Parallel()

    tests := []struct {
        name      string
        chargeErr error
        wantErr   error
        wantCalls int
    }{
        {name: "charged", wantCalls: 1},
        {name: "declined", chargeErr: payment.ErrDeclined, wantErr: ErrPaymentDeclined, wantCalls: 1},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()
            gw := &fakeGateway{chargeErr: tt.chargeErr}
            inv := &Invoicer{Payments: gw}

            _, err := inv.Charge(t.Context(), "acme", Money{Cents: 100})

            if !errors.Is(err, tt.wantErr) {
                t.Errorf("err = %v, want %v", err, tt.wantErr)
            }
            if gw.chargeCalls != tt.wantCalls {
                t.Errorf("charge calls = %d, want %d", gw.chargeCalls, tt.wantCalls)
            }
        })
    }
}
```

## Hand-written fakes

- Implement the consumer's interface in the `_test.go` file next to the tests.
- One field per return value, counters for calls that matter. Assert outcomes
  and counts, not call order.
- Fakes shared by concurrent tests guard their state with a `sync.Mutex`.
- Inject time and randomness as function values so tests are deterministic.

```go
type fakeGateway struct {
    receipt   Receipt
    chargeErr error

    chargeCalls int
}

func (f *fakeGateway) Charge(_ context.Context, _ string, _ Money) (Receipt, error) {
    f.chargeCalls++
    return f.receipt, f.chargeErr
}
```

## Beyond unit tests

Use in-process real dependencies where they are cheap:
`httptest.Server`, `bufconn` for gRPC, `t.TempDir()` for files, and a
containerised database only in clearly separated integration tests.
