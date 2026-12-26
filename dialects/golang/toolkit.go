package golang

import (
	"path"

	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

// functions is a set of function names of one package.
type functions map[string]bool

// toolkit is what the functions of one package of the standard library do to the Collections
// they receive. It is the only knowledge the dialect has of code outside the Project.
type toolkit struct {
	mutating functions // Change the Collection given as their first argument
	reading  functions // Read the Collections they receive
	wrapping functions // Stand for their argument: handling the result is handling the argument
	whole    bool      // Every function not listed reads the Collections it receives
}

// handles reports whether a function walks or changes a Collection it receives.
func (t toolkit) handles(function string) bool {
	if t.wrapping[function] {
		return false
	}
	return t.whole || t.mutating[function] || t.reading[function]
}

// wraps reports whether a function stands for its argument.
func (t toolkit) wraps(function string) bool {
	return t.wrapping[function]
}

// kindAt is what a function does to the argument at a position: only the first argument of a
// mutating function is changed, every other Collection is read.
func (t toolkit) kindAt(function string, position int) artifact.HandlingKind {
	if position == 0 && t.mutating[function] {
		return artifact.HandlingMutation
	}
	return artifact.HandlingAggregation
}

// library holds the toolkits by import path.
type library map[string]toolkit

var sliceTools = toolkit{
	whole: true,
	mutating: functions{
		"Sort": true, "SortFunc": true, "SortStableFunc": true, "Reverse": true, "Insert": true,
		"Delete": true, "DeleteFunc": true, "Compact": true, "CompactFunc": true, "Replace": true,
		"Grow": true, "Clip": true, "AppendSeq": true,
	},
}

var mapTools = toolkit{
	whole:    true,
	mutating: functions{"Copy": true, "DeleteFunc": true, "Insert": true, "Clear": true},
}

var sortTools = toolkit{
	whole: true,
	mutating: functions{
		"Sort": true, "Stable": true, "Slice": true, "SliceStable": true,
		"Strings": true, "Ints": true, "Float64s": true,
	},
	wrapping: functions{"IntSlice": true, "StringSlice": true, "Float64Slice": true, "Reverse": true},
}

var joinTools = toolkit{reading: functions{"Join": true}}

// standard is the Toolkit of Go: the packages whose effect on a Collection argument is known.
var standard = library{
	"slices":                  sliceTools,
	"maps":                    mapTools,
	"sort":                    sortTools,
	"strings":                 joinTools,
	"bytes":                   joinTools,
	"errors":                  joinTools,
	"path":                    joinTools,
	"path/filepath":           joinTools,
	"golang.org/x/exp/slices": sliceTools,
	"golang.org/x/exp/maps":   mapTools,
}

// toolkits holds the toolkits a file imports, by the local name it gives each one.
type toolkits map[string]toolkit

func (t toolkits) admit(imported artifact.Import) {
	kit, known := standard[imported.Path]
	if !known {
		return
	}
	if imported.Alias != "" {
		t[imported.Alias] = kit
		return
	}
	t[path.Base(imported.Path)] = kit
}
