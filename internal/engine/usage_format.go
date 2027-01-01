package engine

import "github.com/containeroo/tinyflags/internal/help"

// calcStaticUsageColumn calculates the maximum length of a flag line.
func (f *FlagSet) calcStaticUsageColumn(padding int) int {
	return help.CalcStaticUsageColumn(f.staticFlags(), padding)
}

// calcDynamicUsageColumn calculates the maximum dynamic flag line length.
func (f *FlagSet) calcDynamicUsageColumn(padding int) int {
	return help.CalcDynamicUsageColumn(f.dynamicGroups(), padding)
}
