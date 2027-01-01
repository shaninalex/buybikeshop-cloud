package bootstrap

import (
	"context"
	"sync"
	"time"

	"buybikeshop/applications/order/app/modules/order/contract"
	"buybikeshop/pkg/appcore"
)

type job struct {
	name     string
	interval time.Duration
	run      func(ctx context.Context, a *appcore.App) (int, error)
}

var jobs = []job{
	{"cancel expired orders", time.Minute, contract.ExecCancelExpiredOrders},
	{"reconcile payments", 5 * time.Minute, contract.ExecReconcilePayments},
}

// startJobs also starts the outbox relay. It returns a function that stops everything
// and waits for it.
func (i *Instance) startJobs(ctx context.Context) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	for _, j := range jobs {
		wg.Go(func() { i.runJob(ctx, j) })
	}
	wg.Go(func() { i.relay.Run(ctx) })
	return func() {
		cancel()
		wg.Wait()
	}
}

func (i *Instance) runJob(ctx context.Context, j job) {
	ticker := time.NewTicker(j.interval)
	defer ticker.Stop()

	for {
		n, err := j.run(ctx, i.Core)
		if n > 0 {
			i.Log.InfoContext(ctx, "job made changes", "job", j.name, "count", n)
		}
		if err != nil && ctx.Err() == nil {
			i.Log.ErrorContext(ctx, "job failed", "job", j.name, "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
