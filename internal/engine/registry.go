package engine

import (
	"sort"
	"strings"

	"github.com/containeroo/tinyflags/internal/core"
	"github.com/containeroo/tinyflags/internal/dynamic"
)

// registry keeps lookups independent of the order used to render help.
type registry struct {
	aliases            map[string]*core.BaseFlag // Alternate long names, excluded from iteration.
	shortFlags         map[string]*core.BaseFlag // Single-letter options.
	staticFlagsMap     map[string]*core.BaseFlag // All registered static flags by name
	staticFlagsOrder   []*core.BaseFlag          // Static flags in registration order
	dynamicGroupsMap   map[string]*dynamic.Group // All dynamic groups by name
	dynamicGroupsOrder []*dynamic.Group          // Dynamic groups in registration order
}

// newRegistry creates the indexes used by both commands and standalone flag sets.
func newRegistry() registry {
	return registry{staticFlagsMap: make(map[string]*core.BaseFlag)}
}

// RegisterFlag registers a static flag in the set.
func (f *registry) RegisterFlag(name string, bf *core.BaseFlag) {
	if f.LookupFlag(name) != nil {
		panic("tinyflags: duplicate flag --" + name)
	}
	f.staticFlagsMap[name] = bf
	f.staticFlagsOrder = append(f.staticFlagsOrder, bf)
}

// RegisterShort updates the short option index when a builder changes its alias.
func (f *registry) RegisterShort(alias string, target *core.BaseFlag) {
	if other := f.shortFlags[alias]; other != nil && other != target {
		panic("tinyflags: duplicate short flag -" + alias)
	}
	if f.shortFlags == nil {
		f.shortFlags = make(map[string]*core.BaseFlag)
	}
	delete(f.shortFlags, target.Short)
	f.shortFlags[alias] = target
}

// LookupShort resolves a short option without sorting flags.
func (f *registry) LookupShort(name string) *core.BaseFlag { return f.shortFlags[name] }

// LookupDynamic resolves a field without creating an unknown group.
func (f *registry) LookupDynamic(group, field string) *core.BaseFlag {
	if g := f.dynamicGroupsMap[group]; g != nil {
		return g.LookupFlag(field)
	}
	return nil
}

// LookupFlag returns a registered static flag by name.
func (f *registry) LookupFlag(name string) *core.BaseFlag {
	if flag := f.staticFlagsMap[name]; flag != nil {
		return flag
	}
	return f.aliases[name]
}

// OrderedStaticFlags returns static flags sorted by name.
func (f *registry) OrderedStaticFlags() []*core.BaseFlag {
	all := make([]*core.BaseFlag, 0, len(f.staticFlagsMap))
	for _, fl := range f.staticFlagsMap {
		all = append(all, fl)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Name < all[j].Name })
	return all
}

// DynamicGroup returns or creates a dynamic flag group.
func (f *FlagSet) DynamicGroup(name string) *dynamic.Group {
	if f.dynamicGroupsMap == nil {
		f.dynamicGroupsMap = make(map[string]*dynamic.Group)
	}
	if g, ok := f.dynamicGroupsMap[name]; ok {
		return g
	}
	g := dynamic.NewGroup(f, name)
	f.dynamicGroupsMap[name] = g
	f.dynamicGroupsOrder = append(f.dynamicGroupsOrder, g)
	return g
}

// RegisterAlias reserves an alternate long name without registering a second value.
func (f *registry) RegisterAlias(name string, flag *core.BaseFlag) {
	if name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, "= \t\n") || strings.Count(name, ".") == 2 || name == "help" || name == "version" {
		panic("tinyflags: invalid flag alias " + name)
	}
	if f.LookupFlag(name) != nil {
		panic("tinyflags: duplicate flag --" + name)
	}
	if f.aliases == nil {
		f.aliases = make(map[string]*core.BaseFlag)
	}
	f.aliases[name] = flag
	flag.Aliases = append(flag.Aliases, name)
}
