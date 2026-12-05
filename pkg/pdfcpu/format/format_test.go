/*
Copyright 2026 The pdfcpu Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package format

import (
	"strings"
	"testing"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// A "%" that starts no place holder prints as itself, "%%" prints one "%" and starts nothing, and the
// place holders still work.
func TestTextPrintsAPercentThatStartsNoPlaceHolder(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		unique   bool
	}{
		{"Sales tax 8.25%", "Sales tax 8.25%", false},
		{"Cotton 100% white", "Cotton 100% white", false},
		{"5% discount", "5% discount", false},
		{"%", "%", false},
		{"%%", "%", false},
		{"%%%", "%%", false},
		{"%%%%", "%%", false},
		{"50%%polyester", "50%polyester", false},
		{"40.0 %%vol", "40.0 %vol", false},
		{"Assay %%v/v", "Assay %v/v", false},
		{"HPLC %%tile", "HPLC %tile", false},
		{"100%%", "100%", false},
		{"page %p of %P", "page 2 of 7", true},
		{"page %p10", "page 12", true},
		{"%p", "2", true},
		{"%%p of %%P", "%p of %P", false},
		{"%v", model.VersionStr, true},
		{"%x", "%x", false},
	} {
		got, unique := Text(tc.in, "2006", 2, 7)
		if got != tc.want || unique != tc.unique {
			t.Errorf("Text(%q) = %q, %v; want %q, %v", tc.in, got, unique, tc.want, tc.unique)
		}
	}
	if got, unique := Text("at %t", "2006", 1, 1); got != "at "+time.Now().Format("2006") || !unique {
		t.Errorf("Text(%q) = %q, %v", "at %t", got, unique)
	}
}

// Doubling every percent is how a caller prints any text as written.
func TestTextPrintsDoubledPercentsAsWritten(t *testing.T) {
	letters := []string{"%", "p", "P", "t", "v", "x", "1", " "}
	var walk func(prefix string, depth int)
	walk = func(prefix string, depth int) {
		if got, _ := Text(strings.ReplaceAll(prefix, "%", "%%"), "2006", 3, 9); got != prefix {
			t.Fatalf("Text(escaped %q) = %q", prefix, got)
		}
		if depth == 0 {
			return
		}
		for _, l := range letters {
			walk(prefix+l, depth-1)
		}
	}
	walk("", 6)
}
