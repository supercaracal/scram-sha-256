package pgpasswd

import (
	"testing"
)

var (
	dummyPassword = []byte("dummyblahfoobarbaztest")
)

func TestEncrypt(t *testing.T) {
	cases := []struct {
		raw []byte
		err error
	}{
		{[]byte("foo"), nil},
		{[]byte(""), nil},
		{[]byte{}, nil},
		{nil, nil},
	}

	for n, c := range cases {
		if _, err := Encrypt(c.raw); err != nil && c.err == nil {
			t.Errorf("%d: %s", n, err)
		} else if err == nil && c.err != nil {
			t.Errorf("%d: no error", n)
		}
	}
}

func TestEncryptKnownAnswer(t *testing.T) {
	want := "SCRAM-SHA-256$4096:MDEyMzQ1Njc4OWFiY2RlZg==$ciBOZDgATruTpcQZ3SLyURa3i3YG6G4g/l4s/EzmO80=:MAOmuefkVSIFi6/LxBQTCsBnCWMpxLRSTlQ8xeZRQ1I="

	got, err := encrypt([]byte("test"), []byte("0123456789abcdef"), iterationCnt, digestLen)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("want %s, got %s", want, got)
	}
}

func BenchmarkEncrypt(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Encrypt(dummyPassword); err != nil {
			b.Fatal(err)
		}
	}
}
