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
		{"private use", "a", "", false},
		{"unassigned in unicode 3.2", "aȡ", "", false},
		{"rtl mixed with ltr", "אaב", "", false},
		{"rtl not at both ends", "א1", "", false},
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
		{"prohibited char uses raw password", "aȡ", "a", false},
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
