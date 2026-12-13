package main

import (
	"errors"
	"strings"
	"testing"
)

func TestGetRawPassword(t *testing.T) {
	cases := []struct {
		args []string
		want string
		err  error
	}{
		{[]string{}, "", nil},
		{[]string{""}, "", nil},
		{[]string{"", ""}, "", nil},
		{[]string{"", "dummy"}, "dummy", nil},
		{[]string{"", "my", "secret"}, "", errTooManyArgs},
	}

	for n, c := range cases {
		if got, err := getRawPassword(c.args); c.err == nil && err != nil {
			t.Errorf("%d: %s", n, err)
		} else if c.err != nil && !errors.Is(err, c.err) {
			t.Errorf("%d: want error: %v, got: %v", n, c.err, err)
		} else if string(got) != c.want {
			t.Errorf("%d: want: %s, got: %s", n, c.want, got)
		}
	}
}

func TestReadViaPipeline(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"pw", "pw"},
		{"pw\n", "pw"},
		{"pw\r\n", "pw"},
		{"pw\r", "pw\r"}, // lone CR at EOF is not a line terminator; kept as-is
		{"", ""},
		{"\n", ""},
		{"\r\n", ""},
		{"a b\n", "a b"},
		{" pw \n", " pw "},
		{"pw\r\r\n", "pw\r"},
		{"pw\nsecond line\n", "pw"},
	}

	for _, c := range cases {
		got, err := readViaPipeline(strings.NewReader(c.in))
		if err != nil {
			t.Errorf("%q: %s", c.in, err)
		} else if string(got) != c.want {
			t.Errorf("%q: want: %q, got: %q", c.in, c.want, got)
		}
	}
}
