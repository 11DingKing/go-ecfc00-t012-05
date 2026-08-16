package app

import (
	"errors"
	"testing"
	"time"

	"patrol-platform/internal/domain"
)

// TestReportAlertBatchReportsUnacceptableRecord covers offline replay when one
// record in the pushed batch cannot be accepted. The terminal clears its local
// queue on a successful reply, so a batch that did not go through in full has to
// come back as an error rather than as a success with fewer records.
func TestReportAlertBatchReportsUnacceptableRecord(t *testing.T) {
	h := newHarness()
	base := h.clock.t

	batch := []ReportAlertRequest{
		{ShiftID: "s1", OfficerID: "o1", Type: domain.AlertTypeFire,
			ReportedAt: base.Add(1 * time.Minute), IdempotencyKey: "batch-a", Offline: true},
		// This record carries no idempotency key, so it cannot be replayed safely.
		{ShiftID: "s1", OfficerID: "o1", Type: domain.AlertTypePoaching,
			ReportedAt: base.Add(2 * time.Minute), Offline: true},
		{ShiftID: "s1", OfficerID: "o1", Type: domain.AlertTypeOther,
			ReportedAt: base.Add(3 * time.Minute), IdempotencyKey: "batch-c", Offline: true},
	}

	results, err := h.alert.ReportAlertBatch(batch)
	if err == nil {
		t.Fatalf("a batch holding a record that cannot be accepted must return an error; got %d results and no error", len(results))
	}
	if !errors.Is(err, domain.ErrValidation) {
		t.Errorf("batch error = %v, want an error that unwraps to ErrValidation", err)
	}

	// A batch where every record is acceptable still succeeds in full and stays
	// ordered by the original device timestamps.
	good := []ReportAlertRequest{
		{ShiftID: "s2", OfficerID: "o1", Type: domain.AlertTypeOther,
			ReportedAt: base.Add(9 * time.Minute), IdempotencyKey: "good-late", Offline: true},
		{ShiftID: "s2", OfficerID: "o1", Type: domain.AlertTypeFire,
			ReportedAt: base.Add(5 * time.Minute), IdempotencyKey: "good-early", Offline: true},
	}
	res, err := h.alert.ReportAlertBatch(good)
	if err != nil {
		t.Fatalf("fully acceptable batch: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("fully acceptable batch returned %d records, want 2", len(res))
	}
	if res[0].IdempotencyKey != "good-early" || res[1].IdempotencyKey != "good-late" {
		t.Errorf("batch order = [%s %s], want [good-early good-late]",
			res[0].IdempotencyKey, res[1].IdempotencyKey)
	}
}
