// Copyright 2018 Square Inc.
//
// Use of this source code is governed by a GNU
// General Public License license version 3 that
// can be found in the LICENSE file.

package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

var testCases = []struct {
	arg  string
	want error
}{
	{
		arg:  "-version",
		want: nil,
	},
}

func TestMain(t *testing.T) {
	for _, tc := range testCases {
		t.Run(fmt.Sprintf("flag %s should produce error of %s", tc.arg, tc.want), func(t *testing.T) {
			args := os.Args[0:1]
			args = append(args, tc.arg)

			err := run(args)

			if err != tc.want {
				t.Errorf("error when calling run: %v", err)
			}
		})
	}
}

// TestVersionOutput asserts that the version output is exactly three lines:
// version, commit, and build date.
func TestVersionOutput(t *testing.T) {
	got := versionOutput()
	lines := strings.Split(got, "\n")
	if len(lines) != 3 {
		t.Fatalf("versionOutput() = %q, want 3 lines", got)
	}
	if want := "version: " + version; lines[0] != want {
		t.Errorf("versionOutput() line 1 = %q, want %q", lines[0], want)
	}
	if want := "commit: " + commit; lines[1] != want {
		t.Errorf("versionOutput() line 2 = %q, want %q", lines[1], want)
	}
	if want := "built at: " + date; lines[2] != want {
		t.Errorf("versionOutput() line 3 = %q, want %q", lines[2], want)
	}
}
