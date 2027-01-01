package argparse

import (
	"strings"

	"github.com/containeroo/tinyflags/internal/core"
)

// SplitLong separates --name from an optional inline value.
func SplitLong(arg string) (name, value string, inline bool) {
	return strings.Cut(strings.TrimPrefix(arg, "--"), "=")
}

// SplitDynamic recognizes a group.ID.field name.
func SplitDynamic(name string) (group, id, field string, ok bool) {
	group, rest, found := strings.Cut(name, ".")
	if !found {
		return "", "", "", false
	}
	id, field, found = strings.Cut(rest, ".")
	return group, id, field, found && !strings.Contains(field, ".")
}

// ValueAt reports whether args[index] can supply a separate flag value.
func ValueAt(args []string, index int) (string, bool) {
	if index < 0 || index >= len(args) || strings.HasPrefix(args[index], "-") {
		return "", false
	}
	return args[index], true
}

// TakesValue reports whether a flag needs an explicit argument.
func TakesValue(flag *core.BaseFlag) bool {
	if flag == nil || flag.Value == nil {
		return false
	}
	if _, ok := flag.Value.(core.Incrementable); ok {
		return false
	}
	b, ok := flag.Value.(core.StrictBool)
	return !ok || b.IsStrictBool()
}

// SplitShort takes the first option from a nonempty group. A value-taking
// option owns the rest of the group, as in the p8080 part of -vp8080.
func SplitShort(group string, flag *core.BaseFlag) (option, rest string) {
	if TakesValue(flag) {
		return group, ""
	}
	return group[:1], group[1:]
}
