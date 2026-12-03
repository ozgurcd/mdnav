package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/ozgurcd/mdnav"
	"github.com/ozgurcd/mdnav/internal/releasenotes"
)

const whatsnewUsage = `Usage: mdnav whatsnew [--since vX.Y.Z] [--json]

Prints the release notes shipped with this binary: the running release's
section, or, when the running version has none (a build between releases),
the unreleased changes and the latest release. --since prints every section
newer than vX.Y.Z, unreleased changes included.
`

// whatsnewOutput is the --json form.
type whatsnewOutput struct {
	Schema   string                 `json:"schema"`
	Version  string                 `json:"version"`
	Since    string                 `json:"since,omitempty"`
	Sections []releasenotes.Section `json:"sections"`
}

func whatsnew(args []string, notes []byte, running string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("mdnav whatsnew", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	since := fs.String("since", "", "")
	asJSON := fs.Bool("json", false, "")
	err := fs.Parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprint(stdout, whatsnewUsage)
		return 0
	case err == nil && fs.NArg() > 0:
		err = fmt.Errorf("whatsnew takes no arguments, got %q", fs.Arg(0))
	case err == nil && *since != "" && !releasenotes.ValidVersion(*since):
		err = fmt.Errorf("--since %q: want vMAJOR.MINOR.PATCH", *since)
	}
	if err != nil {
		fmt.Fprintf(stderr, "mdnav: %v\n\n%s", err, whatsnewUsage)
		return 2
	}

	all := releasenotes.Sections(notes)
	var pick []releasenotes.Section
	var note string
	switch {
	case *since != "":
		for _, s := range all {
			if s.Version == releasenotes.Unreleased || releasenotes.Newer(s.Version, *since) {
				pick = append(pick, s)
			}
		}
		if len(pick) == 0 {
			note = fmt.Sprintf("nothing newer than %s", *since)
		}
	default:
		for _, s := range all {
			if s.Version == running {
				pick = []releasenotes.Section{s}
				break
			}
		}
		if pick == nil {
			note = fmt.Sprintf("mdnav %s has no release notes section; showing unreleased changes and the latest release", running)
			for _, s := range all {
				pick = append(pick, s)
				if s.Version != releasenotes.Unreleased {
					break
				}
			}
		}
	}

	if *asJSON {
		if pick == nil {
			pick = []releasenotes.Section{}
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(whatsnewOutput{Schema: "mdnav.whatsnew.v1", Version: running, Since: *since, Sections: pick}); err != nil {
			fmt.Fprintf(stderr, "mdnav: %v\n", err)
			return 2
		}
		return 0
	}
	var b strings.Builder
	if note != "" {
		b.WriteString("// " + note + "\n")
	}
	for i, s := range pick {
		if i > 0 || note != "" {
			b.WriteString("\n")
		}
		b.WriteString(s.Notes)
	}
	if _, err := io.WriteString(stdout, b.String()); err != nil {
		fmt.Fprintf(stderr, "mdnav: %v\n", err)
		return 2
	}
	return 0
}

// releaseNotes is the embedded RELEASE_NOTES.md.
var releaseNotes = mdnav.ReleaseNotes
