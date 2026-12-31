package prompt

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const helperEnv = "PROMPT_TEST_HELPER"

// The prompts read os.Stdin and may exit the process, so each case runs this
// test binary again and calls them from here.
func TestMain(m *testing.M) {
	switch helper := os.Getenv(helperEnv); helper {
	case "":
		os.Exit(m.Run())
	case "confirm":
		fmt.Printf("answer=%t\n", Confirm("Continue?"))
	case "two-confirms":
		first := Confirm("First?")
		fmt.Printf("answers=%t,%t\n", first, Confirm("Second?"))
	case "optional":
		fmt.Printf("answer=%q\n", Prompt("Fee?", `^\d*$`, "Invalid"))
	case "password":
		fmt.Printf("answer=%q\n", PromptPassword("Password?", `^.+$`, "Invalid"))
	case "password-optional":
		fmt.Printf("answer=%q\n", PromptPassword("Password?", `^.*$`, ""))
	default:
		fmt.Fprintf(os.Stderr, "unknown helper %q\n", helper)
		os.Exit(2)
	}
	os.Exit(0)
}

func TestPromptsWhenStdinEnds(t *testing.T) {
	tests := []struct {
		name     string
		helper   string
		input    string
		wantExit int
		want     string
	}{
		{name: "no input", helper: "confirm", wantExit: 1, want: "Could not read an answer"},
		{name: "only an invalid answer", helper: "confirm", input: "maybe\n", wantExit: 1, want: "Could not read an answer"},
		{name: "answer", helper: "confirm", input: "y\n", want: "answer=true"},
		{name: "answer without a newline", helper: "confirm", input: "y", want: "answer=true"},
		{name: "answers for two prompts", helper: "two-confirms", input: "y\nn\n", want: "answers=true,false"},
		{name: "optional prompt with blank line", helper: "optional", input: "\n", want: `answer=""`},
		{name: "optional prompt with no input", helper: "optional", wantExit: 1, want: "Could not read an answer"},
		{name: "optional prompt with invalid answer then EOF", helper: "optional", input: "maybe\n", wantExit: 1, want: "Could not read an answer"},
		{name: "optional prompt with scanner error", helper: "optional", input: strings.Repeat("a", bufio.MaxScanTokenSize+1), wantExit: 1, want: "Could not read an answer"},
		{name: "password without a terminal", helper: "password", wantExit: 1, want: "Could not read an answer"},
		{name: "optional password without a terminal", helper: "password-optional", wantExit: 1, want: "Could not read an answer"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// The timeout is what catches a prompt that loops forever
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0])
			cmd.Env = append(os.Environ(), helperEnv+"="+test.helper)
			cmd.Stdin = strings.NewReader(test.input)

			// Keep only the start of the output: a looping prompt prints without end
			output := &headWriter{}
			cmd.Stdout = output
			cmd.Stderr = output
			err := cmd.Run()

			if ctx.Err() != nil {
				t.Fatal("prompt did not return after stdin ended")
			}
			exitCode := 0
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				exitCode = exitErr.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if exitCode != test.wantExit {
				t.Errorf("exit code = %d, want %d", exitCode, test.wantExit)
			}
			if !strings.Contains(string(output.data), test.want) {
				t.Errorf("output %q does not contain %q", output.data, test.want)
			}
		})
	}
}

type headWriter struct{ data []byte }

func (w *headWriter) Write(p []byte) (int, error) {
	if room := 4096 - len(w.data); room > 0 {
		w.data = append(w.data, p[:min(room, len(p))]...)
	}
	return len(p), nil
}

func TestPromptFollowsReplacedStdin(t *testing.T) {
	withStdin := func(t *testing.T, input string) {
		t.Helper()
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.WriteString(input); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		prev := os.Stdin
		os.Stdin = r
		t.Cleanup(func() {
			os.Stdin = prev
			_ = r.Close()
		})
	}

	t.Run("first pipe with two buffered answers", func(t *testing.T) {
		withStdin(t, "y\nn\n")
		if !Confirm("First?") {
			t.Fatal("expected first Confirm to return true")
		}
		if Confirm("Second?") {
			t.Fatal("expected second Confirm to return false")
		}
	})

	t.Run("second pipe reinitializes scanner", func(t *testing.T) {
		withStdin(t, "y\n")
		if !Confirm("Third?") {
			t.Fatal("expected Confirm on replaced os.Stdin to return true")
		}
	})
}
