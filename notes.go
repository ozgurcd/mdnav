// Package mdnav holds files from the repository root that ship inside the
// mdnav binary.
package mdnav

import _ "embed"

// ReleaseNotes is RELEASE_NOTES.md, newest release first, printed by
// mdnav whatsnew.
//
//go:embed RELEASE_NOTES.md
var ReleaseNotes []byte
