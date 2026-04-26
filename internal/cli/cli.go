package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mojomast/hysteron/internal/hysteron"
)

func Run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		usage(stdout)
		return nil
	}
	switch args[0] {
	case "demo":
		return runDemo(args[1:], stdout)
	case "analyze":
		return runAnalyze(args[1:], stdout)
	case "report":
		return runReport(args[1:], stdout)
	case "sample":
		return runSample(args[1:], stdout)
	default:
		usage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage(w io.Writer) {
	fmt.Fprintln(w, `Hysteron models decision hysteresis: residual load, recovery thresholds, minor loops, and return-point memory.

Usage:
  hysteron demo
  hysteron sample [-format json|csv]
  hysteron analyze [-input path|-] [-format json|csv]
  hysteron report  [-input path|-] [-format json|csv]

Commands:
  demo     Analyze a built-in post-meeting loop check.
  sample   Print sample input for editing.
  analyze  Score one JSON object, a JSON array, or a CSV file and emit JSON analysis.
  report   Summarize weekly-style patterns across many checks.

CSV list fields use semicolons, e.g. residue_labels="foggy;replaying".`)
}

func runDemo(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		return err
	}
	return writeJSON(stdout, hysteron.Analyze(hysteron.DemoCheck()))
}

func runSample(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("sample", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	format := fs.String("format", "json", "json or csv")
	if err := fs.Parse(args); err != nil {
		return err
	}
	c := hysteron.DemoCheck()
	if strings.EqualFold(*format, "csv") {
		fmt.Fprintln(stdout, "timestamp,recent_load,residue_labels,reentry_target,capacity,demagnetizers,switch_count,stakes,outcome,notes,return_cue")
		fmt.Fprintf(stdout, "%s,%s,%s,%s,%s,%s,%d,%s,%s,%q,%q\n", c.Timestamp, c.RecentLoad, strings.Join(c.ResidueLabels, ";"), c.ReentryTarget, c.Capacity, strings.Join(c.Demagnetizers, ";"), c.SwitchCount, c.Stakes, c.Outcome, c.Notes, c.ReturnCue)
		return nil
	}
	return writeJSON(stdout, []hysteron.LoopCheck{c})
}

func runAnalyze(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	input := fs.String("input", "-", "input file path or - for stdin")
	format := fs.String("format", "json", "json or csv")
	if err := fs.Parse(args); err != nil {
		return err
	}
	checks, err := readChecks(*input, *format)
	if err != nil {
		return err
	}
	analyses := hysteron.AnalyzeMany(checks)
	if len(analyses) == 1 {
		return writeJSON(stdout, analyses[0])
	}
	return writeJSON(stdout, analyses)
}

func runReport(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	input := fs.String("input", "-", "input file path or - for stdin")
	format := fs.String("format", "json", "json or csv")
	if err := fs.Parse(args); err != nil {
		return err
	}
	checks, err := readChecks(*input, *format)
	if err != nil {
		return err
	}
	return writeJSON(stdout, hysteron.PatternReport(checks))
}

func readChecks(path, format string) ([]hysteron.LoopCheck, error) {
	var data []byte
	var err error
	if path == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("input is empty")
	}
	switch strings.ToLower(format) {
	case "json":
		return decodeJSONBytes(data)
	case "csv":
		return hysteron.DecodeCSV(bytes.NewReader(data))
	default:
		return nil, fmt.Errorf("unsupported format %q", format)
	}
}

func decodeJSONBytes(data []byte) ([]hysteron.LoopCheck, error) {
	var list []hysteron.LoopCheck
	if err := json.Unmarshal(data, &list); err == nil {
		return list, nil
	}
	var one hysteron.LoopCheck
	if err := json.Unmarshal(data, &one); err != nil {
		return nil, err
	}
	return []hysteron.LoopCheck{one}, nil
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
