package log

import (
	"bytes"
	"encoding/json"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/fatih/color"
)

// Captures the standard logger's output and restores the default settings
// afterwards.
func capture(t *testing.T) *bytes.Buffer {
	t.Helper()
	buf := new(bytes.Buffer)
	oldOut, oldFlags, oldPrefix, oldNoColor := log.Writer(), log.Flags(), log.Prefix(), color.NoColor
	log.SetOutput(buf)
	log.SetFlags(0)
	color.NoColor = false
	t.Cleanup(func() {
		log.SetOutput(oldOut)
		log.SetFlags(oldFlags)
		log.SetPrefix(oldPrefix)
		color.NoColor = oldNoColor
		jsonOut.Store(nil)
		minLevel.Store(int32(LevelInfo))
	})
	return buf
}

func TestTextOutputUnchanged(t *testing.T) {
	buf := capture(t)
	if err := Configure(FormatText, "info"); err != nil {
		t.Fatal(err)
	}
	l := NewColorLogger(color.FgHiGreen)
	l.Print("a", 1)
	l.Println("b")
	l.Printf("c %d", 2)
	l.Printlnf("d %d\n", 3)
	l.Errorlnf("e %d", 4)

	// What the logger wrote before levels existed
	c := color.New(color.FgHiGreen)
	want := new(bytes.Buffer)
	log.SetOutput(want)
	log.Print(c.SprintFunc()("a", 1))
	log.Println(c.SprintFunc()("b"))
	log.Print(c.SprintfFunc()("c %d", 2))
	log.Println(c.SprintfFunc()("d %d\n", 3))
	log.Println(c.SprintfFunc()("e %d", 4))

	if buf.String() != want.String() {
		t.Fatalf("text output changed:\n got %q\nwant %q", buf.String(), want.String())
	}
	if !strings.Contains(buf.String(), "\x1b[") {
		t.Fatal("expected ANSI colour codes in text output")
	}
}

func TestLevelsFromColor(t *testing.T) {
	for attr, want := range map[color.Attribute]Level{
		color.FgRed:     LevelError,
		color.FgHiRed:   LevelWarn,
		color.FgHiWhite: LevelInfo,
		0:               LevelInfo,
	} {
		if got := NewColorLogger(attr).Level; got != want {
			t.Errorf("colour %d: level %s, want %s", attr, got, want)
		}
	}
}

func TestLevelFilter(t *testing.T) {
	buf := capture(t)
	if err := Configure(FormatText, "warn"); err != nil {
		t.Fatal(err)
	}
	info := NewColorLogger(color.FgHiWhite)
	errLog := NewColorLogger(color.FgRed)
	info.Println("dropped")
	info.Warnlnf("kept warn")
	info.Errorlnf("kept error")
	errLog.Println("kept red")
	got := buf.String()
	if strings.Contains(got, "dropped") {
		t.Errorf("info line was not filtered: %q", got)
	}
	for _, s := range []string{"kept warn", "kept error", "kept red"} {
		if !strings.Contains(got, s) {
			t.Errorf("missing %q in %q", s, got)
		}
	}
}

type entry struct {
	Time  string `json:"time"`
	Level string `json:"level"`
	Task  string `json:"task"`
	Msg   string `json:"msg"`
}

func decode(t *testing.T, buf *bytes.Buffer) []entry {
	t.Helper()
	var entries []entry
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		var e entry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("not a JSON line: %q (%v)", line, err)
		}
		if _, err := time.Parse(time.RFC3339Nano, e.Time); err != nil {
			t.Fatalf("bad time %q: %v", e.Time, err)
		}
		entries = append(entries, e)
	}
	return entries
}

func TestJSONOutput(t *testing.T) {
	buf := capture(t)
	if err := Configure(FormatJSON, "info"); err != nil {
		t.Fatal(err)
	}
	task := NewTaskLogger(color.FgHiGreen, "distribute-minipools")
	errLog := NewColorLogger(color.FgRed)
	task.Printlnf("Distributing %s", color.YellowString("0x01"))
	task.Println("") // spacer lines are dropped
	task.Warnlnf("WARNING: two\nlines\n")
	errLog.Println("boom")
	log.Printf("plain %d", 5) // standard library logger

	got := decode(t, buf)
	want := []entry{
		{Level: "info", Task: "distribute-minipools", Msg: "Distributing 0x01"},
		{Level: "warn", Task: "distribute-minipools", Msg: "WARNING: two\nlines"},
		{Level: "error", Msg: "boom"},
		{Level: "info", Msg: "plain 5"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d lines, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		got[i].Time = ""
		if got[i] != want[i] {
			t.Errorf("line %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
	if strings.Contains(buf.String(), "\x1b") {
		t.Errorf("ANSI codes in JSON output: %q", buf.String())
	}
}

func TestJSONLevelFilter(t *testing.T) {
	buf := capture(t)
	if err := Configure(FormatJSON, "error"); err != nil {
		t.Fatal(err)
	}
	l := NewColorLogger(color.FgHiWhite)
	l.Println("dropped")
	l.Warnlnf("dropped")
	log.Print("dropped")
	l.Errorlnf("kept")
	got := decode(t, buf)
	if len(got) != 1 || got[0].Msg != "kept" || got[0].Level != "error" {
		t.Fatalf("got %+v", got)
	}
}

func TestConfigureRejectsUnknownValues(t *testing.T) {
	capture(t)
	if err := Configure("xml", "info"); err == nil {
		t.Error("expected an error for an unknown format")
	}
	if err := Configure(FormatText, "debug"); err == nil {
		t.Error("expected an error for an unknown level")
	}
	if jsonOut.Load() != nil || Level(minLevel.Load()) != LevelInfo {
		t.Error("a rejected configuration changed the logger state")
	}
}
