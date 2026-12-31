package bootstrap

import (
	"context"
	"time"

	"buybikeshop/applications/order/app/modules/order/contract"
)

const cancelExpiredInterval = time.Minute

func (i *Instance) cancelExpiredOrders(ctx context.Context) {
	ticker := time.NewTicker(cancelExpiredInterval)
	defer ticker.Stop()

	for {
		n, err := contract.ExecCancelExpiredOrders(ctx, i.Core)
		if n > 0 {
			i.Log.InfoContext(ctx, "expired orders cancelled", "count", n)
		}
		if err != nil && ctx.Err() == nil {
			i.Log.ErrorContext(ctx, "cancel expired orders failed", "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
