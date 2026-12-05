# Design: State-driven page scheduler

Status: draft for review, 2026-12-05

## Intent

The display currently rotates through a fixed list of pages, five seconds each, driven by a goroutine that knows nothing about state. The goal is to let the rotation (which pages, in what order, for how long) change based on what the agents know. The first case is media playback: while something is playing, the display should show a short rotation that features the now playing page, then return to the normal rotation when playback stops.

The same refactor tidies three related things that make this awkward today:

- Pages are methods on `ClockRenderer` and reach into each agent through its own bespoke getter (`GetToday`, `GetStatus`, `GetPlayingPlayer`, `Get`, `GetArea`), with nil checks implied by start-up wiring.
- `clock.New()` interleaves starting agents with building the page list, in four "phases" guarded by config checks.
- Overnight blanking is a special case inside `DrawFrame`.

More rotation scenarios are expected in future, so changing the behaviour must stay easy: one small Go function per scenario.

## Concepts

The three concepts stay, with clearer relationships:

| Concept | Owns | Knows about |
|---|---|---|
| **Agent** | One kind of state, and how and when to fetch it | Its upstream client only. Nothing about pages or rotations. |
| **Page** | How to draw one screen, and whether it has anything worth drawing | A read-only view of state. Not tied to any one agent; may read several. |
| **Scheduler** | Which page is on screen and for how long | Pages (by value), rules, and the read-only state view. |

`ClockRenderer` becomes thin glue: it holds the state view and the scheduler, and implements `framestreamer.Renderer`.

## Goals

1. Rotations are data: an ordered list of (page, duration) slots.
2. Rules pick the active rotation from state. Rules are Go functions in one place, checked in order; the first match wins; the default rotation is the fallback.
3. A page can decline to render ("not viable") and the scheduler skips it.
4. Agents share one standard way of publishing state, so every page reads state the same way and "agent not configured" looks the same as "no data yet".
5. Pages cannot mutate state.
6. Start-up happens in two clear steps: start every configured agent, then build pages, rotations and the scheduler from what exists.

## Non-goals

- Animation, per-page frame rates or changes to `framestreamer`. The global frame rate stays as it is. Pages do receive the frame time (see below) so animation can be added later without reshaping the interface.
- Declarative (config file) rules. Rules live in Go for now.
- Changing what any page looks like.
- Making the media agent poll faster. Its idle poll is 60s, so the switch into the media rotation can lag playback by up to a minute. Accepted for now.

## Anti-goals

These would make the refactor a failure even if it technically worked:

- Rotation logic leaking into pages or agents (for example a page deciding how long it stays on screen, or an agent knowing about pages).
- Pages that can write to state, or that hold a pointer to an agent.
- A page flickering in and out mid-slot because viability is checked every frame.
- Heavy machinery: no dependency-injection container, no string-keyed page registry, no rule DSL. Adding a rule should be writing one function and adding it to a list.

## Behaviour

### Rotations

| Rotation | Slots |
|---|---|
| **media** (something is playing) | today (5s) → now playing (10s), repeating |
| **default** | today, tomorrow, daylight, moon, countdown, diagnostics, one slot per Home Assistant area, air quality; 5s each, repeating |
| **overnight** (22:00–06:00, not in debug mode) | blank: no pages and no clock line |

"today" is the existing `renderToday` weather page. Now playing is left out of the default rotation because the media rule covers it whenever it would be viable.

### Rules

Rules are checked in this order; the first that matches wins:

1. **overnight**: between 22:00 and 06:00 in the configured timezone, unless `cfg.Debug` is set. This replaces the special case in `DrawFrame`.
2. **media**: any configured media player is playing.
3. **default**: always matches.

### Transitions

- Rules are checked only at slot boundaries, never mid-slot. The page on screen always gets its full duration.
- When the winning rotation differs from the current one, the new rotation starts from its first slot. So when playback starts, the display finishes the current page, then shows today, then now playing. When playback stops, the display finishes the current page, then starts the default rotation from today.
- When the winning rotation is the same as the current one, the scheduler moves to the next slot, wrapping to the start.
- Overnight takes effect at the next slot boundary, so blanking can start up to one slot (5s) late. Accepted.

### Skipping

- At each slot boundary, after choosing the slot, the scheduler asks that slot's page whether it is viable. If not, it moves to the next slot straight away; a skipped slot takes no time.
- If every slot in the rotation is skipped, the display shows only the clock line, and the scheduler checks again after a short back-off (suggested 1s) rather than on every frame.
- Viability is checked once per slot. If a page's data disappears mid-slot, the page still draws for the rest of its slot and must cope with missing data by drawing nothing (or a placeholder).
- Unconfigured agents need no special wiring: their pages are never viable, so they are always skipped. This replaces today's "only add the page if the agent started" logic.

Examples of viability:

| Page | Viable when |
|---|---|
| today, tomorrow, daylight | weather data has been fetched |
| moon | always (computed locally) |
| countdown | there is a next calendar event |
| diagnostics | unhealthy connectivity detected |
| area *X* | sensor data includes area *X* |
| air quality | air quality data has been fetched |
| now playing | a player is playing |

## Structure

### Standard state publishing

A small new package (suggested `internal/clockstate`) provides:

```go
// Source is the read-only view handed to pages and rules. Agents satisfy it directly.
type Source[T any] interface {
    Snapshot() (T, bool) // false until the first value is published
}

// Store is held by an agent; only the agent can Set.
type Store[T any] struct { /* RWMutex + value + set flag */ }
func (s *Store[T]) Set(v T)
func (s *Store[T]) Snapshot() (T, bool)

// Missing returns a Source that never has a value, used for agents that are not configured.
func Missing[T any]() Source[T]

// Fixed returns a Source that always has v. Used for the calendar and in tests.
func Fixed[T any](v T) Source[T]
```

`clockstate` imports nothing from the repo. Agents import it; it never imports agents. That is why the `State` view below lives in `clock/pages`, not here.

Each agent:

- Publishes a single snapshot type through a `Store[T]` instead of its own mutex and fields (for example `weather.TwoDayWeather`, `diagnostics.Status`, a new `hamediaplayer.Snapshot` holding the players, a new `hasensors.Snapshot` holding sensors and areas, `airmatters.AirCondition`).
- Satisfies `clockstate.Source[T]` itself, with a one-line `Snapshot()` that forwards to its private store. The store is a named field, not embedded, so `Set` is not public on the agent. Start-up wiring assigns the agent straight into `State` (`st.Weather = weatherAgent`).
- Publishes snapshots as values that are not shared after publishing. Maps and slices are copied or rebuilt on each publish so a page cannot observe or cause a mutation.
- Keeps its own polling schedule. The media agent's adaptive polling stays and reads its own store.
- The sensors agent's area discovery (`fetchAreas`) retries until it first succeeds, then re-runs on a slow timer (suggested 60 minutes), so rooms changed in Home Assistant appear without a restart. It always works from the full configured entity list, so sensors dropped because they had no area at one fetch come back at the next. The snapshot carries the current area list.
- Keeps convenience methods on the snapshot type, not the agent. For example `GetPlayingPlayer` moves to `hamediaplayer.Snapshot.Playing()`, and `GetArea` moves to `hasensors.Snapshot.Area(name)`.

The calendar is a package-level list loaded once. It is exposed through the same `Source` shape, via `clockstate.Fixed`, so pages treat it like any other state.

### State view

One struct gathers the sources. It is built once at start-up and passed by pointer to every page and rule:

```go
type State struct {
    Weather     clockstate.Source[weather.TwoDayWeather]
    Diagnostics clockstate.Source[diagnostics.Status]
    Sensors     clockstate.Source[hasensors.Snapshot]
    Media       clockstate.Source[hamediaplayer.Snapshot]
    AirQuality  clockstate.Source[airmatters.AirCondition]
    Calendar    clockstate.Source[calendar.Events] // or similar
    Location    *time.Location
}
```

Every field is always non-nil: an unconfigured agent gets `clockstate.Missing[T]()`. Pages never nil-check.

### Start-up

`clock.New()` (or a helper it calls) does two steps:

1. **Start agents.** For each agent whose config is present, construct it and start it. Assign the agents into a `State`. Agents that are not configured, or that fail to start, get `Missing` sources and a log line. Agents start without blocking on their first fetch; pages skip until data arrives. *(My call. Today `weather.New` blocks and a failed first fetch is fatal; afterwards it is not.)*
2. **Build the scheduler.** Construct the page values and the rules, and hand them with the `State` to the scheduler.

The two Home Assistant agents share one `homeassistant` client instead of creating one each.

### Pages

```go
type Page interface {
    CanDraw(s *State, now time.Time) bool
    Draw(c *image.RGBA, s *State, now time.Time) error
}
```

- Pages are standalone values, not methods on `ClockRenderer`. Shared drawing helpers (the font drawer, `addText`, the truncation and duration formatters) move to a small helper the pages hold or receive.
- The area page is one type parameterised by area name. The default rule creates one per area found in the current sensors snapshot, so areas no longer need to be known at start-up.
- `now` is the frame time passed down from `DrawFrame`, in place of pages calling `time.Now()` themselves.

### Rules and rotations

```go
type Slot struct {
    Page     Page
    Duration time.Duration
}

type Rotation struct {
    Name  string // identity, used to detect a change of rotation
    Slots []Slot
    Blank bool   // overnight: draw nothing, not even the clock line
}

type Rule func(s *State, now time.Time) (Rotation, bool)
```

Rules live together in one file in the `clock` package. Because rules build their rotation on every evaluation, the default rotation picks up new Home Assistant areas without a restart. Rotation identity is by `Name`; a change of name restarts at slot 0.

### Scheduler

- Owned by `ClockRenderer`, called from `DrawFrame(now)`. `DrawFrame` is only called from the framestreamer goroutine, so scheduler fields need no locking and the `atomic.Int32` goes away.
- Holds: current rotation name, current slots, current index, and when the current slot ends.
- On each frame: if the slot has ended, evaluate rules, apply the transition rules above, then skip non-viable slots. Then draw the clock line (unless `Blank`) and the current page.
- `startPageIterator` and the `pageInterval` field are deleted.
- The scheduler takes `now` as an argument everywhere, so it can be unit tested without real time.

### Layout

Follows the `internal/` versus `clock/` rule in `AGENTS.md`. Still open to change.

```
clock/
  clock.go            ClockRenderer: New(), DrawFrame, clock line
  agents.go           start-up step 1: start configured agents, build State
  scheduler.go        Scheduler, Slot, Rotation, Rule
  rules.go            overnight, media, default rules and their rotations
  gfx/
    gfx.go            Painter (wraps the fopix drawer, Text replaces addText), embedded font
    fonts/            moved from clock/fonts
  pages/
    page.go           Page interface, State struct
    weather.go        today, tomorrow, daylight
    moon.go, countdown.go, diagnostics.go, area.go, airquality.go, nowplaying.go
    format.go         truncate and duration helpers (unexported)

internal/
  clockstate/         Source, Store, Missing, Fixed
  weather/ diagnostics/ hasensors/ hamediaplayer/ airmatters/ calendar/
                      each publishes one snapshot through a clockstate.Store
```

- One `gfx.Painter` is created at start-up. `ClockRenderer` uses it for the clock line, and each page receives it at construction. It is shared without locking because all drawing happens on the framestreamer goroutine.
- `State` lives in `clock/pages` because pages, rules and the scheduler all need it, and `clock` already imports `pages`. Putting it in `clockstate` would create an import cycle.

## Testing

There are no tests in the repo today. The scheduler and rules are pure functions of (state, now), so they should get table tests with `clockstate.Fixed` and `clockstate.Missing` sources covering:

- default rotation cycles through slots at the right durations
- entering media mid-slot finishes the slot, then starts the media rotation at today
- leaving media returns to the default rotation at today
- non-viable pages are skipped and take no time
- an all-skipped rotation shows only the clock line and backs off
- overnight blanks and debug mode overrides it
- area slots follow the sensors snapshot

`clockstate.Store` gets a small test, including that `Snapshot` before `Set` returns false.

## Settled during review

These were raised by a builder read-through and settled as my calls:

- **Frame time.** `framestreamer.Renderer` stays `DrawFrame(*image.RGBA)`. `DrawFrame` calls `time.Now()` once per frame and passes it to the scheduler, rules and pages.
- **Weather config** stays required, but a failed fetch is no longer fatal; the weather pages skip until data arrives.
- **Calendar.** `GetNextEvent` and `Event.Until` become functions of `now` instead of reading the real clock.
- **Media snapshot** keeps the configured player order, so `Playing()` still returns the first playing player in config order.
- **Slot list changing under the same rotation name** (for example the number of areas changes): the scheduler wraps the next index into the new list's length.
- **Leaving overnight.** The blank rotation has no slots, so the scheduler re-checks rules on the same back-off as an all-skipped rotation.

## Left to the builder

- Exact names of snapshot types and helper methods.
- Order of migration steps, as long as the display keeps working after each step.
- Whether agents get a shared `Start(ctx)` interface or keep their constructors starting goroutines, as long as all agent start-up happens in the one step above.
- The all-skipped back-off value.
