package expiry

import (
	"context"
	"log"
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
				log.Printf("expiry: list failed: %v", err)
				continue
			}
			for _, id := range ids {
				if err := store.Delete(ctx, id); err != nil {
					log.Printf("expiry: delete %q: %v", id, err)
				}
			}
			if len(ids) > 0 {
				log.Printf("expiry: removed %d expired drop(s)", len(ids))
			}
		}
	}
}
