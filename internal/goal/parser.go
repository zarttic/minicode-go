package goal

import "strings"

// Command represents a parsed /goal subcommand.
type Command struct {
	Action    string // "set" | "pause" | "resume" | "clear" | "status" | ""
	Objective string // only populated for "set"
}

// Parse parses a raw input line beginning with "/goal".
// Returns nil if the input is not a /goal command.
//
//	/goal <objective>  => Action="set"
//	/goal pause        => Action="pause"
//	/goal resume       => Action="resume"
//	/goal clear        => Action="clear"
//	/goal status       => Action="status"
//	/goal              => Action="status" (show status when no args)
func Parse(input string) *Command {
	trimmed := strings.TrimSpace(input)
	if !strings.HasPrefix(trimmed, "/goal") {
		return nil
	}
	rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "/goal"))
	if rest == "" {
		return &Command{Action: "status"}
	}
	switch {
	case rest == "pause":
		return &Command{Action: "pause"}
	case rest == "resume":
		return &Command{Action: "resume"}
	case rest == "clear":
		return &Command{Action: "clear"}
	case rest == "status":
		return &Command{Action: "status"}
	default:
		return &Command{Action: "set", Objective: rest}
	}
}
