package external

import (
	"testing"
	"time"
)

func TestFederationSignRoundTrip(t *testing.T) {
	secret := "fed-secret-abc"
	method, path, ts, nonce := "GET", "/federation/v1/overview", "1700000000", "nonce-1"
	body := []byte(`{"q":1}`)

	sig := SignFederationRequest(secret, method, path, ts, nonce, body)
	if sig == "" {
		t.Fatal("empty signature")
	}
	if !VerifyFederationRequest(secret, method, path, ts, nonce, sig, body) {
		t.Fatal("valid signature should verify")
	}
}

func TestFederationSignTamperDetected(t *testing.T) {
	secret := "fed-secret-abc"
	body := []byte(`{"q":1}`)
	sig := SignFederationRequest(secret, "GET", "/federation/v1/overview", "1700000000", "n1", body)

	cases := []struct {
		name                             string
		method, path, ts, nonce, secret2 string
		body                             []byte
	}{
		{"method", "POST", "/federation/v1/overview", "1700000000", "n1", secret, body},
		{"path", "GET", "/federation/v1/widgets", "1700000000", "n1", secret, body},
		{"ts", "GET", "/federation/v1/overview", "1700000001", "n1", secret, body},
		{"nonce", "GET", "/federation/v1/overview", "1700000000", "n2", secret, body},
		{"body", "GET", "/federation/v1/overview", "1700000000", "n1", secret, []byte(`{"q":2}`)},
		{"secret", "GET", "/federation/v1/overview", "1700000000", "n1", "wrong", body},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if VerifyFederationRequest(tc.secret2, tc.method, tc.path, tc.ts, tc.nonce, sig, tc.body) {
				t.Fatalf("tampered %s should NOT verify", tc.name)
			}
		})
	}
}

func TestTicketRoundTrip(t *testing.T) {
	secret := "ticket-sign-secret"
	claims := TicketClaims{
		Sub:          "user@ops",
		Target:       "operation-center/overview",
		DrilldownRef: "ref-123",
		Nonce:        "tn-1",
		KeyID:        "key-abc",
		Iat:          time.Now().Unix(),
		Exp:          time.Now().Add(2 * time.Minute).Unix(),
	}
	tok, err := EncodeTicket(secret, claims)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	got, err := VerifyTicket(secret, tok)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if got.Sub != claims.Sub || got.Target != claims.Target || got.Nonce != claims.Nonce {
		t.Fatalf("claims mismatch: %+v", got)
	}
}

func TestTicketTamperAndWrongSecret(t *testing.T) {
	secret := "ticket-sign-secret"
	claims := TicketClaims{Sub: "u", Target: "t", Nonce: "n", KeyID: "k", Exp: time.Now().Add(time.Minute).Unix()}
	tok, _ := EncodeTicket(secret, claims)

	if _, err := VerifyTicket("wrong-secret", tok); err == nil {
		t.Fatal("wrong secret should fail")
	}
	if _, err := VerifyTicket(secret, tok+"x"); err == nil {
		t.Fatal("tampered signature should fail")
	}
	if _, err := VerifyTicket(secret, "not-a-ticket"); err == nil {
		t.Fatal("malformed ticket should fail")
	}
}
