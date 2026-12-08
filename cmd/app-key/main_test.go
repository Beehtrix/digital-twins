package main

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/appkey"
)

func TestPrintsTheAppsKey(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	if err := run([]string{"acme-reader"}, &out); err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode([]byte(out.String()))
	if block == nil {
		t.Fatalf("not a PEM: %q", out.String())
	}
	k, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if k.N.Cmp(appkey.For("acme-reader").N) != 0 {
		t.Error("not the App's key")
	}
	if err := run(nil, &out); !errors.Is(err, ErrUsage) {
		t.Errorf("no name: %v", err)
	}
}
