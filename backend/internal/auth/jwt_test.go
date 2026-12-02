package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestIssueParse(t *testing.T) {
	tk := Tokens{Secret: []byte("0123456789abcdef0123456789abcdef"), TTL: time.Hour}
	s, _ := tk.Issue("u1", "o1")
	c, err := tk.Parse(s)
	if err != nil || c.Subject != "u1" || c.OrgID != "o1" {
		t.Fatalf("%v %v", c, err)
	}
}

func TestRejects(t *testing.T) {
	tk := Tokens{Secret: []byte("0123456789abcdef0123456789abcdef"), TTL: time.Hour}
	other := Tokens{Secret: []byte("ffffffffffffffffffffffffffffffff"), TTL: time.Hour}
	bad, _ := other.Issue("u", "o")
	expired, _ := Tokens{Secret: tk.Secret, TTL: -time.Minute}.Issue("u", "o")
	none := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{OrgID: "o", RegisteredClaims: jwt.RegisteredClaims{Subject: "u", Issuer: "nalar-ai"}})
	noneStr, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	for name, s := range map[string]string{"wrong secret": bad, "expired": expired, "alg none": noneStr, "garbage": "x.y.z"} {
		if _, err := tk.Parse(s); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}
