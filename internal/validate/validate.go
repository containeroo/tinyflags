package validate

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/containeroo/tinyflags/internal/core"
	"github.com/containeroo/tinyflags/internal/dynamic"
)

// CheckRequirements ensures all flag dependencies are satisfied.
func CheckRequirements(flags map[string]*core.BaseFlag, order []*core.BaseFlag) error {
	for _, fl := range order {
		if !fl.IsChanged() {
			continue
		}
		for _, other := range fl.Conflicts {
			if flags[other] == nil {
				return fmt.Errorf("--%s references unknown flag --%s", fl.Name, other)
			}
			if flags[other].IsChanged() {
				return fmt.Errorf("--%s conflicts with --%s", fl.Name, other)
			}
		}
		req, missing := fl.FirstMissingRequirement(flags)
		if missing {
			return fmt.Errorf("--%s requires --%s", fl.Name, req)
		}
	}
	return nil
}

// CheckRequired ensures all required static flags were set.
func CheckRequired(flags []*core.BaseFlag) error {
	for _, fl := range flags {
		if fl.MissingRequired() {
			return fmt.Errorf("flag --%s is required", fl.Name)
		}
	}
	return nil
}

// CheckNotEmpty ensures explicitly set static flags do not contain an empty value.
func CheckNotEmpty(flags []*core.BaseFlag) error {
	for _, fl := range flags {
		if fl == nil || !fl.NotEmpty || !fl.IsChanged() {
			continue
		}
		if isEmpty(fl.Value.Get()) {
			return fmt.Errorf("flag --%s must not be empty", fl.Name)
		}
	}
	return nil
}

// CheckRequiredDynamic ensures all required dynamic flags are set for seen IDs.
func CheckRequiredDynamic(groups []*dynamic.Group) error {
	for _, g := range groups {
		ids := g.Instances()
		if len(ids) == 0 {
			continue
		}

		items := g.Items()
		if len(items) == 0 {
			continue
		}

		for _, id := range ids {
			for _, flag := range g.Flags() {
				field := flag.Name
				item := items[field]
				bf := item.Flag
				if bf == nil || !bf.Required {
					continue
				}
				if _, ok := item.Value.GetAny(id); !ok {
					return fmt.Errorf("flag --%s.%s.%s is required", g.Name(), id, field)
				}
			}
		}
	}
	return nil
}

// CheckNotEmptyDynamic ensures explicitly set dynamic flags do not contain an empty value.
func CheckNotEmptyDynamic(groups []*dynamic.Group) error {
	for _, g := range groups {
		for _, id := range g.Instances() {
			for _, flag := range g.Flags() {
				field := flag.Name
				item := g.Items()[field]
				if item.Flag == nil || !item.Flag.NotEmpty {
					continue
				}
				value, set := item.Value.GetAny(id)
				if set && isEmpty(value) {
					return fmt.Errorf("flag --%s.%s.%s must not be empty", g.Name(), id, field)
				}
			}
		}
	}
	return nil
}

// CheckNotBlank ensures explicitly set static string flags are not whitespace-only.
func CheckNotBlank(flags []*core.BaseFlag) error {
	for _, fl := range flags {
		if fl == nil || !fl.NotBlank || !fl.IsChanged() {
			continue
		}
		if isBlank(fl.Value.Get()) {
			return fmt.Errorf("flag --%s must not be blank", fl.Name)
		}
	}
	return nil
}

// CheckNotBlankDynamic ensures explicitly set dynamic string flags are not whitespace-only.
func CheckNotBlankDynamic(groups []*dynamic.Group) error {
	for _, group := range groups {
		for _, id := range group.Instances() {
			for _, flag := range group.Flags() {
				field := flag.Name
				item := group.Items()[field]
				if item.Flag == nil || !item.Flag.NotBlank {
					continue
				}
				value, set := item.Value.GetAny(id)
				if set && isBlank(value) {
					return fmt.Errorf("flag --%s.%s.%s must not be blank", group.Name(), id, field)
				}
			}
		}
	}
	return nil
}

// CheckOneOfGroups ensures at most one choice per one-of group is set.
func CheckOneOfGroups(groups []*core.OneOfGroupGroup, verbose bool) error {
	for _, g := range groups {
		selections := 0
		var conflicting []string
		for _, fl := range g.Flags {
			if fl.Value.Changed() {
				selections++
				if verbose {
					conflicting = append(conflicting, "--"+fl.Name)
				}
			}
		}
		for _, grp := range g.RequiredGroups {
			changed := 0
			for _, fl := range grp.Flags {
				if fl.Value.Changed() {
					changed++
				}
			}
			if changed == len(grp.Flags) && len(grp.Flags) > 0 {
				selections++
				if verbose {
					conflicting = append(conflicting, fmt.Sprintf("[%s]", joinFlagNames(grp.Flags)))
				}
			}
		}

		if selections > 1 {
			if verbose && len(conflicting) > 1 {
				return fmt.Errorf(
					"only one of the flags in group %q may be used: %s",
					g.Name, strings.Join(conflicting, " vs "),
				)
			}
			return fmt.Errorf("only one of the flags in group %q may be used", g.Name)
		}
		if g.IsRequired() && selections == 0 {
			return fmt.Errorf("one of the flags in group %q must be set", g.Name)
		}
	}
	return nil
}

// CheckAllOrNone ensures all-or-none groups are fully satisfied.
func CheckAllOrNone(groups []*core.AllOrNoneGroup) error {
	for _, g := range groups {
		changed := 0
		for _, fl := range g.Flags {
			if fl.Value.Changed() {
				changed++
			}
		}
		if changed > 0 && changed != len(g.Flags) {
			return fmt.Errorf("flags %s must be set together", joinFlagNames(g.Flags))
		}
		if g.IsRequired() && changed == 0 {
			return fmt.Errorf("flags %s must be set together", joinFlagNames(g.Flags))
		}
	}
	return nil
}

// ValidatePositionals ensures all positional arguments are valid.
func ValidatePositionals(positional []string, validate func(string) error) error {
	if len(positional) == 0 || validate == nil {
		return nil
	}
	for _, arg := range positional {
		if err := validate(arg); err != nil {
			return err
		}
	}
	return nil
}

// FinalizePositionals mutates positional arguments in place.
func FinalizePositionals(positional []string, finalize func(string) string) error {
	if len(positional) == 0 || finalize == nil {
		return nil
	}
	for i, arg := range positional {
		positional[i] = finalize(arg)
	}
	return nil
}

// isEmpty reports whether value is nil, zero, or has no elements.
func isEmpty(value any) bool {
	if value == nil {
		return true
	}

	v := reflect.ValueOf(value)
	for v.Kind() == reflect.Interface {
		if v.IsNil() {
			return true
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Array, reflect.Chan, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Func, reflect.Pointer:
		return v.IsNil()
	default:
		return v.IsZero()
	}
}

// isBlank reports whether value is a string whose whitespace-trimmed form is empty.
func isBlank(value any) bool {
	if value == nil {
		return false
	}

	if blank, ok := value.(interface{ IsBlank() bool }); ok {
		return blank.IsBlank()
	}

	v := reflect.ValueOf(value)
	return v.Kind() == reflect.String && strings.TrimSpace(v.String()) == ""
}

// joinFlagNames formats flag names for user-facing validation errors.
func joinFlagNames(flags []*core.BaseFlag) string {
	names := make([]string, 0, len(flags))
	for _, fl := range flags {
		names = append(names, "--"+fl.Name)
	}
	return strings.Join(names, ", ")
}

// CheckDynamicOneOfGroups validates each dynamic group's per-instance choices.
func CheckDynamicOneOfGroups(groups []*dynamic.Group) error {
	for _, group := range groups {
		if err := group.ValidateOneOf(); err != nil {
			return err
		}
	}
	return nil
}

// CheckDynamicRequirements checks each dependency against the same instance ID.
func CheckDynamicRequirements(groups []*dynamic.Group) error {
	for _, group := range groups {
		items := group.Items()
		for _, field := range group.Flags() {
			if len(field.Requires) == 0 {
				continue
			}
			for _, id := range group.Instances() {
				if _, set := items[field.Name].Value.GetAny(id); !set {
					continue
				}
				for _, name := range field.Requires {
					if item, exists := items[name]; exists {
						if _, set := item.Value.GetAny(id); set {
							continue
						}
					}
					return fmt.Errorf("--%s.%s.%s requires --%s.%s.%s", group.Name(), id, field.Name, group.Name(), id, name)
				}
			}
		}
	}
	return nil
}
