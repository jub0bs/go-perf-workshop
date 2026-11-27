package party_test

import (
	"strings"
	"testing"

	"github.com/jub0bs/go-perf-workshop/party"
)

type TestCase struct {
	desc   string
	guests []string
	csv    string
	want   string
	ok     bool
}

var cases = []TestCase{
	{
		desc:   "no guests, empty csv",
		guests: []string{""},
		csv:    "",
		want:   "",
		ok:     true,
	}, {
		desc:   "one guest, empty csv",
		guests: []string{"Foo"},
		csv:    "",
		want:   "",
		ok:     true,
	}, {
		desc:   "one guest in csv",
		guests: []string{"Foo", "Bar"},
		csv:    "foo",
		want:   "foo",
		ok:     true,
	}, {
		desc:   "all guests in lexicographical order",
		guests: []string{"Foo", "Bar"},
		csv:    "bar,foo",
		want:   "bar,foo",
		ok:     true,
	}, {
		desc:   "all guests not in lexicographical order",
		guests: []string{"Foo", "Bar"},
		csv:    "foo,bar",
		want:   "",
		ok:     false,
	}, {
		desc:   "one non-invited name",
		guests: []string{"Foo", "Bar"},
		csv:    "bar,foo,baz",
		want:   "",
		ok:     false,
	}, {
		desc:   "one guest and one non-invited name",
		guests: []string{"Foo", "Bar"},
		csv:    "bar,baz",
		want:   "",
		ok:     false,
	}, {
		desc:   "one duplicate guest",
		guests: []string{"Foo", "Bar"},
		csv:    "bar,foo,foo",
		want:   "",
		ok:     false,
	}, {
		desc:   "same guest duplicated many times",
		guests: []string{"Foo"},
		csv:    "foo" + strings.Repeat(",foo", 1024),
		want:   "",
		ok:     false,
	},
}

func TestBouncerCheck(t *testing.T) {
	for _, c := range cases {
		f := func(t *testing.T) {
			bouncer := party.NewBouncer(c.guests...)
			got, ok := bouncer.Check(c.csv)
			if ok != c.ok || got != c.want {
				const tmpl = "NewBouncer(%#v...).Check(%q): got %q, %t; want %q, %t"
				t.Errorf(tmpl, c.guests, c.csv, got, ok, c.want, c.ok)
			}
		}
		t.Run(c.desc, f)
	}
}

func BenchmarkBouncerCheck(b *testing.B) {
	for _, c := range cases {
		f := func(b *testing.B) {
			bouncer := party.NewBouncer(c.guests...)
			for b.Loop() {
				bouncer.Check(c.csv)
			}
		}
		b.Run(c.desc, f)
	}
}
