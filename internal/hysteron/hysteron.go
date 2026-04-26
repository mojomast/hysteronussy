package hysteron

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// LoopCheck is a quick local snapshot of the transition from one context to the next.
type LoopCheck struct {
	Timestamp     string   `json:"timestamp"`
	RecentLoad    string   `json:"recent_load"`
	ResidueLabels []string `json:"residue_labels"`
	ReentryTarget string   `json:"reentry_target"`
	Capacity      string   `json:"capacity"`
	Demagnetizers []string `json:"demagnetizers"`
	SwitchCount   int      `json:"switch_count"`
	Stakes        string   `json:"stakes"`
	Outcome       string   `json:"outcome,omitempty"`
	Notes         string   `json:"notes,omitempty"`
	ReturnCue     string   `json:"return_cue,omitempty"`
}

type Scores struct {
	Remanence      int  `json:"remanence"`
	Coercivity     int  `json:"coercivity"`
	Readiness      int  `json:"readiness"`
	SaturationRisk int  `json:"saturation_risk"`
	MinorLoop      bool `json:"minor_loop"`
}

type LoopProfile string

const (
	ProfileReversible     LoopProfile = "reversible"
	ProfileRemanent       LoopProfile = "remanent"
	ProfileHighCoercivity LoopProfile = "high-coercivity"
	ProfileSaturated      LoopProfile = "saturated"
	ProfileMinorLooping   LoopProfile = "minor-looping"
	ProfileReturnReady    LoopProfile = "return-ready"
	ProfileDeferStop      LoopProfile = "defer-stop"
)

type Intervention struct {
	Name                         string   `json:"name"`
	Steps                        []string `json:"steps"`
	Mechanism                    string   `json:"mechanism"`
	Intensity                    string   `json:"intensity"`
	EstimatedCoercivityReduction int      `json:"estimated_coercivity_reduction"`
	StopRule                     string   `json:"stop_rule"`
}

type ReturnPointCard struct {
	Target string `json:"target"`
	Cue    string `json:"cue"`
	Why    string `json:"why"`
}

type Analysis struct {
	Input          LoopCheck       `json:"input"`
	Scores         Scores          `json:"scores"`
	Profile        LoopProfile     `json:"profile"`
	Recommendation Intervention    `json:"recommendation"`
	ReturnPoint    ReturnPointCard `json:"return_point"`
	Why            []string        `json:"why"`
}

type PatternSummary struct {
	TotalChecks              int                     `json:"total_checks"`
	AverageRemanence         float64                 `json:"average_remanence"`
	AverageCoercivity        float64                 `json:"average_coercivity"`
	HighestResidueLoads      []LoadResidue           `json:"highest_residue_loads"`
	DemagnetizerOutcomes     map[string]OutcomeStats `json:"demagnetizer_outcomes"`
	MinorLoopEpisodes        int                     `json:"minor_loop_episodes"`
	DeferStopRecommendations int                     `json:"defer_stop_recommendations"`
}

type LoadResidue struct {
	Load             string  `json:"load"`
	AverageRemanence float64 `json:"average_remanence"`
	Count            int     `json:"count"`
}

type OutcomeStats struct {
	Used        int `json:"used"`
	Ready       int `json:"ready"`
	Deferred    int `json:"deferred_safely"`
	Worse       int `json:"worse"`
	Reliability int `json:"reliability_percent"`
}

var residueWeight = map[string]int{
	"neutral": 0, "still curious": 1, "physically tired": 2,
	"foggy": 3, "fragmented": 3, "decision-averse": 4, "overfull": 4,
	"replaying": 4, "keyed-up": 4, "irritated": 5, "guilty": 3,
}

var loadWeight = map[string]int{
	"unknown": 2, "admin": 2, "study": 3, "creative work": 3, "scrolling": 3,
	"meeting": 4, "deep work": 4, "errands": 4, "social event": 4,
	"travel": 5, "caregiving": 5, "conflict": 6,
}

var capacityPenalty = map[string]int{
	"can choose now":       0,
	"can do defaults only": 2,
	"can write notes only": 4,
	"cannot decide":        6,
	"needs external help":  7,
}

func Analyze(c LoopCheck) Analysis {
	normalize(&c)
	remanence := scoreRemanence(c)
	coercivity := scoreCoercivity(c, remanence)
	saturation := saturationRisk(c, remanence, coercivity)
	minor := DetectMinorLoop(c)
	readiness := clamp(100-(remanence*6+coercivity*4+saturation*5), 0, 100)
	scores := Scores{Remanence: remanence, Coercivity: coercivity, Readiness: readiness, SaturationRisk: saturation, MinorLoop: minor}
	profile := classify(c, scores)
	intervention := prescribe(c, scores, profile)
	returnPoint := makeReturnPoint(c, profile)
	why := explain(c, scores, profile)
	return Analysis{Input: c, Scores: scores, Profile: profile, Recommendation: intervention, ReturnPoint: returnPoint, Why: why}
}

func AnalyzeMany(checks []LoopCheck) []Analysis {
	out := make([]Analysis, len(checks))
	for i, c := range checks {
		out[i] = Analyze(c)
	}
	return out
}

func scoreRemanence(c LoopCheck) int {
	score := loadWeight[c.RecentLoad]
	for _, r := range c.ResidueLabels {
		score += residueWeight[r]
	}
	if c.SwitchCount > 0 {
		score += min(c.SwitchCount, 8)
	}
	return clamp(score, 0, 20)
}

func scoreCoercivity(c LoopCheck, rem int) int {
	score := rem/2 + capacityPenalty[c.Capacity]
	switch c.Stakes {
	case "moderately costly":
		score += 2
	case "irreversible/high-stakes":
		score += 5
	}
	if hasAny(c.ResidueLabels, "physically tired", "overfull", "decision-averse") {
		score += 2
	}
	if len(c.Demagnetizers) == 0 {
		score += 2
	}
	return clamp(score, 0, 20)
}

func saturationRisk(c LoopCheck, rem, co int) int {
	risk := 0
	if c.Capacity == "cannot decide" {
		risk += 5
	}
	if c.Capacity == "needs external help" {
		risk += 6
	}
	if c.SwitchCount >= 5 {
		risk += 3
	}
	if c.Stakes == "irreversible/high-stakes" {
		risk += 3
	}
	if c.Outcome == "worse" {
		risk += 4
	}
	if rem >= 14 {
		risk += 2
	}
	if co >= 14 {
		risk += 2
	}
	return clamp(risk, 0, 20)
}

func DetectMinorLoop(c LoopCheck) bool {
	if c.SwitchCount >= 4 {
		return true
	}
	text := strings.ToLower(c.Notes)
	markers := []string{"tab cycling", "rewriting", "half-switch", "half switch", "without action", "same list"}
	for _, m := range markers {
		if strings.Contains(text, m) {
			return true
		}
	}
	return false
}

func classify(c LoopCheck, s Scores) LoopProfile {
	if s.SaturationRisk >= 8 || (c.Stakes == "irreversible/high-stakes" && s.Readiness < 45) {
		return ProfileDeferStop
	}
	if s.SaturationRisk >= 6 || s.Remanence >= 17 {
		return ProfileSaturated
	}
	if s.MinorLoop {
		return ProfileMinorLooping
	}
	if s.Coercivity >= 13 {
		return ProfileHighCoercivity
	}
	if s.Remanence >= 8 {
		return ProfileRemanent
	}
	if c.ReturnCue != "" || c.ReentryTarget == "same task" {
		return ProfileReturnReady
	}
	return ProfileReversible
}

func prescribe(c LoopCheck, s Scores, p LoopProfile) Intervention {
	switch p {
	case ProfileDeferStop, ProfileSaturated:
		return Intervention{"Defer-stop", []string{"Do not force the decision now.", "Write a return-point card with the next visible cue.", "Choose a safe default or postponement template.", "Use food/water, silence, or ask-a-person if available before retrying."}, "Saturation/high stakes mean another choice is likely to add residue rather than clarity.", "high", 8, "Retry only when readiness is at least 60 or the stakes are reduced."}
	case ProfileMinorLooping:
		return Intervention{"Minor-loop breaker", []string{"Pick one target for the next ten minutes.", "Leave return cards for all other open contexts.", "Close unrelated tabs or clear one surface.", "Block switching until the timer ends."}, "Repeated half-switches are a minor loop; a boundary dissipates switching loss.", "medium", 6, "If you switch twice more, stop and defer rather than replanning."}
	case ProfileHighCoercivity:
		return Intervention{"Closure pulse", []string{"Write: what happened, what remains, first next cue.", "Take a five-minute walk or body reset.", "Attempt only the smallest reversible next action."}, "High coercivity needs explicit demagnetization before re-entry.", "medium", 7, "If the first next cue is still unclear, make a return card and defer."}
	case ProfileRemanent:
		return Intervention{"Domain settle", []string{"Name the previous context residue in one sentence.", "Clear one surface or close unrelated tabs.", "Start with a reversible micro-decision."}, "Moderate remanence can often be reduced by naming and environmental reset.", "low", 4, "Stop if irritation, fog, or replaying increases."}
	case ProfileReturnReady:
		return Intervention{"Return-point re-entry", []string{"Read the return cue.", "Do the first two-minute action only.", "Then reassess readiness before expanding scope."}, "A clean cue lowers reorientation cost for the previous task.", "low", 3, "If the cue does not restore orientation within two minutes, write a clearer card."}
	default:
		return Intervention{"Reversible choice", []string{"Proceed with a low-stakes choice.", "Prefer a default option over optimization.", "Leave a short note if you stop."}, "Low remanence and low coercivity are inside the reversible region.", "low", 2, "Escalate to a closure pulse if residue rises."}
	}
}

func makeReturnPoint(c LoopCheck, p LoopProfile) ReturnPointCard {
	cue := c.ReturnCue
	if cue == "" {
		cue = fmt.Sprintf("Resume %s by naming the next visible action after %s.", c.ReentryTarget, c.RecentLoad)
	}
	why := "Return-point memory reduces future re-entry friction after stopping or switching."
	if p == ProfileReversible {
		why = "Even reversible choices are safer when the next cue is explicit."
	}
	return ReturnPointCard{Target: c.ReentryTarget, Cue: cue, Why: why}
}

func explain(c LoopCheck, s Scores, p LoopProfile) []string {
	why := []string{fmt.Sprintf("Profile %q chosen from remanence=%d, coercivity=%d, readiness=%d, saturation_risk=%d.", p, s.Remanence, s.Coercivity, s.Readiness, s.SaturationRisk)}
	if s.MinorLoop {
		why = append(why, "Minor-loop detector fired because switch count or notes indicate repeated unresolved switching.")
	}
	if c.Stakes == "irreversible/high-stakes" {
		why = append(why, "High-stakes decisions use stricter readiness thresholds and prefer safe deferral under saturation.")
	}
	if len(c.ResidueLabels) > 0 {
		why = append(why, "Residue labels create remanence: stopping the prior load is not the same as being recovered.")
	}
	return why
}

func PatternReport(checks []LoopCheck) PatternSummary {
	analyses := AnalyzeMany(checks)
	var remTotal, coTotal int
	loads := map[string][]int{}
	demag := map[string]*OutcomeStats{}
	var minor, deferStops int
	for _, a := range analyses {
		remTotal += a.Scores.Remanence
		coTotal += a.Scores.Coercivity
		loads[a.Input.RecentLoad] = append(loads[a.Input.RecentLoad], a.Scores.Remanence)
		if a.Scores.MinorLoop {
			minor++
		}
		if a.Profile == ProfileDeferStop {
			deferStops++
		}
		for _, d := range a.Input.Demagnetizers {
			st := demag[d]
			if st == nil {
				st = &OutcomeStats{}
				demag[d] = st
			}
			st.Used++
			switch a.Input.Outcome {
			case "ready":
				st.Ready++
			case "deferred safely":
				st.Deferred++
			case "worse":
				st.Worse++
			}
		}
	}
	top := make([]LoadResidue, 0, len(loads))
	for load, vals := range loads {
		top = append(top, LoadResidue{Load: load, AverageRemanence: avgInts(vals), Count: len(vals)})
	}
	sortLoadResidue(top)
	if len(top) > 5 {
		top = top[:5]
	}
	outcomes := map[string]OutcomeStats{}
	for k, v := range demag {
		good := v.Ready + v.Deferred
		if v.Used > 0 {
			v.Reliability = int(float64(good) / float64(v.Used) * 100)
		}
		outcomes[k] = *v
	}
	den := max(1, len(checks))
	return PatternSummary{TotalChecks: len(checks), AverageRemanence: float64(remTotal) / float64(den), AverageCoercivity: float64(coTotal) / float64(den), HighestResidueLoads: top, DemagnetizerOutcomes: outcomes, MinorLoopEpisodes: minor, DeferStopRecommendations: deferStops}
}

func DecodeJSON(r io.Reader) ([]LoopCheck, error) {
	var list []LoopCheck
	dec := json.NewDecoder(r)
	if err := dec.Decode(&list); err == nil {
		return list, nil
	}
	if seeker, ok := r.(io.Seeker); ok {
		seeker.Seek(0, io.SeekStart)
	} else {
		return nil, fmt.Errorf("JSON must be an array when reading from non-seekable input")
	}
	var one LoopCheck
	if err := json.NewDecoder(r).Decode(&one); err != nil {
		return nil, err
	}
	return []LoopCheck{one}, nil
}

func DecodeCSV(r io.Reader) ([]LoopCheck, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	recs, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 {
		return nil, nil
	}
	head := map[string]int{}
	for i, h := range recs[0] {
		head[strings.ToLower(strings.TrimSpace(h))] = i
	}
	var out []LoopCheck
	for _, row := range recs[1:] {
		get := func(name string) string {
			if i, ok := head[name]; ok && i < len(row) {
				return strings.TrimSpace(row[i])
			}
			return ""
		}
		sw, _ := strconv.Atoi(get("switch_count"))
		out = append(out, LoopCheck{Timestamp: get("timestamp"), RecentLoad: get("recent_load"), ResidueLabels: splitList(get("residue_labels")), ReentryTarget: get("reentry_target"), Capacity: get("capacity"), Demagnetizers: splitList(get("demagnetizers")), SwitchCount: sw, Stakes: get("stakes"), Outcome: get("outcome"), Notes: get("notes"), ReturnCue: get("return_cue")})
	}
	return out, nil
}

func DemoCheck() LoopCheck {
	return LoopCheck{Timestamp: time.Now().Format(time.RFC3339), RecentLoad: "meeting", ResidueLabels: []string{"replaying", "foggy", "decision-averse"}, ReentryTarget: "communication", Capacity: "can write notes only", Demagnetizers: []string{"closure note", "five-minute walk", "silence"}, SwitchCount: 3, Stakes: "moderately costly", Notes: "kept rewriting the same reply draft", ReturnCue: "Open the reply draft and write only the first factual sentence."}
}

func normalize(c *LoopCheck) {
	c.RecentLoad = norm(c.RecentLoad, "unknown")
	c.ReentryTarget = norm(c.ReentryTarget, "new task")
	c.Capacity = norm(c.Capacity, "can choose now")
	c.Stakes = norm(c.Stakes, "reversible")
	c.Outcome = norm(c.Outcome, "")
	for i := range c.ResidueLabels {
		c.ResidueLabels[i] = norm(c.ResidueLabels[i], "")
	}
	for i := range c.Demagnetizers {
		c.Demagnetizers[i] = norm(c.Demagnetizers[i], "")
	}
}

func norm(s, fallback string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return fallback
	}
	return s
}
func splitList(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	f := strings.FieldsFunc(s, func(r rune) bool { return r == ';' || r == '|' })
	out := []string{}
	for _, x := range f {
		x = norm(x, "")
		if x != "" {
			out = append(out, x)
		}
	}
	return out
}
func hasAny(xs []string, vals ...string) bool {
	set := map[string]bool{}
	for _, x := range xs {
		set[x] = true
	}
	for _, v := range vals {
		if set[v] {
			return true
		}
	}
	return false
}
func clamp(n, lo, hi int) int {
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func avgInts(xs []int) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := 0
	for _, x := range xs {
		s += x
	}
	return float64(s) / float64(len(xs))
}
func sortLoadResidue(xs []LoadResidue) {
	for i := 0; i < len(xs); i++ {
		for j := i + 1; j < len(xs); j++ {
			if xs[j].AverageRemanence > xs[i].AverageRemanence {
				xs[i], xs[j] = xs[j], xs[i]
			}
		}
	}
}
