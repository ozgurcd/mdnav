package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const testNotes = "# Notes\n\n## Unreleased\n\nNext.\n\n## v0.2.0 — 2026-10-01\n\nSecond.\n\n## v0.1.0 — 2026-09-04\n\nFirst.\n"

func TestWhatsnew(t *testing.T) {
	for _, c := range []struct {
		name, running string
		args          []string
		code          int
		want          string // stdout
	}{
		{"running release", "v0.1.0", nil, 0, "## v0.1.0 — 2026-09-04\n\nFirst.\n"},
		{"between releases", "v0.3.0", nil, 0,
			"// mdnav v0.3.0 has no release notes section; showing unreleased changes and the latest release\n\n" +
				"## Unreleased\n\nNext.\n\n## v0.2.0 — 2026-10-01\n\nSecond.\n"},
		{"since", "v0.2.0", []string{"--since", "v0.1.0"}, 0,
			"## Unreleased\n\nNext.\n\n## v0.2.0 — 2026-10-01\n\nSecond.\n"},
		{"since newest", "v0.2.0", []string{"--since", "v0.9.0"}, 0, "## Unreleased\n\nNext.\n"},
		{"bad since", "v0.2.0", []string{"--since", "0.1"}, 2, ""},
		{"extra argument", "v0.2.0", []string{"x"}, 2, ""},
	} {
		var out, errb bytes.Buffer
		code := whatsnew(c.args, []byte(testNotes), c.running, &out, &errb)
		if code != c.code || (c.code == 0 && out.String() != c.want) {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want exit %d, stdout %q",
				c.name, code, out.String(), errb.String(), c.code, c.want)
		}
	}
}

func TestWhatsnewNothingNewer(t *testing.T) {
	var out, errb bytes.Buffer
	notes := "# Notes\n\n## v0.2.0 — 2026-10-01\n\nSecond.\n"
	if code := whatsnew([]string{"--since", "v0.2.0"}, []byte(notes), "v0.2.0", &out, &errb); code != 0 ||
		out.String() != "// nothing newer than v0.2.0\n" {
		t.Fatalf("exit %d, stdout %q", code, out.String())
	}
}

func TestWhatsnewJSON(t *testing.T) {
	var out, errb bytes.Buffer
	if code := whatsnew([]string{"--json", "--since", "v0.1.0"}, []byte(testNotes), "v0.2.0", &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	var got whatsnewOutput
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Schema != "mdnav.whatsnew.v1" || got.Version != "v0.2.0" || len(got.Sections) != 2 ||
		got.Sections[1].Version != "v0.2.0" || got.Sections[1].Date != "2026-10-01" {
		t.Fatalf("json: %+v", got)
	}
}

func TestWhatsnewEmbedsTheRunningRelease(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"whatsnew"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.HasPrefix(out.String(), "## "+version+" — ") {
		t.Fatalf("whatsnew should print the %s section first: %q", version, out.String())
	}
}
