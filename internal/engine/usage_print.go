package engine

import (
	"fmt"
	"io"

	"github.com/containeroo/tinyflags/internal/help"
)

// PrintUsage writes the usage line for this flag set.
func (f *FlagSet) PrintUsage(w io.Writer, mode help.FlagPrintMode) {
	help.PrintUsage(w, f.name, mode, f.staticFlags(), f.enableVer, f.enableHelp)
}

// PrintTitle writes usage title heading.
func (f *FlagSet) PrintTitle(w io.Writer) {
	if f.title != "" {
		fmt.Fprintln(w, f.title) // nolint:errcheck
	}
}

// PrintAuthors writes usage author heading.
func (f *FlagSet) PrintAuthors(w io.Writer) {
	if f.authors != "" {
		fmt.Fprintln(w, "Authors: "+f.authors) // nolint:errcheck
	}
}

// PrintDescription renders description block above flags.
func (f *FlagSet) PrintDescription(w io.Writer, indent, maxWidth int) {
	if f.desc != "" {
		help.WriteIndented(w, f.desc, indent, maxWidth)
	}
}

// PrintNotes renders notes block below flags.
func (f *FlagSet) PrintNotes(w io.Writer, indent, maxWidth int) {
	if f.notes != "" {
		help.WriteIndented(w, f.notes, indent, maxWidth)
	}
}

// PrintStaticDefaults renders all statically registered flags.
func (f *FlagSet) PrintStaticDefaults(w io.Writer, indent, startCol, maxWidth int) {
	help.PrintStaticDefaults(
		w,
		f.staticFlags(),
		f.staticSectionOrder(),
		indent,
		startCol,
		maxWidth,
		f.hideEnvs,
		f.effectiveEnvPrefix(),
		f.StaticUsageNote(),
	)
}

// PrintDynamicDefaults renders all dynamic groups.
func (f *FlagSet) PrintDynamicDefaults(w io.Writer, indent, startCol, maxWidth int) {
	help.PrintDynamicDefaults(w, f.dynamicGroups(), indent, startCol, maxWidth, f.hideEnvs, f.effectiveEnvPrefix(), f.DynamicUsageNote())
}
