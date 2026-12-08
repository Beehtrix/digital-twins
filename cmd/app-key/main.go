// Command app-key prints the private key the twin's App of a name is
// registered with (internal/appkey), as GitHub hands an App's key out, so a
// consumer outside Go can sign the App's JWTs: `go run ./cmd/app-key
// acme-reader > key.pem` for the base world's App (card 081). The key is a
// fixture made from the name, never a credential: only the twin accepts it.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/jay-aye-see-kay/digital-twins/internal/appkey"
)

// ErrUsage means the command wasn't given one name.
var ErrUsage = errors.New("usage: app-key <App slug>")

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "app-key:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) != 1 || args[0] == "" {
		return ErrUsage
	}
	if _, err := io.WriteString(out, appkey.PrivatePEM(appkey.For(args[0]))); err != nil {
		return fmt.Errorf("write the key: %w", err)
	}
	return nil
}
