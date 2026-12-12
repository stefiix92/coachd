package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestActivityRatingUpsert(t *testing.T) {
	db, ctx := openTest(t), context.Background()
	if err := db.UpsertActivity(ctx, mkAct(7, "2026-12-11", SportRunning, 8040), []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	first := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	later := first.Add(time.Hour)
	got, err := db.UpsertActivityRating(ctx, ActivityRating{
		ActivityID: 7, Score: 8.4, Label: "Held the window", Feedback: "All four kilometres.",
		CreatedBy: "agent:private:claude", CreatedAt: first, UpdatedAt: first,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Score != 8.4 || got.Label != "Held the window" || got.Feedback != "All four kilometres." || !got.CreatedAt.Equal(first) || !got.UpdatedAt.Equal(first) {
		t.Fatalf("stored %+v", got)
	}
	// A perceived rating on the activity is a different column and stays put.
	if _, err := db.sql.ExecContext(ctx, `UPDATE activities SET perceived_feel=80, perceived_rpe=4 WHERE id=7`); err != nil {
		t.Fatal(err)
	}
	got, err = db.UpsertActivityRating(ctx, ActivityRating{
		ActivityID: 7, Score: 7, Label: "Easy enough", Feedback: "Nothing to change.",
		CreatedBy: "agent:private:other", CreatedAt: later, UpdatedAt: later,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Score != 7 || got.Label != "Easy enough" || got.CreatedBy != "agent:private:other" || !got.CreatedAt.Equal(first) || !got.UpdatedAt.Equal(later) {
		t.Fatalf("replaced %+v, want created_at kept", got)
	}
	a, err := db.GetActivity(ctx, 7)
	if err != nil || a.Perceived.FeelPct == nil || *a.Perceived.FeelPct != 80 || a.Perceived.RPE == nil || *a.Perceived.RPE != 4 {
		t.Fatalf("perceived changed: %+v %v", a.Perceived, err)
	}
	m, err := db.ActivityRatings(ctx, []int64{7, 8})
	if err != nil || len(m) != 1 || m[7].Feedback != "Nothing to change." {
		t.Fatalf("ratings %+v %v", m, err)
	}
	empty, err := db.ActivityRatings(ctx, nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty ids: %+v %v", empty, err)
	}
}

func TestActivityRatingRequiresLiveActivity(t *testing.T) {
	db, ctx := openTest(t), context.Background()
	at := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	r := ActivityRating{ActivityID: 9, Score: 5, Label: "x", Feedback: "y", CreatedBy: "agent", CreatedAt: at, UpdatedAt: at}
	if _, err := db.UpsertActivityRating(ctx, r); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing activity: %v", err)
	}
	if err := db.UpsertActivity(ctx, mkAct(9, "2026-12-09", SportCycling, 24800), nil); err != nil {
		t.Fatal(err)
	}
	if err := db.MarkActivityDeleted(ctx, 9, at); err != nil {
		t.Fatal(err)
	}
	if _, err := db.UpsertActivityRating(ctx, r); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted activity: %v", err)
	}
}
