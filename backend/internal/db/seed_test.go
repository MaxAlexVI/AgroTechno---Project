package db

import (
	"strings"
	"testing"
)

func TestUserSeedSkipReason(t *testing.T) {
	if got := userSeedSkipReason("a", "b"); got != "" {
		t.Fatalf("both set: %q", got)
	}
	both := userSeedSkipReason("  ", "")
	if !strings.Contains(both, "SEED_MANAGER_PASSWORD") || !strings.Contains(both, "SEED_WORKER_PASSWORD") {
		t.Fatalf("both missing: %q", both)
	}
	manager := userSeedSkipReason("", "secret")
	if !strings.Contains(manager, "SEED_MANAGER_PASSWORD") || strings.Contains(manager, "SEED_WORKER_PASSWORD") {
		t.Fatalf("manager missing: %q", manager)
	}
	worker := userSeedSkipReason("secret", " ")
	if !strings.Contains(worker, "SEED_WORKER_PASSWORD") || strings.Contains(worker, "SEED_MANAGER_PASSWORD") {
		t.Fatalf("worker missing: %q", worker)
	}
}
