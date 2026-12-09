// Copyright 2023 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build windows || darwin

package inputprocessor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalize(t *testing.T) {
	execRoot := t.TempDir()
	t.Logf("execRoot=%q", execRoot)
	for _, pathname := range []string{
		"TopDir/SubDir/File.h",
		"other_top_dir/sub_dir/file.h",
	} {
		fullpath := filepath.Join(execRoot, pathname)
		err := os.MkdirAll(filepath.Dir(fullpath), 0755)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("create %q", fullpath)
		err = os.WriteFile(fullpath, nil, 0644)
		if err != nil {
			t.Fatal(err)
		}
	}

	pn := newPathNormalizer(false)
	for _, tc := range []struct {
		input   string
		want    string
		wantErr bool
	}{
		{
			input: filepath.Clean("TopDir/SubDir/File.h"),
			want:  filepath.Clean("TopDir/SubDir/File.h"),
		},
		{
			input: "TopDir/SubDir/File.h",
			want:  filepath.Clean("TopDir/SubDir/File.h"),
		},
		{
			input: filepath.Clean("topdir/subdir/file.h"),
			want:  filepath.Clean("TopDir/SubDir/File.h"),
		},
		{
			input: "topDir",
			want:  "TopDir",
		},
		{
			input: filepath.Clean("Other_Top_Dir/Sub_Dir/File.h"),
			want:  filepath.Clean("other_top_dir/sub_dir/file.h"),
		},
		{
			input: "//TopDir/SubDir/File.h",
			want:  filepath.Clean("TopDir/SubDir/File.h"),
		},
		{
			input:   filepath.Clean("topdir/subdir/NonExistingFile.h"),
			wantErr: true,
		},
		{
			input:   filepath.Clean("TopDir/SubDir/file2.h"),
			wantErr: true,
		},
	} {
		got, err := pn.normalize(execRoot, tc.input)
		if tc.wantErr {
			if err == nil {
				t.Errorf("pn.normalize(execRoot, %q)=%q; want error", tc.input, got)
			}
			continue
		}
		if got != tc.want || err != nil {
			t.Errorf("pn.normalize(execRoot, %q)=%q, %v; want %q, <nil>", tc.input, got, err, tc.want)
		}
	}

	t.Logf("delete TopDir/SubDir/File.h")
	err := os.Remove(filepath.Join(execRoot, "TopDir/SubDir/File.h"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("create TopDir/SubDir/File2.h")
	err = os.WriteFile(filepath.Join(execRoot, "TopDir/SubDir/File2.h"), nil, 0644)
	if err != nil {
		t.Fatal(err)
	}
	pn = newPathNormalizer(false)

	for _, tc := range []struct {
		input   string
		want    string
		wantErr bool
	}{
		{
			input:   filepath.Clean("TopDir/SubDir/File.h"),
			wantErr: true,
		},
		{
			input:   "TopDir/SubDir/File.h",
			wantErr: true,
		},
		{
			input:   filepath.Clean("topdir/subdir/file.h"),
			wantErr: true,
		},
		{
			input: "topDir",
			want:  "TopDir",
		},
		{
			input: filepath.Clean("Other_Top_Dir/Sub_Dir/File.h"),
			want:  filepath.Clean("other_top_dir/sub_dir/file.h"),
		},
		{
			input:   "//TopDir/SubDir/File.h",
			wantErr: true,
		},
		{
			input:   filepath.Clean("topdir/subdir/NonExistingFile.h"),
			wantErr: true,
		},
		{
			input: filepath.Clean("TopDir/SubDir/file2.h"),
			want:  filepath.Clean("TopDir/SubDir/File2.h"),
		},
	} {
		got, err := pn.normalize(execRoot, tc.input)
		if tc.wantErr {
			if err == nil {
				t.Errorf("pn.normalize(execRoot, %q)=%q; want error", tc.input, got)
			}
			continue
		}
		if got != tc.want || err != nil {
			t.Errorf("pn.normalize(execRoot, %q)=%q, %v; want %q, <nil>", tc.input, got, err, tc.want)
		}
	}

}

func TestNormalizeWorkingDir(t *testing.T) {
	execRoot := t.TempDir()
	onDisk := filepath.Join("Out", "Default")
	if err := os.MkdirAll(filepath.Join(execRoot, onDisk), 0755); err != nil {
		t.Fatal(err)
	}
	lower := filepath.Join("out", "default")
	outside := filepath.Join("..", "outside")
	missing := filepath.Join("out", "missing")

	for _, tc := range []struct {
		name  string
		input string
		cross bool
		want  string
	}{
		{name: "normalizes casing", input: lower, want: onDisk},
		{name: "cross leaves unchanged", input: lower, cross: true, want: lower},
		{name: "empty unchanged", input: "", want: ""},
		{name: "dot unchanged", input: ".", want: "."},
		{name: "non-local unchanged", input: outside, want: outside},
		{name: "missing unchanged", input: missing, want: missing},
	} {
		if got := NormalizeWorkingDir(execRoot, tc.input, tc.cross); got != tc.want {
			t.Errorf("%s: NormalizeWorkingDir(%q, cross=%v) = %q, want %q", tc.name, tc.input, tc.cross, got, tc.want)
		}
	}
	// Verify resolved working directories are cached across repeated calls.
	if err := os.RemoveAll(filepath.Join(execRoot, onDisk)); err != nil {
		t.Fatal(err)
	}
	if got := NormalizeWorkingDir(execRoot+string(filepath.Separator), lower, false); got != onDisk {
		t.Errorf("cached NormalizeWorkingDir(%q, cross=false) = %q, want %q", lower, got, onDisk)
	}
	if !IsCaseInsensitiveTarget(false) {
		t.Errorf("IsCaseInsensitiveTarget(false) = false, want true")
	}
	if IsCaseInsensitiveTarget(true) {
		t.Errorf("IsCaseInsensitiveTarget(true) = true, want false")
	}
}
