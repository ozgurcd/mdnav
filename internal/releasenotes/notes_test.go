package releasenotes

import "testing"

func TestSections(t *testing.T) {
	data := []byte("# Notes\n\n## Unreleased\n\nNext.\n\n## v0.10.0 — 2026-10-01\n\nSecond.\n\n\n## Other\n\nskip\n\n## v0.9.1 — 2026-09-04\n\nFirst.\n")
	got := Sections(data)
	want := []Section{
		{Unreleased, "", "## Unreleased\n\nNext.\n"},
		{"v0.10.0", "2026-10-01", "## v0.10.0 — 2026-10-01\n\nSecond.\n"},
		{"v0.9.1", "2026-09-04", "## v0.9.1 — 2026-09-04\n\nFirst.\n"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d sections %+v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("section %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"v0.10.0", "v0.9.9", true},
		{"v0.1.4", "v0.1.4", false},
		{"v0.1.3", "v0.1.4", false},
		{"v1.0.0", "v0.99.99", true},
	} {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%s, %s) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestExtractOneVersion(t *testing.T) {
	data := []byte("# Notes\n\n## v0.2.0 — 2026-10-01\n\nSecond.\n\n## v0.1.0 — 2026-09-04\n\nFirst.\n")
	got, err := Extract(data, "v0.2.0")
	if err != nil {
		t.Fatal(err)
	}
	want := "## v0.2.0 — 2026-10-01\n\nSecond.\n"
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExtractRefusesMissingDuplicateAndInvalid(t *testing.T) {
	for _, tc := range []struct {
		version string
		data    string
	}{
		{"0.1.0", "## v0.1.0 — 2026-09-04\nbody\n"},
		{"v0.2.0", "## v0.1.0 — 2026-09-04\nbody\n"},
		{"v0.1.0", "## v0.1.0 — 2026-09-04\nbody\n## v0.1.0 — 2026-09-05\nbody\n"},
		{"v0.1.0", "## v0.1.0 — 2026-02-30\nbody\n"},
		{"v0.1.0", "## v0.1.0 — 2026-09-04 trailing\nbody\n"},
		{"v01.0.0", "## v01.0.0 — 2026-09-04\nbody\n"},
	} {
		if _, err := Extract([]byte(tc.data), tc.version); err == nil {
			t.Fatalf("version %q data %q passed", tc.version, tc.data)
		}
	}
}
