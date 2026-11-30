package leadership

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	coordinationv1 "k8s.io/api/coordination/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	ktesting "k8s.io/client-go/testing"
)

func testConfig(identity string) Config {
	return Config{Namespace: "site", Name: "acl", Identity: identity,
		LeaseDuration: 2 * time.Second, RenewDeadline: time.Second, RetryPeriod: 100 * time.Millisecond}
}

func receive(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for Lease lifecycle")
	}
}

func TestLeaseFailoverAndDrain(t *testing.T) {
	client := fake.NewClientset()
	var denyFirst atomic.Bool
	client.PrependReactor("update", "leases", func(action ktesting.Action) (bool, runtime.Object, error) {
		lease := action.(ktesting.UpdateAction).GetObject().(*coordinationv1.Lease)
		if denyFirst.Load() && *lease.Spec.HolderIdentity == "first" {
			return true, nil, errors.New("injected renewal failure")
		}
		return false, nil, nil
	})
	first, err := New(client.CoordinationV1(), testConfig("first"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := New(client.CoordinationV1(), testConfig("second"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	firstStarted, firstCanceled, releaseFirst, firstDone := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() {
		defer close(firstDone)
		first.Run(ctx, func(ctx context.Context) {
			close(firstStarted)
			<-ctx.Done()
			close(firstCanceled)
			<-releaseFirst
		})
	}()
	receive(t, firstStarted)
	secondStarted, secondDone := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(secondDone)
		second.Run(ctx, func(ctx context.Context) {
			close(secondStarted)
			<-ctx.Done()
		})
	}()
	select {
	case <-secondStarted:
		t.Fatal("second contender started while the first held the Lease")
	case <-time.After(100 * time.Millisecond):
	}
	denyFirst.Store(true)
	receive(t, firstCanceled)
	receive(t, secondStarted)
	cancel()
	receive(t, secondDone)
	select {
	case <-firstDone:
		t.Fatal("Run returned before leader work drained")
	default:
	}
	close(releaseFirst)
	receive(t, firstDone)
}

func TestLeaseReacquiresWithoutOverlappingWork(t *testing.T) {
	client := fake.NewClientset()
	var deny atomic.Bool
	client.PrependReactor("update", "leases", func(ktesting.Action) (bool, runtime.Object, error) {
		if deny.Load() {
			return true, nil, errors.New("injected renewal failure")
		}
		return false, nil, nil
	})
	lease, err := New(client.CoordinationV1(), testConfig("only"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started, stopped, done := make(chan struct{}, 2), make(chan struct{}, 2), make(chan struct{})
	var active atomic.Int32
	go func() {
		defer close(done)
		lease.Run(ctx, func(ctx context.Context) {
			if active.Add(1) != 1 {
				t.Error("overlapping leader work")
			}
			started <- struct{}{}
			<-ctx.Done()
			active.Add(-1)
			stopped <- struct{}{}
		})
	}()
	receive(t, started)
	deny.Store(true)
	receive(t, stopped)
	deny.Store(false)
	receive(t, started)
	cancel()
	receive(t, done)
}

func TestLeaseValidationAndCanceledContext(t *testing.T) {
	clientset := fake.NewClientset()
	client := clientset.CoordinationV1()
	for _, cfg := range []Config{
		{}, {Namespace: "invalid namespace", Name: "acl", Identity: "pod"},
		{Namespace: "site", Name: "acl", Identity: "pod", LeaseDuration: time.Second, RenewDeadline: time.Second},
	} {
		if _, err := New(client, cfg); err == nil {
			t.Fatalf("accepted invalid config: %+v", cfg)
		}

	}
	if _, err := New(nil, testConfig("pod")); err == nil {
		t.Fatal("accepted nil client")
	}
	lease, err := New(client, testConfig("pod"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	lease.Run(ctx, func(context.Context) { t.Error("work ran with canceled context") })
	if len(clientset.Actions()) != 0 {
		t.Fatal("canceled election contacted Kubernetes")
	}
}

func TestLeaseDurationRequiresWholeSeconds(t *testing.T) {
	for _, tt := range []struct {
		name          string
		duration      time.Duration
		renewDeadline time.Duration
		valid         bool
	}{
		{"one second", time.Second, 500 * time.Millisecond, true},
		{"two seconds", 2 * time.Second, time.Second, true},
		{"truncated below renewal deadline", 1500 * time.Millisecond, 1400 * time.Millisecond, false},
		{"fractional even with safe deadline", 2500 * time.Millisecond, time.Second, false},
		{"just above a second", time.Second + time.Nanosecond, 500 * time.Millisecond, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig("pod")
			cfg.LeaseDuration = tt.duration
			cfg.RenewDeadline = tt.renewDeadline
			if err := cfg.Validate(); (err == nil) != tt.valid {
				t.Fatalf("Validate() = %v; valid = %t", err, tt.valid)
			}
		})
	}
}

func TestLeasesAreIndependentPerSite(t *testing.T) {
	client := fake.NewClientset()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started, done := make(chan struct{}, 2), make(chan struct{}, 2)
	for _, namespace := range []string{"site-a", "site-b"} {
		cfg := testConfig(namespace)
		cfg.Namespace = namespace
		lease, err := New(client.CoordinationV1(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			defer func() { done <- struct{}{} }()
			lease.Run(ctx, func(ctx context.Context) {
				started <- struct{}{}
				<-ctx.Done()
			})
		}()
	}
	receive(t, started)
	receive(t, started)
	cancel()
	receive(t, done)
	receive(t, done)
}
