package mcpserver

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stefiix92/coachd/internal/civil"
	"github.com/stefiix92/coachd/internal/store"
)

func ratingActivity(t *testing.T, e *env, id int64, name string) {
	t.Helper()
	day := civil.Date{Year: 2026, Month: 12, Day: 11}
	start := time.Date(day.Year, day.Month, day.Day, 6, 42, 0, 0, eTZ(t))
	if err := e.db.UpsertActivity(context.Background(), store.Activity{
		ID: id, StartLocal: start, StartUTC: start.UTC(), Date: day, WeekStart: day.WeekStart(),
		TypeKey: "running", Sport: store.SportRunning, NameUntrusted: name,
		DistanceM: 8040, DurationS: 2178, ElevGainM: 38,
	}, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
}

func eTZ(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Bratislava")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestRateActivity(t *testing.T) {
	e := newEnv(t, fullIdentity())
	ratingActivity(t, e, 42, "Tempo — 4 × 1 km")
	canary := "canary-rating all four kilometres landed in the window"
	got := e.call(t, "rate_activity", map[string]any{
		"activity_id": 42, "score": 8.36, "label": "Held the window", "feedback": canary,
	}).object(t)
	rating := obj(t, got["agent_rating"])
	if got["activity_id"] != 42.0 || rating["score"] != 8.4 || rating["label_untrusted"] != "Held the window" || rating["feedback_untrusted"] != canary {
		t.Fatalf("rate_activity = %v", got)
	}
	if _, ok := rating["feel_pct"]; ok {
		t.Fatalf("agent rating carries perceived feel: %v", rating)
	}
	if strings.Contains(e.logs.String(), "canary-rating") {
		t.Errorf("logs carry feedback: %s", e.logs.String())
	}
	list := arr(t, e.call(t, "list_activities", map[string]any{"from": "2026-12-11", "to": "2026-12-11"}).object(t)["activities"])
	if len(list) != 1 {
		t.Fatalf("list %v", list)
	}
	shown := obj(t, list[0])
	if obj(t, shown["agent_rating"])["feedback_untrusted"] != canary {
		t.Fatalf("list_activities rating %v", shown["agent_rating"])
	}
	perceived := obj(t, shown["perceived"])
	if perceived["feel_pct"] != nil || perceived["rpe"] != nil {
		t.Fatalf("perceived changed: %v", perceived)
	}
	one := e.call(t, "get_activity", map[string]any{"id": 42}).object(t)
	if obj(t, one["agent_rating"])["label_untrusted"] != "Held the window" {
		t.Fatalf("get_activity rating %v", one["agent_rating"])
	}

	again := e.call(t, "rate_activity", map[string]any{
		"activity_id": 42, "score": 7, "label": "Easy enough", "feedback": "Nothing to change.",
	}).object(t)
	if obj(t, again["agent_rating"])["score"] != 7.0 || obj(t, again["agent_rating"])["label_untrusted"] != "Easy enough" {
		t.Fatalf("replace = %v", again)
	}

	ratingActivity(t, e, 43, "Zwift — sweet spot")
	bare := e.call(t, "get_activity", map[string]any{"id": 43}).object(t)
	if _, ok := bare["agent_rating"]; ok {
		t.Fatalf("unrated activity has agent_rating: %v", bare["agent_rating"])
	}

	for _, c := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"activity_id": 42, "score": 8, "label": "", "feedback": "x"}, "label: required"},
		{map[string]any{"activity_id": 42, "score": 8, "label": "x", "feedback": ""}, "feedback: required"},
		{map[string]any{"activity_id": 42, "score": 11, "label": "x", "feedback": "y"}, "score: outside the allowed range 0 to 10"},
		{map[string]any{"activity_id": 42, "score": -0.1, "label": "x", "feedback": "y"}, "score: outside the allowed range 0 to 10"},
		{map[string]any{"activity_id": 99, "score": 5, "label": "x", "feedback": "y"}, "activity not found"},
		{map[string]any{"activity_id": 42, "score": 5, "label": strings.Repeat("é", 41), "feedback": "y"}, "label: 41 characters exceeds the 40 limit"},
		{map[string]any{"activity_id": 42, "score": 5, "label": "x", "feedback": "a\nb"}, "feedback: must be a single line (no tab or newline)"},
	} {
		if r := e.call(t, "rate_activity", c.args); !r.isError || r.text != c.want {
			t.Errorf("rate_activity %v: got %+v, want %q", c.args["activity_id"], r, c.want)
		}
	}
}

func TestRateActivityNeedsWriteScope(t *testing.T) {
	e := newEnv(t, readIdentity())
	ratingActivity(t, e, 1, "Easy")
	if r := e.call(t, "rate_activity", map[string]any{"activity_id": 1, "score": 6, "label": "x", "feedback": "y"}); !r.isError {
		t.Fatalf("read-only token rated an activity: %+v", r)
	}
	m, err := e.db.ActivityRatings(context.Background(), []int64{1})
	if err != nil || len(m) != 0 {
		t.Fatalf("stored %+v %v", m, err)
	}
}
