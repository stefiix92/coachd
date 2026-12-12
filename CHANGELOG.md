# Changelog

Notable changes to coachd. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/). While the version is 0.x, a minor release may change configuration or behaviour; read its notes before upgrading.

The release workflow publishes the section whose heading matches the pushed tag as the release notes.

## [0.8.1] - 2026-12-12

### Fixed

- **One design on every page:** 0.8.0's redesign reached the home page only, so Notes, Devices, Passkeys, Apps and Audit kept the old header, dark-only colours and their own widths. Every page now shares the header, the fonts, the page width and light and dark colours that follow the system setting, the home page included. Reading and form pages keep a narrower column.
- **Home layout:** leftover rules from the old home page squeezed the new layout and left a gap on a wide screen. Recent activities now sit under the next two weeks, the goal target reads as a sentence under the countdown, the activity table switches to stacked cards when its column is narrow, and an activity without a distance (strength, jump rope) shows a dash instead of 0 km.
- **Broken page after an upgrade:** the stylesheet and script were cached for an hour under a fixed URL, so a browser could show new pages with the old stylesheet. Their links now carry a content hash, so an upgrade loads the new files at once.

## [0.8.0] - 2026-12-12

### Added

- **`rate_activity`:** an agent can store its own rating of an activity the runner already did: a score from 0 to 10 (one decimal), a label of up to 40 characters and feedback of up to 300. A later call replaces it. `list_activities` and `get_activity` return it as `agent_rating`, with the text as `label_untrusted` and `feedback_untrusted`, omitted until the agent rates the activity. It is separate from `perceived`, the runner's own feel and RPE, and it changes no workout. Needs the write scope ([MCP tools](https://stefiix92.github.io/coachd/docs/agents/tools/#activity-rating)).

### Changed

- **Home page redesign:** the home page now shows the waiting workouts, a 14-day grid of the next two weeks, the goal, agent messages and the 5 newest activities, each with the agent's rating and feedback or "Not rated yet". On a narrow screen the activities stack and the navigation wraps. The fonts (Inter and Space Grotesk) are served by coachd itself, so the page makes no outside requests. A demo instance shows a "Sample data" chip in the header.
- A new migration adds the table for activity ratings. An AI client connected before the upgrade holds the old tool definitions: reconnect it to get `rate_activity` and `agent_rating`.

### Fixed

- **MCP sessions dropped mid-conversation:** while an agent thought, the open SSE response sent nothing, so the server's write deadline or a proxy in front of coachd closed it and the client lost the session. `/mcp` responses no longer have a read or write deadline, and an SSE comment goes out every 15 seconds to keep the stream alive.

### Security

- Built with Go 1.27.5 and `golang.org/x/net` v0.64.0, which fix GO-2026-7052 (CPU use in `ReverseProxy` forwarding many trailers), GO-2026-7051 (CPU use in IDNA processing), GO-2026-7049 (HTTPS proxy HTTP/2 connection pooled under the wrong authority), GO-2026-7039 (memory pinned by `Content-Disposition` headers in `mime/multipart`), GO-2026-7038 (memory use from unused JSON decoding errors) and GO-2026-7037 (allocations in media type parsing). Images up to 0.7.0 were built with Go 1.27.4.

## [0.7.0] - 2026-11-21

### Added

- **Proactive events:** the webhook can also send `health.day_ready` (today's sleep is stored), `workout.unmatched` (yesterday's delivered workout has no matching activity, checked from 06:00 local, after that morning's activity sync and FIT downloads) and `week.closed` (Monday from 06:00 local). Each carries dates and IDs only and fires once. List them in `COACHD_WEBHOOK_EVENTS` (default `activity.stored`) ([Proactive events](https://stefiix92.github.io/coachd/docs/agents/proactive/)).
- **`COACHD_NUDGES`:** with ntfy configured, `true` sends a fixed-text push for the three new moments. Default `false`.
- **Agent messages on the page and as a push:** the home page lists the newest 5 messages from the last 7 days, and with ntfy configured a message sends a push that says only that one waits (at most one per 15 minutes).
- **Check-ins:** `log_checkin` stores the runner's own check-in for a day: soreness, fatigue, stress, mood, motivation and sleep quality (each 1 to 5), up to 5 pain entries and a note of up to 300 characters. The date is today or up to 6 days back. `get_daily_health` shows it as `checkin`, with the note as `note_untrusted` ([MCP tools](https://stefiix92.github.io/coachd/docs/agents/tools/)).
- **Athlete profile:** with intervals.icu connected, each sync also reads your sport settings. `get_profile` returns FTP, indoor FTP, threshold and maximum heart rate, threshold speed and zone upper bounds per sport, with the date they were last changed. `get_status` lists the data type `intervals_profile` ([intervals.icu](https://stefiix92.github.io/coachd/docs/install/intervals/)).

### Changed

- Take the new `deploy/compose.yaml`: it passes `COACHD_WEBHOOK_EVENTS` and `COACHD_NUDGES` to coachd. Migrations add the tables for fired events, check-ins and sport settings.
- Tool outputs gained fields: `get_daily_health` days have `checkin`, and a date with a check-in but no Garmin data is listed with null health fields. An AI client connected before the upgrade holds the old tool definitions: reconnect it.
- The `GarminSyncFailing` alert rule now leaves out every intervals.icu data type (`data_type!~"intervals_.*"`), so the new `intervals_profile` sync cannot fire it. When upgrading, copy the new `deploy/grafana/alerts/coachd-alerts.yaml`; on Grafana Cloud, change that rule's query to the one in the file.
- The `send_message` description now says where a message shows. Its input and output are unchanged. Events and nudges stay off until you set the new variables; agent messages now show on the page and, with ntfy configured, send a push.

## [0.6.2] - 2026-11-21

### Added

- **Average power on activities:** `list_activities` and `get_activity` show `avg_power_w`, for Garmin and intervals.icu activities; null when the source has none.
- **`intervals_derived`:** an intervals.icu activity carries intervals.icu's own training load, normalized power and intensity factor. They are on intervals.icu's scales and depend on the FTP set there, so they are never added to `garmin_derived` values; all null for a Garmin activity.
- **Laps and series for GPX and TCX uploads:** when an intervals.icu activity's original file is not a FIT file, coachd takes the FIT file intervals.icu generates from it. Such activities had a summary only.

### Changed

- A new migration fills the new values for stored activities from their raw data and queues the FIT download for intervals.icu activities that had none. An AI client connected before the upgrade holds the old tool definitions and may reject the new fields: reconnect it.

## [0.6.1] - 2026-11-20

### Added

- **`COACHD_INTERVALS_API_KEY`:** the intervals.icu key can be set in `.env` directly, with no compose override ([intervals.icu](https://stefiix92.github.io/coachd/docs/install/intervals/)). `COACHD_INTERVALS_API_KEY_FILE` still works and is the stricter choice: a value in `.env` can be read by anyone who can read that file or run `docker inspect` on the host. Setting both is an error at start. Take the new `deploy/compose.yaml`, which passes the variable to coachd.

## [0.6.0] - 2026-11-20

### Added

- **Activities from intervals.icu** (`docs/design/intervals-activities.md`): with an intervals.icu API key in `COACHD_INTERVALS_API_KEY_FILE`, coachd also pulls the activities that reach intervals.icu but never Garmin Connect, such as MyWhoosh rides, with their original FIT files, on every sync ([intervals.icu](https://stefiix92.github.io/coachd/docs/install/intervals/)). The first sync reaches back `COACHD_BACKFILL_DAYS`, listing 90 days per call. Strava-sourced and Garmin-sourced activities are skipped. When both sources hold one session, the richer copy is shown (power, then heart rate, then Garmin's) and the other stays stored, hidden. An intervals.icu failure never stops Garmin's sync, or the other way round, and an intervals.icu failure alone never makes `request_sync` answer `garmin_rate_limited` or `synced`. Off without the key; demo mode ignores it.
- **`source` on activities:** `list_activities` and `get_activity` say where an activity came from, `garmin` or `intervals_icu`. An intervals.icu activity has a negative `id` and a null `garmin_derived`; `get_status` lists its data type, `intervals_activities`.
- **Power in laps and series:** `get_activity` shows `avg_power_w` per lap and `power_w` per series point, from the FIT file, for every source; null when the file has none. A new migration clears the cached detail, which rebuilds from the stored FIT files.
- **README walkthrough:** an animated GIF of the whole loop (data in, the agent proposes, you approve with a passkey, the watch runs it, the results go back). Mocked with a made-up runner; its source and render script are in `docs/demo/`.

### Changed

- `request_sync`'s `last_sync_at` and a proposal's `stale_data` warning count Garmin's data types only, and the warning now says "Garmin sync": a working intervals.icu sync never hides a Garmin outage.
- The `GarminSyncFailing` alert rule leaves out `intervals_activities`, so an intervals.icu outage never fires an alert named for Garmin. The local Grafana takes it at its next start; on Grafana Cloud, change that rule's query to the one in `deploy/grafana/alerts/coachd-alerts.yaml`.

### Security

- Built with Go 1.27.4, which fixes [GO-2026-6859](https://pkg.go.dev/vuln/GO-2026-6859): an HTTP/1 server using `MaxBytesReader` could crash when a handler read the request body while writing the response. Images up to 0.5.1 were built with Go 1.27.3.

## [0.5.1] - 2026-10-27

### Added

- **Demo mode** (`docs/design/demo-mode.md`): `COACHD_DEMO=true` runs `serve` on made-up, deterministic Garmin data, with no Garmin key, so coachd can be tried with an agent in a few minutes ([Try it with demo data](https://stefiix92.github.io/coachd/docs/install/demo/)). About 26 weeks of a plausible runner's activities, with real FIT files, plus sleep, HRV, resting heart rate, Body Battery and weight. A new migration marks a demo data directory: demo mode refuses a real one, a real coachd refuses a demo one, and restore refuses to swap one for the other.
- **Documentation site** at [stefiix92.github.io/coachd](https://stefiix92.github.io/coachd/): install, agents, workouts, the watch app, operations and reference, with search, built with Hugo and the Hextra theme from `docs/` and published to GitHub Pages by the new `docs` workflow. Every page is also served as Markdown, with an `llms.txt` index, for agents reading the docs.
- **New documentation pages:** troubleshooting, FAQ, compatibility (AI clients, watches and phones), data and privacy, coachd compared with alternatives, an example week of a runner and an agent, and starter instructions for your agent. The README gains the overview diagram.
- **Watch app CI:** the new `watch` workflow builds the watch app for every supported watch and runs its simulator tests on Linux; with a `CIQ_DEVELOPER_KEY` secret, releases also attach the Connect IQ Store package. It needs the `GARMIN_USERNAME` and `GARMIN_PASSWORD` secrets for Garmin's device files and skips with a notice without them.

### Changed

- The install guide (`deploy/README.md`), the watch app guide (`watch/README.md`) and the Grafana guide (`deploy/grafana/README.md`) moved to the documentation site; those files now point to its pages. The README is shorter and links to the site.

### Security

- Built with Go 1.27.3, which fixes [GO-2026-6809](https://pkg.go.dev/vuln/GO-2026-6809): `crypto/x509` now distrusts compromised intermediate certificates. govulncheck reports the affected code reachable from passkey sign-in. Images up to 0.5.0 were built with Go 1.27.2; upgrade to the next release.

### Fixed

- **FIT files with an empty header CRC:** some Zwift rides write a 14-byte FIT header whose optional CRC is 0x0000. The FIT decoder coachd uses then computed the file CRC without the header and rejected these valid files, so the ride had no laps, series or perceived effort ("fit detail failed", error class `other`). coachd now checks FIT integrity as Garmin's FIT SDK does; truncated and damaged files are still rejected. Affected rides fill in on the next sync after upgrading.

## [0.5.0] - 2026-10-26

### Added

- **Trainer workouts on the watch** (`docs/design/trainer-workouts.md`):
  - **Watt targets:** a `power` step target takes `low_w` and `high_w` (1 to 1500 W) instead of `low_pct_ftp` and `high_pct_ftp`, for cycling. The FIT file carries them as watts, the page and the watch show `power 200–220 W`, and `get_activity` reads them back from a ride's planned steps. A workout with a watt step is not exportable to Zwift, which takes % of FTP.
  - **Indoor cycling:** the new workout sport `indoor_cycling` is a ride on a smart trainer. The FIT file marks it indoor, so the watch starts it as an indoor ride, where a paired trainer can follow the power targets. It is stored and listed as cycling and exports to Zwift like any cycling workout.

## [0.4.0] - 2026-10-25

### Added

- **Watch app v2** (`docs/design/watch-v2.md`):
  - The main screen shows the next workout: its day, name, sport, duration and distance; the sync status moves to a footer.
  - START opens a menu that lists the workouts from today on; selecting one shows its steps, notes and the agent's rationale, and START there begins it.
  - **Agent messages:** the new MCP tool `send_message` (1 to 300 characters, write scope) stores a short display-only message. The watch shows the latest five from the last seven days under Messages, with an unread count on the main screen. Messages go nowhere else, not to ntfy.
  - **Background checks:** every 15 minutes while paired, the watch asks coachd for new messages and workouts and notifies you (a notification on fēnix 7 and later, an "open coachd?" prompt on older watches). It never downloads in the background: open the app to sync. A new **Notifications** setting in the Connect IQ app turns it off.
  - **Glance** on fēnix 7 and later: the next workout and unread messages.
  - The app needs two new permissions, Background and Notifications.
- **Device API:** `GET /device/v1/workouts/{id}` (a workout's detail) and `GET /device/v1/messages`, both read-only. An older watch app ignores them, and the new app works against an older coachd without details or messages.
- **Planned vs actual** (`docs/design/workout-outcome.md`):
  - For an activity recorded from a structured workout on the watch, `get_activity` with detail `laps` or `series` adds `workout`: the steps the watch followed, and each executed step with its time, distance, heart rate, pace, power and, for a heart-rate or pace range, the seconds inside, below and above it. Numbers only, computed from the activity's FIT file at ingest.
  - `workout.proposal_id` links the activity to the delivered proposal it carried out, and `list_workouts` gains `activity_ids` on each workout. The link needs the steps the watch recorded to equal the workout coachd delivered, and the dates to be within 3 days.
  - Garmin Coach and Garmin Connect workouts get the steps too, without a link. Zwift-recorded rides do not: their files carry no step index.
  - Not yet checked on a workout delivered by the coachd watch app: if the watch rewrites the steps, the steps still show and only the link is missing.
- **Approve the week** (`docs/design/approve-week.md`): when several workouts are waiting, **Review all** (`/review`) shows each one in full, then approves all of them with one passkey prompt.
  - The passkey ceremony binds every workout's ID and content hash; the approval is all or nothing in one transaction, and any change since the page was shown refuses it with the day of the workout that changed.
  - Left out, with the reason: workouts whose date has passed, whose content does not match its hash, or that another waiting workout replaces; at most 20 at a time.
  - The home page links it when two or more are waiting, and a waiting workout's page says how many more are waiting.
- **Renew the Garmin key on the page** (`docs/design/garmin-key-renewal.md`): **Garmin key** (`/garmin`, linked from the home page, which warns 14 days before expiry) takes a new key and its validity (30, 90 or 180 days, or 1 year). coachd checks it with Garmin, stores it in the data directory (`garmin-key.json`, mode 0600) and switches at once, without a restart; `get_status` and the key-expiry metric follow. If Garmin refuses the key, nothing changes. The key is never shown, logged or backed up, and the audit log records `garmin_key_renewed` with its outcome.
- **Notes that expire** (`docs/design/expiring-notes.md`): `upsert_note` takes an optional `valid_until` (today up to 366 days ahead) for facts that stop being true. After that day `get_notes` leaves the note out unless `include_expired` is true, and reports `expired_count`; each note shows `valid_until` and `expired`. Expired notes are never deleted automatically and still count toward the 50-note cap; the "notes full" error says how many agent notes are expired. The notes page shows the date and fades expired notes.
- **Post-run webhook** (`docs/design/post-run-webhook.md`): with `COACHD_WEBHOOK_URL` set, coachd POSTs `{"event":"activity.stored","activity_id",...,"date","sport","proposal_id"}` (IDs only) when an activity that started in the last 48 hours is stored, after its FIT file and per-step numbers are in, so your own automation can wake the agent for a post-run review. Optional bearer token from `COACHD_WEBHOOK_TOKEN_FILE`; retries like ntfy; new metric `coachd_webhook_sends_total{outcome}`.
- **Your post-activity rating** (`docs/design/perceived-effort.md`): `list_activities` and `get_activity` show `perceived: {feel_pct, rpe}`, the "How did you feel?" and RPE answers you give on the watch after a workout, read from the FIT file (the Personal API's JSON does not carry them). Null until the FIT file is read, or when you skipped the questions. Migration 0013 resets the detail cache once more so they fill in.

### Changed

- The watch app's status no longer shows the workout count after a sync; the main screen shows "Last sync HH:MM" instead.
- **Upgrade note:** the activity detail cache (laps, series and now workouts) is reset by a migration and rebuilds from the stored FIT files: newest first, 20 activities per FIT drain, and on each `get_activity` that misses it.

### Fixed

- Proposals that expired were not logged when the stale-delivery check after them failed, for example during shutdown. This also made a release test flaky.

## [0.3.0] - 2026-10-25

### Added

- **Power targets for cycling:** `propose_workout` takes a `power` step target in % of FTP (`low_pct_ftp`, `high_pct_ftp`, 20 to 300, cycling only). The approval page shows it, and the FIT file carries it to the watch.
- **Download for Zwift:** an approved cycling workout whose steps all have a time duration downloads as a Zwift workout file (`.zwo`) from its page; copy it into Zwift's Workouts folder on a Mac or PC (see the README).
  - Power steps become steady-state blocks at the middle of the band; a two-step power repeat becomes a Zwift interval set. Heart-rate, pace, cadence and effort targets become free-ride blocks with an on-screen message.
  - The first download of either file, FIT or `.zwo`, marks the workout delivered.
  - The `.zwo` files were not tried in Zwift before this release. Text is kept to plain ASCII to be safe. If Zwift does not list a downloaded workout, please open an issue.
- **Warning `zwift_not_exportable`:** a cycling workout with a distance, open or heart-rate-bounded step gets a warning naming the step. It never blocks.
- **Telemetry:** workout downloads carry a `format` attribute (`fit` or `zwo`).

### Changed

- The cadence target's schema text says it is rpm for cycling.

## [0.2.0] - 2026-10-25

### Changed

- **Runner page redesign:** a new look for every page, still without JavaScript frameworks or a build step.
  - The coachd logo, a vector drawing, in the header and on the sign-in page, and its navy and green colours throughout; on the dark theme the logo's navy turns light. The browser tab shows the logo on a white tile (SVG, with a PNG for browsers without SVG icons); the home-screen icon is the logo on white.
  - Navigation tabs with icons that fit a phone screen and mark the current page; Connected apps is a tab in builtin mode.
  - Proposals appear as cards with a date badge, a warning count or a coloured status.
  - The home page shows a countdown to the goal.
  - Each workout step has a colour for its kind (warm-up, active, recovery, rest, cool-down) and guides for repeats.
  - On a phone the Approve and Decline buttons stay in view while the workout scrolls.
  - Agent-written text keeps its label, now with its own colour and a ✦ mark.
  - Notes fold their edit form away.
  - Sign-in, enrolment, consent and errors are centred cards.
  - Light and dark themes use `light-dark()`, and page changes cross-fade in browsers that support view transitions.
- **Watch app:**
  - The coachd URL is a setting in the Connect IQ phone app instead of being compiled in, so one Connect IQ Store app serves every runner. Sideloaded builds use `COACHD_PUBLIC_URL` as its default.
  - The pairing is bound to that URL: changing it forgets the token and the pairing in progress before the app talks to another server, and the pairing screen shows the host.
  - Supports fēnix and Forerunner models with app workouts (`watch/devices.sh`).
  - `build.sh store` and `build.sh store-beta` build the Store packages; sideload, test and beta builds use a separate dev app id ("coachd dev").
  - An installed watch app pairs again once after updating.

## [0.1.0] - 2026-10-24

First public release.

### Added

- **Data in:**
  - Garmin Connect Personal API ingest and backfill: activities with their original FIT files, sleep, HRV, resting HR, Body Battery and stress.
  - Deterministic summaries: numbers only, never verdicts.
- **MCP server** (spec 2026-07-28 and 2025-11-25):
  - read tools;
  - `request_sync`;
  - goal and notes;
  - `propose_workout` with sanity checks and warnings, and `cancel_proposal`.
- **Approval and delivery:**
  - The approval page with passkey (WebAuthn) approval.
  - Minimal ntfy notifications.
  - FIT download.
  - Connect IQ watch app with device pairing and delivery confirmation.
- **Network lanes:**
  - The private lane over Tailscale, with scoped static tokens.
  - The public lane in Access mode (Cloudflare Access with Managed OAuth).
  - The public lane in built-in mode: passkey sessions and coachd's own OAuth 2.1 server, with CIMD, opt-in DCR, PKCE, rotating refresh tokens and reuse detection.
- **Operations:**
  - backups and restore;
  - OpenTelemetry with an allowlist-only redaction policy;
  - a local Grafana profile, dashboards and alerts;
  - a hardened compose stack.
- **Releases:** signed multi-arch images on ghcr.io, with an SBOM and build provenance.
