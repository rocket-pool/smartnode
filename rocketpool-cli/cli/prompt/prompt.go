package prompt

// Creating this package to avoid import cycles that often happen when using the cli package

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/term"

	"github.com/rocket-pool/smartnode/rocketpool-cli/cli/color"
)

// Shared by every prompt: a new scanner per prompt would drop what the previous one had already
// buffered, such as the answers to the next prompts when they are piped in.
// Reinitialized if os.Stdin is replaced (for example in tests).
var (
	scanner       *bufio.Scanner
	scannerSource *os.File
)

func stdinScanner() *bufio.Scanner {
	if scanner == nil || scannerSource != os.Stdin {
		scannerSource = os.Stdin
		scanner = bufio.NewScanner(os.Stdin)
	}
	return scanner
}

// Prompt for user input
func Prompt(initialPrompt string, expectedFormat string, incorrectFormatPrompt string) string {

	// Print initial prompt
	fmt.Println(initialPrompt)

	// Get valid user input
	s := stdinScanner()
	format := regexp.MustCompile(expectedFormat)
	for {
		// Once stdin is exhausted or errors, every further Scan fails, so asking again would loop forever
		if !s.Scan() {
			exitNoInput(s.Err())
		}
		if format.MatchString(s.Text()) {
			break
		}
		fmt.Println("")
		fmt.Println(incorrectFormatPrompt)
	}
	fmt.Println("")

	// Return user input
	return s.Text()

}

// PromptPassword reads a password from the terminal without echoing it.
func PromptPassword(initialPrompt string, expectedFormat string, incorrectFormatPrompt string) string {
	fmt.Println(initialPrompt)

	format := regexp.MustCompile(expectedFormat)
	for {
		bytes, err := term.ReadPassword(syscall.Stdin)
		if err != nil {
			// Retrying can only help if there is a terminal to read from
			if !term.IsTerminal(syscall.Stdin) {
				exitNoInput(err)
			}
			fmt.Println(fmt.Errorf("Could not read password: %w", err))
			continue
		}

		input := string(bytes)
		if format.MatchString(input) {
			fmt.Println("")
			return input
		}

		fmt.Println("")
		fmt.Println(incorrectFormatPrompt)
	}
}

// Give up on a prompt that can no longer be answered
func exitNoInput(err error) {
	if err == nil {
		err = io.EOF
	}
	fmt.Fprintf(os.Stderr, "Could not read an answer from stdin (%s). Run the command in an interactive terminal, or pass --yes if it supports it.\n", err)
	os.Exit(1)
}

// Prompt for confirmation
func Confirm(fmtStr string, args ...any) bool {
	initialPrompt := fmt.Sprintf(fmtStr, args...)
	response := Prompt(fmt.Sprintf("%s [y/n]", initialPrompt), "(?i)^(y|yes|n|no)$", "Please answer 'y' or 'n'")
	return (strings.ToLower(response[:1]) == "y")
}

// Declined returns true if the user did not pre-approve with the `yes` flag
// and declined the interactive confirmation prompt.
func Declined(yes bool, fmtStr string, args ...any) bool {
	return !yes && !Confirm(fmtStr, args...)
}

func confirmColor(colorFunc func(string) string, fmtStr string, args ...any) bool {
	initialPrompt := fmt.Sprintf(fmtStr, args...)
	response := Prompt(fmt.Sprintf("%s [y/n]", colorFunc(initialPrompt)), "(?i)^(y|yes|n|no)$", "Please answer 'y' or 'n'")
	return (strings.ToLower(response[:1]) == "y")
}

func ConfirmRed(fmtStr string, args ...any) bool {
	return confirmColor(color.Red, fmtStr, args...)
}

func ConfirmYellow(fmtStr string, args ...any) bool {
	return confirmColor(color.Yellow, fmtStr, args...)
}

// Prompt for 'I agree' confirmation (used on important questions to avoid a quick 'y' response from the user)
func ConfirmWithIAgree(fmtStr string, args ...any) bool {
	initialPrompt := fmt.Sprintf(fmtStr, args...)
	response := Prompt(fmt.Sprintf("%s [Type 'I agree' or 'n']", initialPrompt), "(?i)^(i agree|n|no)$", "Please answer 'I agree' or 'n'")
	return (len(response) == 7 && strings.ToLower(response[:7]) == "i agree")
}

// Prompt for user selection
func Select(initialPrompt string, options []string) (int, string) {

	// Get prompt
	prompt := initialPrompt
	for i, option := range options {
		prompt += fmt.Sprintf("\n%d: %s", (i + 1), option)
	}

	// Get expected response format
	optionNumbers := []string{}
	for i := range options {
		optionNumbers = append(optionNumbers, strconv.Itoa(i+1))
	}
	expectedFormat := fmt.Sprintf("^(%s)$", strings.Join(optionNumbers, "|"))

	// Prompt user
	response := Prompt(prompt, expectedFormat, "Please enter a number corresponding to an option")

	// Get selected option
	index, _ := strconv.Atoi(response)
	selectedIndex := index - 1
	selectedOption := options[selectedIndex]

	// Return
	return selectedIndex, selectedOption

}

// Prompts the user to verify that there is nobody looking over their shoulder before printing sensitive information.
func ConfirmSecureSession(warning string) bool {
	if !Confirm("%s\nAre you sure you want to continue?", color.Yellow(warning)) {
		fmt.Println("Cancelled.")
		return false
	}

	return true
}
