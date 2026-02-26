package index

import (
	"reflect"
	"testing"
)

func TestTokenize(t *testing.T) {
	cases := []struct {
		input string
		want  []string
	}{
		{"Hello World", []string{"hello", "world"}},
		{"error: connection timeout", []string{"error", "connection", "timeout"}},
		{"user123 logged-in", []string{"user123", "logged", "in"}},
		{"", nil},
		{"!!!   ???", nil},
		{"HTTPHandler returns 200", []string{"httphandler", "returns", "200"}},
	}
	for _, c := range cases {
		got := Tokenize(c.input)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("Tokenize(%q) = %v, want %v", c.input, got, c.want)
		}
	}
}
