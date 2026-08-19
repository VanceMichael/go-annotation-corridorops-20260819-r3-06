package application

import (
	"context"
	"testing"
	"time"

	"corridorops/internal/domain/outbox"
	"corridorops/internal/policy"
	"corridorops/internal/store"
)

func TestDecisionPersistenceIsAtomic(t *testing.T) {
	coordinator, database, _, now := newRuntimeCoordinator(t)
	existing := outbox.Job{ID: "job-000002", TenantID: "tenant-a", Topic: "existing", ObjectID: "existing", Payload: "{}", AvailableAt: now, Status: outbox.StatusPending, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.NewJobRepository(database).Create(context.Background(), existing); err != nil {
		t.Fatal(err)
	}
	request := DecisionRequest{Rule: "InspectionWindowIsSafe", Actor: "planner", RequestID: "request-atomic-decision", Context: policy.Context{TenantID: "tenant-a", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), Confidence: 90, GasPPM: 10, WaterLevelCM: 100}}
	if _, err := coordinator.Evaluate(context.Background(), request); err == nil {
		t.Fatal("expected outbox collision")
	}
	overview, _ := coordinator.Overview(context.Background(), "tenant-a")
	if overview["audit_events"] != 0 || overview["outbox_jobs"] != 1 {
		t.Fatalf("partial decision escaped rollback: %+v", overview)
	}
}
