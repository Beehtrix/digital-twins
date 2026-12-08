package appkey_test

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/appkey"
)

func TestKeyIsDeterministicAndSigns(t *testing.T) {
	a, b := appkey.For("acme-reader"), appkey.For("acme-reader")
	if a.N.Cmp(b.N) != 0 || a.D.Cmp(b.D) != 0 {
		t.Fatal("the same name gave two keys")
	}
	if a.N.BitLen() != appkey.Bits {
		t.Fatalf("modulus is %d bits", a.N.BitLen())
	}
	if appkey.For("other").N.Cmp(a.N) == 0 {
		t.Fatal("two names gave the same key")
	}
	pub, err := appkey.ParsePublic(appkey.PublicPEM(a))
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("payload"))
	sig, err := rsa.SignPKCS1v15(nil, a, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, digest[:], sig); err != nil {
		t.Fatal(err)
	}
}
