package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunHelp(t *testing.T) {
	var out, errb bytes.Buffer
	if err := Run([]string{"help"}, &out, &errb); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Usage:") {
		t.Fatalf("help missing usage: %s", out.String())
	}
}

func TestRunDemoProducesAnalysisJSON(t *testing.T) {
	var out, errb bytes.Buffer
	if err := Run([]string{"demo"}, &out, &errb); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if got["profile"] == "" || got["scores"] == nil || got["recommendation"] == nil {
		t.Fatalf("incomplete analysis: %+v", got)
	}
}

func TestRunSampleCSV(t *testing.T) {
	var out, errb bytes.Buffer
	if err := Run([]string{"sample", "-format", "csv"}, &out, &errb); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if !strings.Contains(text, "recent_load") || !strings.Contains(text, "meeting") {
		t.Fatalf("bad csv sample: %s", text)
	}
}

func TestUnknownCommand(t *testing.T) {
	var out, errb bytes.Buffer
	if err := Run([]string{"bogus"}, &out, &errb); err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(errb.String(), "Usage:") {
		t.Fatalf("expected usage on stderr: %s", errb.String())
	}
}
