package msgpack_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/msgpack"
)

func TestUintRoundTripsInTheShortestForm(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    uint64
		want string
	}{
		{0, "\x00"}, {127, "\x7f"}, {128, "\xcc\x80"}, {255, "\xcc\xff"}, {256, "\xcd\x01\x00"},
		{65535, "\xcd\xff\xff"}, {65536, "\xce\x00\x01\x00\x00"}, {1475519025, "\xce\x57\xf2\xa2\x31"},
		{1 << 32, "\xcf\x00\x00\x00\x01\x00\x00\x00\x00"},
	} {
		got := msgpack.AppendUint(nil, tc.n)
		if string(got) != tc.want {
			t.Errorf("AppendUint(%d) = %x, want %x", tc.n, got, tc.want)
		}
		n, rest, err := msgpack.ReadUint(append(got, 'x'))
		if err != nil || n != tc.n || string(rest) != "x" {
			t.Errorf("ReadUint(%x) = %d, %q, %v", got, n, rest, err)
		}
	}
}

func TestStringRoundTripsInTheShortestForm(t *testing.T) {
	t.Parallel()

	for _, n := range []int{0, 1, 31, 32, 255, 256, 65535} {
		s := strings.Repeat("a", n)
		b, err := msgpack.AppendString(nil, s)
		if err != nil {
			t.Fatal(err)
		}
		got, rest, err := msgpack.ReadString(append(b, 'x'))
		if err != nil || got != s || string(rest) != "x" {
			t.Errorf("a string of %d: %v, %q", n, err, rest)
		}
	}
	if b, _ := msgpack.AppendString(nil, "sandbox-a"); string(b) != "\xa9sandbox-a" { // GitHub's cursor key
		t.Errorf("fixstr: %x", b)
	}
	if _, err := msgpack.AppendString(nil, strings.Repeat("a", 65536)); !errors.Is(err, msgpack.ErrMalformed) {
		t.Errorf("too long: %v", err)
	}
}

func TestMalformedInput(t *testing.T) {
	t.Parallel()

	for _, b := range []string{"", "\xc0", "\xcc", "\xcd\x01", "\xce\x01\x02\x03", "\xcf\x01", "\xd0\x01"} {
		if _, _, err := msgpack.ReadUint([]byte(b)); !errors.Is(err, msgpack.ErrMalformed) {
			t.Errorf("ReadUint(%x): %v", b, err)
		}
	}
	for _, b := range []string{"", "\x01", "\xa3ab", "\xd9", "\xd9\x05ab", "\xda\x00", "\xc0"} {
		if _, _, err := msgpack.ReadString([]byte(b)); !errors.Is(err, msgpack.ErrMalformed) {
			t.Errorf("ReadString(%x): %v", b, err)
		}
	}
}
