package engine

import (
	"slices"

	"github.com/containeroo/tinyflags/internal/validate"
)

// checkRequirements ensures all flag dependencies are satisfied.
func (f *FlagSet) checkRequirements() error {
	if err := validate.CheckRequirements(f.staticFlagsMap, f.staticFlagsOrder); err != nil {
		return err
	}
	return validate.CheckDynamicRequirements(f.dynamicGroupsOrder)
}

// checkNotEmpty ensures explicitly set static flags contain a non-empty value.
func (f *FlagSet) checkNotEmpty() error {
	return validate.CheckNotEmpty(f.staticFlagsOrder)
}

// checkNotEmptyDynamic ensures explicitly set dynamic flags contain a non-empty value.
func (f *FlagSet) checkNotEmptyDynamic() error {
	return validate.CheckNotEmptyDynamic(f.dynamicGroupsOrder)
}

// checkNotBlank ensures explicitly set static string flags are not blank.
func (f *FlagSet) checkNotBlank() error {
	return validate.CheckNotBlank(f.staticFlagsOrder)
}

// checkNotBlankDynamic ensures explicitly set dynamic string flags are not blank.
func (f *FlagSet) checkNotBlankDynamic() error {
	return validate.CheckNotBlankDynamic(f.dynamicGroupsOrder)
}

// checkPositionals validates and finalizes individual arguments, then the entire slice.
func (f *FlagSet) checkPositionals() error {
	if err := f.validatePositionals(); err != nil {
		return err
	}
	if err := f.finalizePositionals(); err != nil {
		return err
	}

	if f.validatePositionalAll != nil {
		if err := f.validatePositionalAll(slices.Clone(f.positional)); err != nil {
			return err
		}
	}

	if f.finalizePositionalAll != nil {
		args, err := f.finalizePositionalAll(slices.Clone(f.positional))
		if err != nil {
			return err
		}

		f.positional = args
	}

	return nil
}

// checkOneOfGroups ensures only one flag per group is set.
func (f *FlagSet) checkOneOfGroups() error {
	if f.showHelp != nil && *f.showHelp {
		return nil
	}
	if f.showVersion != nil && *f.showVersion {
		return nil
	}

	return validate.CheckOneOfGroups(f.oneOfGroup, f.oneOfVerbose)
}

// checkAllOrNone ensures all required flags were set.
func (f *FlagSet) checkAllOrNone() error {
	if f.showHelp != nil && *f.showHelp {
		return nil
	}
	if f.showVersion != nil && *f.showVersion {
		return nil
	}

	return validate.CheckAllOrNone(f.allOrNoneGroup)
}

// validatePositionals ensures all positional arguments are valid.
func (f *FlagSet) validatePositionals() error {
	return validate.ValidatePositionals(f.positional, f.validatePositional)
}

// finalizePositionals mutates positional arguments.
func (f *FlagSet) finalizePositionals() error {
	return validate.FinalizePositionals(f.positional, f.finalizePositional)
}

// checkRequired ensures all required flags were set.
func (f *FlagSet) checkRequired() error {
	return validate.CheckRequired(f.staticFlagsOrder)
}

// checkRequiredDynamic ensures all required dynamic flags are set for each
// existing instance of every dynamic group. Errors use --group.id.flag format.
func (f *FlagSet) checkRequiredDynamic() error {
	return validate.CheckRequiredDynamic(f.dynamicGroupsOrder)
}

// checkDynamicOneOfGroups validates field choices independently for each active instance.
func (f *FlagSet) checkDynamicOneOfGroups() error {
	return validate.CheckDynamicOneOfGroups(f.dynamicGroupsOrder)
}
