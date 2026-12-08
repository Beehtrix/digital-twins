package ids

import "strings"

// AppClientID is the client ID of an App registered without one: GitHub's
// shape, "Iv23li" and 14 letters and digits (the lab's reader App's is
// Iv23liUPkZscxJs1XdUs), here the App's database ID in base 62, padded, so it
// is unique and stable. GitHub's own are random.
func AppClientID(id int64) string {
	const digits = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	var b strings.Builder
	out := make([]byte, 14)
	n := uint64(id) //nolint:gosec // G115: database IDs are positive
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = digits[n%62]
		n /= 62
	}
	b.WriteString("Iv23li")
	b.Write(out)
	return b.String()
}
