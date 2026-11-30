// Package leadership runs cancellable work under a Kubernetes Lease.
package leadership

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/NorskHelsenett/ror/pkg/rlog"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	coordination "k8s.io/client-go/kubernetes/typed/coordination/v1"
	"k8s.io/client-go/tools/leaderelection"
	"k8s.io/client-go/tools/leaderelection/resourcelock"
)

// Config identifies an election and its contender. All contenders must use
// the same timings and a distinct identity. LeaseDuration must be a whole
// number of seconds.
type Config struct {
	Namespace     string
	Name          string
	Identity      string
	LeaseDuration time.Duration
	RenewDeadline time.Duration
	RetryPeriod   time.Duration
}

// Lease coordinates work, not hard fencing. The work's storage operations must
// remain safe when an old leader briefly overlaps a new one.
type Lease struct {
	client coordination.LeasesGetter
	config Config
}

func New(client coordination.LeasesGetter, cfg Config) (*Lease, error) {
	if client == nil {
		return nil, errors.New("Lease election requires a Kubernetes client")
	}
	lease := &Lease{client: client, config: cfg}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return lease, nil
}

func (c Config) Validate() error {
	if c.LeaseDuration < time.Second {
		return errors.New("Lease duration must be at least one second")
	}
	if c.LeaseDuration%time.Second != 0 {
		return errors.New("Lease duration must be a whole number of seconds")
	}
	if len(validation.IsDNS1123Label(c.Namespace)) != 0 ||
		len(validation.IsDNS1123Subdomain(c.Name)) != 0 || c.Identity == "" || c.Identity != strings.TrimSpace(c.Identity) {
		return errors.New("Lease election requires a valid namespace, name and nonempty identity")
	}
	l := &Lease{config: c}
	if _, err := leaderelection.NewLeaderElector(l.electionConfig(func(context.Context) {}, func() {})); err != nil {
		return fmt.Errorf("invalid Lease election configuration: %w", err)
	}
	return nil
}

func (l *Lease) electionConfig(start func(context.Context), stop func()) leaderelection.LeaderElectionConfig {
	return leaderelection.LeaderElectionConfig{
		Lock: &resourcelock.LeaseLock{
			LeaseMeta: metav1.ObjectMeta{Namespace: l.config.Namespace, Name: l.config.Name},
			Client:    l.client, LockConfig: resourcelock.ResourceLockConfig{Identity: l.config.Identity},
		},
		LeaseDuration: l.config.LeaseDuration, RenewDeadline: l.config.RenewDeadline,
		RetryPeriod: l.config.RetryPeriod, Name: l.config.Name,
		// Expiration avoids releasing the Lease before canceled work has drained.
		ReleaseOnCancel: false,
		Callbacks:       leaderelection.LeaderCallbacks{OnStartedLeading: start, OnStoppedLeading: stop},
	}
}

// Run retries election until canceled. Work must block until its context is
// canceled, honor cancellation, and support being invoked again after reacquisition.
// Run waits for active work before returning or starting another election.
func (l *Lease) Run(ctx context.Context, work func(context.Context)) {
	for ctx.Err() == nil {
		roundCtx, cancel := context.WithCancel(ctx)
		var active sync.Mutex
		cfg := l.electionConfig(func(leaderCtx context.Context) {
			// Upstream starts this callback asynchronously; it may be scheduled
			// after the election has already stopped.
			active.Lock()
			defer active.Unlock()
			if roundCtx.Err() != nil || leaderCtx.Err() != nil {
				return
			}
			rlog.Infoc(leaderCtx, "Lease leadership acquired", rlog.String("lease", l.config.Name))
			work(leaderCtx)
			rlog.Infoc(ctx, "Lease leader work stopped", rlog.String("lease", l.config.Name))
		}, func() {})
		elector, err := leaderelection.NewLeaderElector(cfg)
		if err != nil {
			cancel()
			rlog.Errorc(ctx, "Lease election configuration failed", err)
			return
		}
		elector.Run(roundCtx)
		cancel()
		active.Lock()
		//lint:ignore SA2001 Wait for canceled leader work to drain before retrying.
		active.Unlock()
		if ctx.Err() == nil {
			rlog.Warnc(ctx, "Lease leadership lost; retrying election", rlog.String("lease", l.config.Name))
		}
	}
}
