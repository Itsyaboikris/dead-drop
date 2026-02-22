package expiry

import (
	"context"
	"log/slog"
	"time"

	"github.com/itsyaboikris/DeadDrop/storage"
)

// Run runs a loop that periodically deletes drops older than ttl.
// It runs until ctx is cancelled. interval is how often to run the cleanup.
func Run(ctx context.Context, store storage.Store, interval, ttl time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			before := time.Now().Add(-ttl)
			ids, err := store.ListExpired(ctx, before)
			if err != nil {
				slog.Warn("expiry list failed", "err", err)
				continue
			}
			for _, id := range ids {
				if err := store.Delete(ctx, id); err != nil {
					slog.Warn("expiry delete failed", "id", id, "err", err)
				}
			}
			if len(ids) > 0 {
				slog.Info("expiry removed drops", "count", len(ids))
			}
		}
	}
}
