package versions

import (
	"slices"
	"strings"
)

// Sort and Max are package functions over plain []Version rather than methods
// of a collection type. A Versions collection (Add refusing a version of
// another scheme, then Sort, Max and Matching) was considered in E-2707 and
// not added:
//   - Version.Compare returns an error, because comparing across schemes is
//     one, so slices.SortFunc cannot use it directly. These functions check
//     the schemes once and then sort, giving callers one correct way to sort
//     without converting their slices into and out of a new type.
//   - The cost is that the scheme check runs on every call, because a slice
//     does not remember its scheme.
//
// A collection type earns its place when callers hold a set of versions long
// enough that checking the scheme at Add, rather than at every Sort or Max,
// matters, or when they need operations beyond these two.

// Sort sorts vs in place in ascending order of their scheme's precedence.
// Versions that compare 0, such as two vendor builds of one git release, are
// ordered by their text, so the result is deterministic. It fails, leaving vs
// unchanged, when any element is zero or the elements' schemes differ.
func Sort(vs []Version) (err error) {
	err = checkSameScheme(vs)
	if err != nil {
		goto end
	}
	slices.SortFunc(vs, compareForSort)
end:
	return err
}

// Max returns the greatest version in vs by its scheme's precedence. Among
// versions that compare 0 it returns the one whose text sorts last, as Sort
// would place it. It fails with ErrNoVersions for an empty vs, and as Sort
// does for a zero element or mixed schemes.
func Max(vs []Version) (m Version, err error) {
	if len(vs) == 0 {
		err = NewErr(ErrNoVersions)
		goto end
	}
	err = checkSameScheme(vs)
	if err != nil {
		goto end
	}
	m = slices.MaxFunc(vs, compareForSort)
end:
	return m, err
}

// compareForSort orders a and b by precedence, then by text.
func compareForSort(a, b Version) (c int) {
	c = mustCompare(a, b)
	if c != 0 {
		goto end
	}
	c = strings.Compare(string(a.text), string(b.text))
end:
	return c
}

// checkSameScheme fails when any element of vs is zero or has a scheme other
// than the first element's.
func checkSameScheme(vs []Version) (err error) {
	var i int

	for i = range vs {
		err = checkComparable(vs[0], vs[i])
		if err != nil {
			err = WithErr(err, "index", i)
			goto end
		}
	}
end:
	return err
}
