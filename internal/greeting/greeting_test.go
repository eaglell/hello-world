package greeting

import "testing"

func TestHello(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{name: "World", want: "Hello, World!"},
		{name: "Gopher", want: "Hello, Gopher!"},
		{name: "", want: "Hello, World!"},
	}
	for _, tc := range cases {
		if got := Hello(tc.name); got != tc.want {
			t.Errorf("Hello(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}
