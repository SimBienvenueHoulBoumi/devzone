// Package orphans finds the objects of a release that the cluster still holds
// while the definition of the Application no longer renders them (#1134).
package orphans

import (
	"fmt"
	"sort"
	"strings"
)

// Object identifies one Kubernetes object by kind and name.
type Object struct {
	Kind string
	Name string
}

// Find returns the objects of cluster that are absent from desired, sorted by
// kind then name. Both lists are compared as sets: duplicates are ignored.
func Find(cluster, desired []Object) []Object {
	want := make(map[Object]bool, len(desired))
	for _, o := range desired {
		want[o] = true
	}
	seen := map[Object]bool{}
	var out []Object
	for _, o := range cluster {
		if want[o] || seen[o] {
			continue
		}
		seen[o] = true
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// Report renders the orphans as one line per object, or a line saying there is none.
func Report(release string, list []Object) string {
	if len(list) == 0 {
		return fmt.Sprintf("✔ %s : aucun objet orphelin\n", release)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "⚠ %s : %d objet(s) orphelin(s), présents dans le cluster et absents de la définition\n", release, len(list))
	for _, o := range list {
		fmt.Fprintf(&b, "  %s/%s\n", o.Kind, o.Name)
	}
	return b.String()
}
