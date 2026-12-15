package repository

import (
	"strings"
	"testing"
)

func TestStatusSortIsWorkflowOrder(t *testing.T) {
	got := orderBy("status", false)
	notStarted := strings.Index(got, "WHEN 'not_started' THEN 1")
	inProgress := strings.Index(got, "WHEN 'in_progress' THEN 2")
	pending := strings.Index(got, "WHEN 'pending_approval' THEN 3")
	done := strings.Index(got, "WHEN 'done' THEN 4")
	cancelled := strings.Index(got, "WHEN 'cancelled' THEN 5")
	if notStarted < 0 || !(notStarted < inProgress && inProgress < pending && pending < done && done < cancelled) {
		t.Fatal(got)
	}
	if strings.Contains(got, "t.status ASC") || !strings.Contains(got, "t.id ASC") {
		t.Fatal(got)
	}
	desc := orderBy("status", true)
	if !strings.Contains(desc, "DESC") || !strings.Contains(desc, "t.id DESC") {
		t.Fatal(desc)
	}
	injected := orderBy("status; drop table tasks", false)
	if strings.Contains(injected, "drop") || !strings.HasPrefix(injected, "t.planned_end_date") {
		t.Fatal(injected)
	}
}
