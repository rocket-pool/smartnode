package main

import (
	"fmt"
	"regexp"
	"strings"
)

// A parsed evm tag, which looks like contract.method(arguments) or contract@Field.method(arguments).
// The second form reads from the address in another field, instead of from the network's only deployment.
type tag struct {
	contract     string
	addressField string
	method       string
	args         []argument
}

// An argument in a tag: the name of a field, or a literal
type argument struct {
	kind argumentKind
	// The name of the field, the contents of the string, or the literal as written
	text string
}

type argumentKind int

const (
	fieldArgument argumentKind = iota
	stringArgument
	integerArgument
	boolArgument
)

var (
	tagPattern     = regexp.MustCompile(`^(\w+)(?:@(\w+))?\.(\w+)\((.*)\)$`)
	integerPattern = regexp.MustCompile(`^-?[0-9]+$`)
	namePattern    = regexp.MustCompile(`^[\pL_][\pL_\p{Nd}]*$`)
)

func parseTag(text string) (tag, error) {
	match := tagPattern.FindStringSubmatch(text)
	if match == nil {
		return tag{}, fmt.Errorf("invalid evm tag %q, want contract.method(arguments) or contract@Field.method(arguments)", text)
	}
	args, err := parseArguments(match[4])
	if err != nil {
		return tag{}, fmt.Errorf("invalid evm tag %q: %w", text, err)
	}
	return tag{contract: match[1], addressField: match[2], method: match[3], args: args}, nil
}

func parseArguments(text string) ([]argument, error) {
	var args []argument
	rest := strings.TrimSpace(text)
	if rest == "" {
		return nil, nil
	}
	for {
		var arg argument
		if quoted, ok := strings.CutPrefix(rest, "'"); ok {
			// Strings can contain commas, but have no escape sequences
			value, after, ok := strings.Cut(quoted, "'")
			if !ok {
				return nil, fmt.Errorf("unterminated string")
			}
			arg = argument{stringArgument, value}
			rest = strings.TrimSpace(after)
			if rest != "" && rest[0] != ',' {
				return nil, fmt.Errorf("unexpected %q after a string", rest)
			}
		} else {
			end := strings.IndexByte(rest, ',')
			if end < 0 {
				end = len(rest)
			}
			value := strings.TrimSpace(rest[:end])
			rest = rest[end:]
			switch {
			case integerPattern.MatchString(value):
				arg = argument{integerArgument, value}
			case value == "true" || value == "false":
				arg = argument{boolArgument, value}
			case namePattern.MatchString(value):
				arg = argument{fieldArgument, value}
			default:
				return nil, fmt.Errorf("invalid argument %q", value)
			}
		}
		args = append(args, arg)
		if rest == "" {
			return args, nil
		}
		rest = strings.TrimSpace(rest[1:])
	}
}
