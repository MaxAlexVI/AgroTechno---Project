package service

import (
	"context"
	"log/slog"
	"time"
)

type expiredSessions interface {
	DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error)
}

// StartSessionCleanup раз в час удаляет сессии с истёкшим сроком.
func StartSessionCleanup(ctx context.Context, store expiredSessions, log *slog.Logger) {
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := store.DeleteExpiredSessions(context.Background(), time.Now())
				if err != nil {
					log.Error("не удалось удалить просроченные сессии", "error", err)
					continue
				}
				if n > 0 {
					log.Info("удалены просроченные сессии", "count", n)
				}
			}
		}
	}()
}
