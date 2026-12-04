package server

import (
	"cmp"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// PostgreSQL release lines before 10 include the minor component (e.g. 9.0).
// Package target coordinates use integer majors independently.
type pgMajor string

var pgMajorPattern = regexp.MustCompile(`^([1-9][0-9]?|[1-9]\.(0|[1-9][0-9]?))$`)

func (v pgMajor) MarshalJSON() ([]byte, error) {
	if n, err := strconv.Atoi(string(v)); err == nil {
		return json.Marshal(n)
	}
	return json.Marshal(string(v))
}

func (v pgMajor) parts() (int, int) {
	first, rest, dotted := strings.Cut(string(v), ".")
	major, _ := strconv.Atoi(first)
	if !dotted {
		return major, -1
	}
	minor, _ := strconv.Atoi(rest)
	return major, minor
}

func comparePG(a, b pgMajor) int {
	am, an := a.parts()
	bm, bn := b.parts()
	if am != bm {
		return cmp.Compare(am, bm)
	}
	return cmp.Compare(an, bn)
}

func pgMajors(values []string) []pgMajor {
	var out []pgMajor
	for _, raw := range values {
		raw = strings.TrimSpace(raw)
		if pgMajorPattern.MatchString(raw) {
			out = append(out, pgMajor(raw))
		}
	}
	slices.SortFunc(out, func(a, b pgMajor) int { return comparePG(b, a) })
	return slices.Compact(out)
}

func consecutivePG(a, b pgMajor) bool {
	am, an := a.parts()
	bm, bn := b.parts()
	if an < 0 || bn < 0 {
		return an == bn && bm == am+1
	}
	return am == bm && bn == an+1
}

func pgRange(pgs []pgMajor) string {
	if len(pgs) == 0 {
		return "—"
	}
	versions := slices.Clone(pgs)
	slices.SortFunc(versions, comparePG)
	versions = slices.Compact(versions)
	var runs []string
	for len(versions) > 0 {
		i := 1
		for i < len(versions) && consecutivePG(versions[i-1], versions[i]) {
			i++
		}
		label := string(versions[0])
		if i > 1 {
			label += "–" + string(versions[i-1])
		}
		runs = append(runs, label)
		versions = versions[i:]
	}
	return strings.Join(runs, ", ")
}
