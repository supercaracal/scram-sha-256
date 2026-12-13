package pgpasswd

// @see https://github.com/postgres/postgres/blob/ce43880d3b2c5cd2ba773c11cc75789933924c6c/src/common/saslprep.c#L1026-L1239
// @see https://github.com/postgres/postgres/blob/ce43880d3b2c5cd2ba773c11cc75789933924c6c/src/interfaces/libpq/fe-auth-scram.c#L909-L953

import (
	"slices"
	"sort"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

type runeRange struct {
	lo, hi rune
}

func inTable(r rune, table []runeRange) bool {
	i := sort.Search(len(table), func(i int) bool { return table[i].hi >= r })
	return i < len(table) && table[i].lo <= r
}

// saslprep normalizes a password with SASLprep (RFC 4013) the same way as
// PostgreSQL's pg_saslprep. It reports false if the input is not valid UTF-8,
// is empty after mapping, or contains prohibited characters. In that case
// PostgreSQL uses the original password as is, so callers should do the same.
//
// Like PostgreSQL, the prohibited and bidirectional checks are applied to the
// mapped string before NFKC normalization.
func saslprep(raw []byte) ([]byte, bool) {
	if !utf8.Valid(raw) {
		return nil, false
	}

	// 1) Map
	mapped := make([]rune, 0, utf8.RuneCount(raw))
	for _, r := range string(raw) {
		switch {
		case inTable(r, nonASCIISpaceRanges):
			mapped = append(mapped, ' ')
		case inTable(r, commonlyMappedToNothingRanges):
			// map to nothing
		default:
			mapped = append(mapped, r)
		}
	}
	if len(mapped) == 0 {
		return nil, false // don't allow empty password
	}

	// 3) Prohibit
	for _, r := range mapped {
		if inTable(r, prohibitedOutputRanges) || inTable(r, unassignedCodepointRanges) {
			return nil, false
		}
	}

	// 4) Check bidi
	isRandALCat := func(r rune) bool { return inTable(r, randALCatRanges) }
	isLCat := func(r rune) bool { return inTable(r, lCatRanges) }
	if slices.ContainsFunc(mapped, isRandALCat) {
		if slices.ContainsFunc(mapped, isLCat) {
			return nil, false
		}
		if !isRandALCat(mapped[0]) || !isRandALCat(mapped[len(mapped)-1]) {
			return nil, false
		}
	}

	// 2) Normalize
	return norm.NFKC.Bytes([]byte(string(mapped))), true
}
