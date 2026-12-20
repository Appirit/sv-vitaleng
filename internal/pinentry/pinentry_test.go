package pinentry

import "testing"

func TestRequestValid(t *testing.T) {
	r := Request{}.withDefaults()
	cases := []struct {
		in   string
		want bool
	}{
		{"1234", true},
		{"123", false},
		{"12345", false},
		{"12a4", false},
		{"", false},
	}
	for _, c := range cases {
		got := r.valid(len(c.in), func(i int) bool { return c.in[i] >= '0' && c.in[i] <= '9' })
		if got != c.want {
			t.Errorf("valid(%q) = %v, attendu %v", c.in, got, c.want)
		}
	}
}

func TestWipe(t *testing.T) {
	b := []byte("1234")
	Wipe(b)
	for i, c := range b {
		if c != 0 {
			t.Fatalf("octet %d non effacé", i)
		}
	}
}
