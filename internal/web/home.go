package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/stefiix92/coachd/internal/civil"
	"github.com/stefiix92/coachd/internal/store"
)

// upcomingDays is how far ahead an approved workout still lists when it falls
// before the next-two-weeks grid (the rest of this week).
const upcomingDays = 14

// recentActivities is how many activities the home page lists.
const recentActivities = 5

// Every date a proposal can have.
var (
	firstDate = civil.Date{Year: 1, Month: time.January, Day: 1}
	lastDate  = civil.Date{Year: 9999, Month: time.December, Day: 31}
)

// homePage is the data of home.html. Names, the goal, messages and agent
// ratings are agent-written or, for an activity name, Garmin or intervals.icu
// text: the template shows them escaped and labelled.
type homePage struct {
	NoPasskey    bool
	Today        string
	WaitingTitle string
	PendingCount int
	ReviewAll    bool
	Pending      []proposalRow
	Days         []dayCell
	Upcoming     []proposalRow
	Goal         *goalView
	Key          *keyView // nil without key renewal
	Messages     []messageRow
	Activities   []activityRow
	NoActivities bool
}

// messageRow is one agent message; Text is agent-written and untrusted.
type messageRow struct{ At, Text string }

// messagesShown and messagesWindow bound the home page's message cards.
const (
	messagesShown  = 5
	messagesWindow = 7 * 24 * time.Hour
)

type proposalRow struct {
	ID, Day, Name, Status string
	Date                  dateParts
	Warnings              int
	Chip, ChipKind        string
}

// dayCell is one day of the next-two-weeks grid.
type dayCell struct {
	Weekday, Num string
	Kind         string // "", "waiting", "approved", "watch"
	Muted        bool
}

type goalView struct {
	Name, Day, Sport, Distance, Elevation, Target, Notes string
	Countdown                                            string
	Days, DaysLabel                                      string
}

// activityRow is one recent activity. Name is untrusted source text.
// Feedback and Label are the agent's, empty when it has not rated the activity.
type activityRow struct {
	When, Name, SportLine                string
	Distance, Duration, Pace, HR, Climb  string
	DistanceMuted, PaceMuted, ClimbMuted bool
	Feedback, Label, Score               string
	Rated                                bool
}

// dateParts splits a date for the pages' calendar badges: "Fri", "23", "Oct".
type dateParts struct{ Weekday, Day, Month string }

func noon(d civil.Date) time.Time { return time.Date(d.Year, d.Month, d.Day, 12, 0, 0, 0, time.UTC) }

// day formats a date as "Fri 23 Oct".
func day(d civil.Date) string { return noon(d).Format("Mon 2 Jan") }

func partsOf(d civil.Date) dateParts {
	t := noon(d)
	return dateParts{Weekday: t.Format("Mon"), Day: t.Format("2"), Month: t.Format("Jan")}
}

// countdown describes how far date is from today: "today", "tomorrow",
// "in 12 days", "yesterday" or "3 days ago".
func countdown(today, date civil.Date) string {
	switch n := date.Sub(today); {
	case n == 0:
		return "today"
	case n == 1:
		return "tomorrow"
	case n == -1:
		return "yesterday"
	case n > 1:
		return fmt.Sprintf("in %d days", n)
	default:
		return fmt.Sprintf("%d days ago", -n)
	}
}

// fortnightStart is the Monday the "next two weeks" grid starts on: today
// when today is Monday, otherwise the coming Monday.
func fortnightStart(today civil.Date) civil.Date {
	start := today.WeekStart()
	if start != today {
		start = start.AddDays(7)
	}
	return start
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	page, err := func() (homePage, error) {
		var p homePage
		has, err := s.hasPasskey(ctx)
		if err != nil {
			return p, err
		}
		p.NoPasskey = !has
		p.Key = s.keyView()
		today := civil.Of(s.d.Now(), s.d.TZ)
		p.Today = noon(today).Format("Monday 2 January")
		pending, err := s.d.DB.ListProposals(ctx, firstDate, lastDate, []store.ProposalStatus{store.ProposalPending})
		if err != nil {
			return p, err
		}
		if p.Pending, err = proposalRows(pending); err != nil {
			return p, err
		}
		p.PendingCount = len(p.Pending)
		p.ReviewAll = p.PendingCount >= 2
		p.WaitingTitle = waitingTitle(p.PendingCount)
		start := fortnightStart(today)
		end := start.AddDays(13)
		if further := today.AddDays(upcomingDays); end.Before(further) {
			end = further
		}
		upcoming, err := s.d.DB.ListProposals(ctx, today, end, store.DesiredStatuses)
		if err != nil {
			return p, err
		}
		if p.Upcoming, err = proposalRows(upcoming); err != nil {
			return p, err
		}
		p.Days = fortnightDays(start, pending, upcoming)
		msgs, err := s.d.DB.RecentMessages(ctx, s.d.Now().Add(-messagesWindow), messagesShown)
		if err != nil {
			return p, err
		}
		for _, m := range msgs {
			p.Messages = append(p.Messages, messageRow{At: messageWhen(s.d.Now(), m.CreatedAt, s.d.TZ), Text: m.Text})
		}
		acts, _, err := s.d.DB.ListActivities(ctx, store.ActivityQuery{Limit: recentActivities})
		if err != nil {
			return p, err
		}
		ids := make([]int64, len(acts))
		for i, a := range acts {
			ids[i] = a.ID
		}
		ratings, err := s.d.DB.ActivityRatings(ctx, ids)
		if err != nil {
			return p, err
		}
		p.NoActivities = len(acts) == 0
		for _, a := range acts {
			var rating *store.ActivityRating
			if r, ok := ratings[a.ID]; ok {
				rating = &r
			}
			p.Activities = append(p.Activities, activityView(a, rating, s.d.TZ))
		}
		g, err := s.d.DB.ActiveGoal(ctx)
		if errors.Is(err, store.ErrNotFound) {
			return p, nil
		}
		if err != nil {
			return p, err
		}
		p.Goal = newGoalView(g)
		p.Goal.Countdown = countdown(today, g.Date)
		n := g.Date.Sub(today)
		if n < 0 {
			p.Goal.Days, p.Goal.DaysLabel = strconv.Itoa(-n), "Days ago"
		} else {
			p.Goal.Days, p.Goal.DaysLabel = strconv.Itoa(n), "Days to go"
		}
		return p, nil
	}()
	if err != nil {
		s.internalError(w, r, err, false)
		return
	}
	s.render(w, r, http.StatusOK, "home", page)
}

func waitingTitle(n int) string {
	switch n {
	case 0:
		return "No workout is waiting for you"
	case 1:
		return "1 workout is waiting for you"
	default:
		return fmt.Sprintf("%d workouts are waiting for you", n)
	}
}

func messageWhen(now, at time.Time, tz *time.Location) string {
	at = at.In(tz)
	today := civil.Of(now, tz)
	d := civil.Of(at, tz)
	clock := at.Format("15:04")
	switch {
	case d == today:
		return "Today " + clock
	case d == today.AddDays(-1):
		return "Yesterday " + clock
	default:
		return day(d) + " " + clock
	}
}

// fortnightDays is the 14-day Monday grid. A day's kind is the workout on it
// that needs the runner first: waiting, then approved or on its way, then on
// the watch.
func fortnightDays(start civil.Date, pending, upcoming []store.Proposal) []dayCell {
	kind := map[civil.Date]string{}
	rank := map[string]int{"": 0, "watch": 1, "approved": 2, "waiting": 3}
	note := func(date civil.Date, k string) {
		if date.Before(start) || start.AddDays(13).Before(date) {
			return
		}
		if rank[k] > rank[kind[date]] {
			kind[date] = k
		}
	}
	for _, p := range pending {
		note(p.Date, "waiting")
	}
	for _, p := range upcoming {
		note(p.Date, dotKind(p.Status))
	}
	days := make([]dayCell, 14)
	for i := range days {
		d := start.AddDays(i)
		k := kind[d]
		days[i] = dayCell{Weekday: partsOf(d).Weekday, Num: partsOf(d).Day, Kind: k, Muted: k == ""}
	}
	return days
}

func dotKind(status store.ProposalStatus) string {
	switch status {
	case store.ProposalDelivered:
		return "watch"
	case store.ProposalPending:
		return "waiting"
	default:
		return "approved"
	}
}

func proposalRows(ps []store.Proposal) ([]proposalRow, error) {
	out := make([]proposalRow, 0, len(ps))
	for _, p := range ps {
		var warnings []json.RawMessage
		if len(p.WarningsJSON) > 0 {
			if err := json.Unmarshal(p.WarningsJSON, &warnings); err != nil {
				return nil, fmt.Errorf("web: proposal %s warnings: %w", p.ID, err)
			}
		}
		chip, kind := proposalChip(p.Status, len(warnings))
		out = append(out, proposalRow{ID: p.ID, Day: day(p.Date), Date: partsOf(p.Date), Name: p.Name, Status: string(p.Status),
			Warnings: len(warnings), Chip: chip, ChipKind: kind})
	}
	return out, nil
}

func proposalChip(status store.ProposalStatus, warnings int) (label, kind string) {
	switch status {
	case store.ProposalPending:
		if warnings == 0 {
			return "No warnings", "quiet"
		}
		return pluralWords(warnings, "warning"), "warn"
	case store.ProposalApproved:
		return "Approved", "approved"
	case store.ProposalDelivering:
		return "Sending to watch", "approved"
	case store.ProposalDelivered:
		return "On the watch", "watch"
	case store.ProposalDeliveryFailed:
		return "Delivery failed", "warn"
	default:
		return strings.ReplaceAll(string(status), "_", " "), "approved"
	}
}

func pluralWords(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func newGoalView(g store.Goal) *goalView {
	v := &goalView{Name: g.Name, Day: day(g.Date) + " " + strconv.Itoa(g.Date.Year),
		Sport: strings.ReplaceAll(string(g.Sport), "_", " "), Target: g.Target, Notes: g.Notes}
	if g.DistanceKm != nil {
		v.Distance = strconv.FormatFloat(*g.DistanceKm, 'f', -1, 64) + "\u00a0km" // no-break space: the unit stays with its number
	}
	if g.ElevationGainM != nil {
		v.Elevation = strconv.FormatFloat(*g.ElevationGainM, 'f', 0, 64) + "\u00a0m climb"
	}
	return v
}

func activityView(a store.Activity, rating *store.ActivityRating, tz *time.Location) activityRow {
	row := activityRow{
		When: day(a.Date), Name: a.NameUntrusted,
		SportLine: sportLine(a, tz),
		Duration:  clock(a.DurationS), HR: bpmText(a.AvgHR),
	}
	row.Distance, row.DistanceMuted = kmText(a.DistanceM)
	row.Pace, row.PaceMuted = paceOrPower(a)
	row.Climb, row.ClimbMuted = climbText(a.ElevGainM)
	if rating != nil {
		row.Rated = true
		row.Score = fmt.Sprintf("%.1f", rating.Score)
		row.Label = rating.Label
		row.Feedback = rating.Feedback
	}
	return row
}

func sportLine(a store.Activity, tz *time.Location) string {
	return sportName(a) + " · " + a.StartUTC.In(tz).Format("15:04")
}

func sportName(a store.Activity) string {
	switch a.TypeKey {
	case "indoor_cycling", "virtual_ride", "VirtualRide":
		return "Indoor cycling"
	}
	switch a.Sport {
	case store.SportRunning:
		return "Run"
	case store.SportTrailRunning:
		return "Trail run"
	case store.SportWalking:
		return "Walk"
	case store.SportHiking:
		return "Hike"
	case store.SportCycling:
		return "Ride"
	case store.SportStrength:
		return "Strength"
	default:
		return "Other"
	}
}

// kmText is the distance in km, or a dash for an activity without one
// (strength, jump rope), like the pace and climb columns.
func kmText(m float64) (string, bool) {
	s := strconv.FormatFloat(m/1000, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" || s == "0" || s == "-0" {
		return "—", true
	}
	return s, false
}

func clock(sec float64) string {
	n := int(math.Round(sec))
	if n < 0 {
		n = 0
	}
	h, m, s := n/3600, (n%3600)/60, n%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func bpmText(hr *float64) string {
	if hr == nil {
		return "—"
	}
	return strconv.Itoa(int(math.Round(*hr)))
}

func climbText(m float64) (string, bool) {
	if m < 0.5 {
		return "—", true
	}
	return fmt.Sprintf("%.0f m", m), false
}

// paceOrPower is the pace column: watts for a ride that has power, otherwise
// elapsed pace, or a dash when there is no distance.
func paceOrPower(a store.Activity) (string, bool) {
	if a.Sport == store.SportCycling && a.AvgPowerW != nil && *a.AvgPowerW > 0 {
		return strconv.Itoa(int(math.Round(*a.AvgPowerW))) + " W", false
	}
	if a.DistanceM <= 0 || a.DurationS <= 0 {
		return "—", true
	}
	perKm := a.DurationS / (a.DistanceM / 1000)
	total := int(math.Round(perKm))
	min, sec := total/60, total%60
	return fmt.Sprintf("%d:%02d", min, sec), false
}
