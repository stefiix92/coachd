package store

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// ActivityRating is an agent's score and feedback for one activity.
// It is not the runner's perceived feel or RPE.
type ActivityRating struct {
	ActivityID int64
	Score      float64 // 0 to 10, one decimal
	Label      string
	Feedback   string
	CreatedBy  string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

const ratingCols = `activity_id, score, label, feedback, created_by, created_at, updated_at`

func scanRating(s scanner) (ActivityRating, error) {
	var r ActivityRating
	var created, updated string
	if err := s.Scan(&r.ActivityID, &r.Score, &r.Label, &r.Feedback, &r.CreatedBy, &created, &updated); err != nil {
		return r, err
	}
	var err error
	if r.CreatedAt, err = parseTime(created); err != nil {
		return r, err
	}
	r.UpdatedAt, err = parseTime(updated)
	return r, err
}

// UpsertActivityRating stores r for a live activity, replacing any rating
// already stored for it. The first CreatedAt is kept. ErrNotFound when the
// activity is absent, soft-deleted or hidden behind a richer copy.
func (db *DB) UpsertActivityRating(ctx context.Context, r ActivityRating) (ActivityRating, error) {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return ActivityRating{}, fmt.Errorf("store: upsert activity rating: %w", err)
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM activities WHERE id=? AND `+liveActivity, r.ActivityID).Scan(&n); err != nil {
		return ActivityRating{}, fmt.Errorf("store: upsert activity rating: %w", err)
	}
	if n == 0 {
		return ActivityRating{}, ErrNotFound
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO activity_ratings (`+ratingCols+`)
VALUES (?,?,?,?,?,?,?)
ON CONFLICT(activity_id) DO UPDATE SET
	score=excluded.score, label=excluded.label, feedback=excluded.feedback,
	created_by=excluded.created_by, updated_at=excluded.updated_at`,
		r.ActivityID, r.Score, r.Label, r.Feedback, r.CreatedBy, fmtTime(r.CreatedAt), fmtTime(r.UpdatedAt))
	if err != nil {
		return ActivityRating{}, fmt.Errorf("store: upsert activity rating: %w", err)
	}
	out, err := scanRating(tx.QueryRowContext(ctx, `SELECT `+ratingCols+` FROM activity_ratings WHERE activity_id=?`, r.ActivityID))
	if err != nil {
		return ActivityRating{}, fmt.Errorf("store: read activity rating: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return ActivityRating{}, fmt.Errorf("store: upsert activity rating: %w", err)
	}
	return out, nil
}

// ActivityRatings returns the ratings stored for ids. Missing ids are absent.
// An empty ids returns an empty map.
func (db *DB) ActivityRatings(ctx context.Context, ids []int64) (map[int64]ActivityRating, error) {
	out := map[int64]ActivityRating{}
	if len(ids) == 0 {
		return out, nil
	}
	q := `SELECT ` + ratingCols + ` FROM activity_ratings WHERE activity_id IN (?` + strings.Repeat(",?", len(ids)-1) + `)`
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := db.sql.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("store: activity ratings: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		r, err := scanRating(rows)
		if err != nil {
			return nil, fmt.Errorf("store: activity ratings: %w", err)
		}
		out[r.ActivityID] = r
	}
	return out, rows.Err()
}
