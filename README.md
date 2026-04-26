# Hysteron

Hysteron is a local-first Go CLI for modeling **decision hysteresis**: the path-dependent lag between a previous load and the next decision. It translates material hysteresis ideas into practical transition support:

- **Remanence**: residual pull from the previous context.
- **Coercivity**: minimum recovery input needed before a genuine reorientation.
- **Readiness**: whether the next choice is inside a reversible low-cost region.
- **Minor loops**: repeated half-switches, tab cycling, or plan rewriting without closure.
- **Return-point memory**: a compact cue that makes later re-entry cheaper.

The tool is deterministic, inspectable, standard-library Go, and stores nothing unless you redirect output yourself.

## Install / build

```sh
cd ~/builds/hysteron
export PATH="$HOME/go/bin:$PATH"
go build -o hysteron .
```

Run tests:

```sh
export PATH="$HOME/go/bin:$PATH"
go test ./...
```

## Commands

```sh
hysteron demo
hysteron sample [-format json|csv]
hysteron analyze [-input path|-] [-format json|csv]
hysteron report  [-input path|-] [-format json|csv]
```

### Demo

```sh
./hysteron demo
```

Prints a JSON analysis for a built-in post-meeting loop check, including scores, profile, recommendation, return-point card, and threshold explanation.

### Generate sample input

```sh
./hysteron sample -format json > checks.json
./hysteron sample -format csv  > checks.csv
```

Edit the generated file, then analyze it.

### Analyze JSON

Input may be one object or an array:

```json
[
  {
    "timestamp": "2026-04-25T20:00:00Z",
    "recent_load": "meeting",
    "residue_labels": ["replaying", "foggy", "decision-averse"],
    "reentry_target": "communication",
    "capacity": "can write notes only",
    "demagnetizers": ["closure note", "five-minute walk", "silence"],
    "switch_count": 3,
    "stakes": "moderately costly",
    "outcome": "ready",
    "notes": "kept rewriting the same reply draft",
    "return_cue": "Open the reply draft and write only the first factual sentence."
  }
]
```

Run:

```sh
./hysteron analyze -input checks.json -format json
```

### Analyze CSV

CSV headers:

```csv
timestamp,recent_load,residue_labels,reentry_target,capacity,demagnetizers,switch_count,stakes,outcome,notes,return_cue
2026-04-25T20:00:00Z,meeting,foggy;replaying,communication,can write notes only,closure note;silence,3,moderately costly,ready,"rewriting the same draft","open draft and write first sentence"
```

List fields (`residue_labels`, `demagnetizers`) use semicolons.

Run:

```sh
./hysteron analyze -input checks.csv -format csv
```

### Weekly-style pattern report

Use multiple checks to summarize high-residue loads and demagnetizer reliability:

```sh
./hysteron report -input checks.json -format json
./hysteron report -input checks.csv -format csv
```

The report includes total checks, average remanence/coercivity, highest-residue loads, minor-loop episode count, defer-stop recommendation count, and outcome stats for each demagnetizer.

## Input vocabulary

Hysteron accepts free text, but these values have calibrated rule weights.

### Recent load

`meeting`, `conflict`, `deep work`, `errands`, `social event`, `admin`, `travel`, `caregiving`, `study`, `creative work`, `scrolling`, `unknown`

### Residue labels

`replaying`, `irritated`, `foggy`, `keyed-up`, `overfull`, `decision-averse`, `guilty`, `fragmented`, `still curious`, `physically tired`, `neutral`

### Re-entry target

`same task`, `new task`, `household chore`, `communication`, `money decision`, `food decision`, `rest`, `sleep`, `social repair`

### Capacity

`can choose now`, `can do defaults only`, `can write notes only`, `cannot decide`, `needs external help`

### Stakes

`reversible`, `moderately costly`, `irreversible/high-stakes`

### Outcome

Optional for reports: `ready`, `calmer but not ready`, `still stuck`, `worse`, `deferred safely`

## Profiles and recommendation families

- `reversible`: proceed with a low-stakes/default choice.
- `remanent`: use a domain-settle reset before a micro-decision.
- `high-coercivity`: use a closure pulse and body/environment reset before trying again.
- `minor-looping`: choose one target, create return cards for others, and block switching briefly.
- `saturated`: stop adding choices; reduce load before retrying.
- `return-ready`: use the return cue and attempt only a two-minute re-entry.
- `defer-stop`: explicitly postpone high-stakes or saturated decisions and preserve a return point.

## Development notes

- `main.go` is intentionally thin; CLI handling lives in `internal/cli` and scoring/reporting logic lives in `internal/hysteron`.
- The rules are transparent and deterministic; no network service, account, LLM, or database is required.
- Build artifacts are ignored via `/.gitignore` entry `/hysteron`, while source package directories remain tracked.
