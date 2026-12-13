package runners

import (
	"strconv"
	"strings"
)

// CompareVersions orders two runner versions: dotted numeric parts compare as
// numbers, anything else as text, and a version with a pre-release suffix
// ("1.9.0-rc1") sorts before the release. It returns -1, 0 or 1.
func CompareVersions(a, b string) int {
	ab, apre, _ := strings.Cut(a, "-")
	bb, bpre, _ := strings.Cut(b, "-")
	ap, bp := strings.Split(ab, "."), strings.Split(bb, ".")
	for i := range max(len(ap), len(bp)) {
		var x, y string
		if i < len(ap) {
			x = ap[i]
		}
		if i < len(bp) {
			y = bp[i]
		}
		if c := comparePart(x, y); c != 0 {
			return c
		}
	}
	switch {
	case apre == bpre:
		return 0
	case apre == "":
		return 1
	case bpre == "":
		return -1
	}
	return comparePart(apre, bpre)
}

func comparePart(x, y string) int {
	xn, xerr := strconv.Atoi(x)
	yn, yerr := strconv.Atoi(y)
	if x == "" {
		xn, xerr = 0, nil
	}
	if y == "" {
		yn, yerr = 0, nil
	}
	if xerr == nil && yerr == nil {
		switch {
		case xn < yn:
			return -1
		case xn > yn:
			return 1
		}
		return 0
	}
	return strings.Compare(x, y)
}
