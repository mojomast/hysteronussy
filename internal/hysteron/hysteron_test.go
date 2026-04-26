package hysteron

import (
	"strings"
	"testing"
)

func TestAnalyzeProfilesTable(t *testing.T) {
	cases := []struct {
		name  string
		check LoopCheck
		want  LoopProfile
	}{
		{"low reversible", LoopCheck{RecentLoad: "admin", ResidueLabels: []string{"neutral"}, ReentryTarget: "food decision", Capacity: "can choose now", SwitchCount: 0, Stakes: "reversible"}, ProfileReversible},
		{"remanent", LoopCheck{RecentLoad: "meeting", ResidueLabels: []string{"replaying"}, ReentryTarget: "communication", Capacity: "can choose now", SwitchCount: 1, Stakes: "reversible"}, ProfileRemanent},
		{"minor loop", LoopCheck{RecentLoad: "admin", ResidueLabels: []string{"foggy"}, ReentryTarget: "new task", Capacity: "can do defaults only", SwitchCount: 5, Stakes: "reversible"}, ProfileMinorLooping},
		{"high coercivity", LoopCheck{RecentLoad: "deep work", ResidueLabels: []string{"physically tired", "decision-averse"}, ReentryTarget: "money decision", Capacity: "can write notes only", SwitchCount: 1, Stakes: "moderately costly", Demagnetizers: []string{"food/water"}}, ProfileHighCoercivity},
		{"defer stop high stakes", LoopCheck{RecentLoad: "conflict", ResidueLabels: []string{"irritated", "replaying", "keyed-up"}, ReentryTarget: "money decision", Capacity: "cannot decide", SwitchCount: 6, Stakes: "irreversible/high-stakes"}, ProfileDeferStop},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Analyze(tc.check)
			if got.Profile != tc.want {
				t.Fatalf("profile=%s want %s; scores=%+v", got.Profile, tc.want, got.Scores)
			}
		})
	}
}

func TestRemanenceIncreasesWithResidueAndSwitches(t *testing.T) {
	base := Analyze(LoopCheck{RecentLoad: "admin", ResidueLabels: []string{"neutral"}, Capacity: "can choose now", Stakes: "reversible"})
	heavy := Analyze(LoopCheck{RecentLoad: "conflict", ResidueLabels: []string{"irritated", "replaying"}, Capacity: "can choose now", SwitchCount: 3, Stakes: "reversible"})
	if heavy.Scores.Remanence <= base.Scores.Remanence {
		t.Fatalf("expected heavy remanence > base: %d <= %d", heavy.Scores.Remanence, base.Scores.Remanence)
	}
}

func TestCoercivityIncreasesWithStakesAndCapacity(t *testing.T) {
	low := Analyze(LoopCheck{RecentLoad: "meeting", ResidueLabels: []string{"foggy"}, Capacity: "can choose now", Stakes: "reversible", Demagnetizers: []string{"silence"}})
	high := Analyze(LoopCheck{RecentLoad: "meeting", ResidueLabels: []string{"foggy"}, Capacity: "cannot decide", Stakes: "irreversible/high-stakes"})
	if high.Scores.Coercivity <= low.Scores.Coercivity {
		t.Fatalf("expected coercivity increase: %d <= %d", high.Scores.Coercivity, low.Scores.Coercivity)
	}
}

func TestReadinessDropsUnderLoad(t *testing.T) {
	ready := Analyze(LoopCheck{RecentLoad: "admin", ResidueLabels: []string{"neutral"}, Capacity: "can choose now", Stakes: "reversible"})
	stuck := Analyze(LoopCheck{RecentLoad: "conflict", ResidueLabels: []string{"irritated", "overfull", "decision-averse"}, Capacity: "cannot decide", SwitchCount: 7, Stakes: "irreversible/high-stakes"})
	if stuck.Scores.Readiness >= ready.Scores.Readiness {
		t.Fatalf("expected readiness drop: %d >= %d", stuck.Scores.Readiness, ready.Scores.Readiness)
	}
}

func TestDetectMinorLoopByNotes(t *testing.T) {
	if !DetectMinorLoop(LoopCheck{Notes: "I keep tab cycling and rewriting the same list", SwitchCount: 1}) {
		t.Fatal("expected note markers to trigger minor loop")
	}
}

func TestReturnReadyWhenCuePresent(t *testing.T) {
	a := Analyze(LoopCheck{RecentLoad: "study", ResidueLabels: []string{"neutral"}, ReentryTarget: "new task", Capacity: "can choose now", Stakes: "reversible", ReturnCue: "Open notebook to page 4"})
	if a.Profile != ProfileReturnReady {
		t.Fatalf("profile=%s", a.Profile)
	}
	if a.ReturnPoint.Cue != "Open notebook to page 4" {
		t.Fatalf("cue not preserved: %q", a.ReturnPoint.Cue)
	}
}

func TestRecommendationFamilies(t *testing.T) {
	a := Analyze(LoopCheck{RecentLoad: "admin", ResidueLabels: []string{"foggy"}, Capacity: "can do defaults only", SwitchCount: 5, Stakes: "reversible"})
	if a.Recommendation.Name != "Minor-loop breaker" {
		t.Fatalf("got %q", a.Recommendation.Name)
	}
	if len(a.Recommendation.Steps) < 3 {
		t.Fatal("expected concrete steps")
	}
}

func TestDecodeCSV(t *testing.T) {
	csv := "timestamp,recent_load,residue_labels,reentry_target,capacity,demagnetizers,switch_count,stakes,outcome,notes,return_cue\n2026-01-01T00:00:00Z,meeting,foggy;replaying,communication,can write notes only,closure note;silence,3,moderately costly,ready,note,cue\n"
	checks, err := DecodeCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(checks) != 1 || checks[0].SwitchCount != 3 || len(checks[0].ResidueLabels) != 2 {
		t.Fatalf("bad decode: %+v", checks)
	}
}

func TestPatternReport(t *testing.T) {
	checks := []LoopCheck{
		{RecentLoad: "meeting", ResidueLabels: []string{"foggy"}, Capacity: "can choose now", Stakes: "reversible", Demagnetizers: []string{"closure note"}, Outcome: "ready"},
		{RecentLoad: "conflict", ResidueLabels: []string{"irritated", "replaying"}, Capacity: "cannot decide", SwitchCount: 6, Stakes: "irreversible/high-stakes", Demagnetizers: []string{"ask-a-person"}, Outcome: "deferred safely"},
	}
	report := PatternReport(checks)
	if report.TotalChecks != 2 {
		t.Fatalf("total=%d", report.TotalChecks)
	}
	if report.HighestResidueLoads[0].Load != "conflict" {
		t.Fatalf("top load=%+v", report.HighestResidueLoads)
	}
	if report.DemagnetizerOutcomes["closure note"].Reliability != 100 {
		t.Fatalf("bad reliability: %+v", report.DemagnetizerOutcomes)
	}
	if report.MinorLoopEpisodes != 1 {
		t.Fatalf("minor=%d", report.MinorLoopEpisodes)
	}
}

func TestDemoCheckAnalyzes(t *testing.T) {
	a := Analyze(DemoCheck())
	if a.Profile == "" || a.Scores.Remanence == 0 || a.ReturnPoint.Cue == "" {
		t.Fatalf("incomplete demo analysis: %+v", a)
	}
}
