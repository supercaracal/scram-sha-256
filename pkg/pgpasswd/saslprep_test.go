package pgpasswd

import (
	"bytes"
	"testing"
)

func TestSASLprep(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
		ok   bool
	}{
		{"ascii", "Pass", "Pass", true},
		{"ascii with space", "a b", "a b", true},
		{"fullwidth", "Ｐａｓｓ", "Pass", true},
		{"no-break space", "a\u00a0b", "a b", true},
		{"ideographic space", "a\u3000b", "a b", true},
		{"soft hyphen", "pa\u00adss", "pass", true},
		{"zero width joiner", "pa\u200dss", "pass", true},
		{"ligature", "ﬁ", "fi", true},
		{"composition", "e\u0301", "é", true},
		{"japanese", "パスワード", "パスワード", true},
		{"halfwidth katakana", "ﾊﾟｽ", "パス", true},
		{"rtl only", "אב", "אב", true},
		{"invalid utf-8", "\xff\xfe", "", false},
		{"empty", "", "", false},
		{"empty after mapping", "\u00ad", "", false},
		{"ascii control", "a\tb", "", false},
		{"del", "a\x7fb", "", false},
		{"private use", "a\ue000", "", false},
		{"unassigned in unicode 3.2", "a\u0221", "", false},
		{"rtl mixed with ltr", "אaב", "", false},
		{"rtl not at both ends", "א1", "", false},
		{"bidi check runs before nfkc", "\u05d0\u2122\u05d0", "\u05d0TM\u05d0", true},
		{"zero width space maps to space", "a\u200bb", "a b", true},
		{"emoji is unassigned in unicode 3.2", "\U0001f511abc", "", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := saslprep([]byte(c.raw))
			if ok != c.ok {
				t.Fatalf("ok: want %v, got %v", c.ok, ok)
			}
			if ok && !bytes.Equal(got, []byte(c.want)) {
				t.Errorf("want %q, got %q", c.want, got)
			}
		})
	}
}

func TestEncryptWithSASLprep(t *testing.T) {
	salt := []byte("0123456789abcdef")

	cases := []struct {
		name string
		a, b string
		same bool
	}{
		{"fullwidth", "Ｐａｓｓ", "Pass", true},
		{"no-break space", "a\u00a0b", "a b", true},
		{"soft hyphen", "pa\u00adss", "pass", true},
		{"prohibited char uses raw password", "a\u0221", "a", false},
		{"invalid utf-8 uses raw password", "pass\xff", "pass", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, err := encrypt([]byte(c.a), salt, iterationCnt, digestLen)
			if err != nil {
				t.Fatal(err)
			}
			b, err := encrypt([]byte(c.b), salt, iterationCnt, digestLen)
			if err != nil {
				t.Fatal(err)
			}
			if (a == b) != c.same {
				t.Errorf("want same=%v, got %q and %q", c.same, a, b)
			}
		})
	}
}

// Fallback cases must hash the raw bytes. Expected values were computed
// independently with Python's hashlib from the raw bytes.
func TestEncryptFallbackKnownAnswers(t *testing.T) {
	salt := []byte("0123456789abcdef")

	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"prohibited char", "a\u0221", "SCRAM-SHA-256$4096:MDEyMzQ1Njc4OWFiY2RlZg==$xKwKa4T8t3lR6O9QUvutWdd1MRojtlsgvn7VX+20d2A=:ux7nDyGp1RtaZoujzAAZGH63A/NT1EB6V5Iq9hBjDAk="},
		{"invalid utf-8", "pass\xff", "SCRAM-SHA-256$4096:MDEyMzQ1Njc4OWFiY2RlZg==$U/XdQ3VL/FwaBUjp6Z5ayWx9CNFvbWrObS+ns2C45Q4=:cOMTS2LQyVkynISj7AUB5hZ/WpCDk8adCo4aoy/aSUc="},
		{"emoji", "\U0001f511abc", "SCRAM-SHA-256$4096:MDEyMzQ1Njc4OWFiY2RlZg==$L2bHbWshCQA1zbLOa3Q4LN9BQotliOfqhMvOfgR8zwk=:59LSUzQJ6A2uzEX4ukLt+Nl9qDCCGOWkY+SinaIDzec="},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := encrypt([]byte(c.raw), salt, iterationCnt, digestLen)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("want %q, got %q", c.want, got)
			}
		})
	}
}

// inTable uses binary search, so every table must be sorted and
// non-overlapping.
func TestTablesSorted(t *testing.T) {
	tables := map[string][]runeRange{
		"nonASCIISpaceRanges":           nonASCIISpaceRanges,
		"commonlyMappedToNothingRanges": commonlyMappedToNothingRanges,
		"prohibitedOutputRanges":        prohibitedOutputRanges,
		"unassignedCodepointRanges":     unassignedCodepointRanges,
		"randALCatRanges":               randALCatRanges,
		"lCatRanges":                    lCatRanges,
	}

	for name, table := range tables {
		for i, r := range table {
			if r.lo > r.hi {
				t.Errorf("%s[%d]: lo %#x > hi %#x", name, i, r.lo, r.hi)
			}
			if i > 0 && table[i-1].hi >= r.lo {
				t.Errorf("%s[%d]: overlaps or is out of order with the previous range", name, i)
			}
		}
	}
}
