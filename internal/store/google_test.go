package store

import (
	"errors"
	"testing"
	"time"
)

func TestGoogleStateAndHandoffSingleUse(t *testing.T) {
	s, err := Open("", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	st := GoogleState{Nonce: "n", Verifier: "v", Lang: "it", Mode: "signin", ReturnOrigin: "https://babbonatale.chat", BindHash: "b"}
	if err := s.CreateGoogleState("state-1", st, time.Minute); err != nil {
		t.Fatal(err)
	}
	got, err := s.ConsumeGoogleState("state-1")
	if err != nil || got != st {
		t.Fatalf("consume: %+v %v", got, err)
	}
	if _, err := s.ConsumeGoogleState("state-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("replayed state: %v", err)
	}
	_ = s.CreateGoogleState("state-2", st, time.Minute)
	s.ExpireGoogleTokensForTest()
	if _, err := s.ConsumeGoogleState("state-2"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired state: %v", err)
	}

	h := GoogleHandoff{Sub: "g-1", Email: "a@example.com", Lang: "it", Mode: "signin", ReturnOrigin: st.ReturnOrigin, BindHash: "b"}
	raw, err := s.CreateGoogleHandoff(h, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.ConsumeGoogleHandoff(raw); err != nil || got != h {
		t.Fatalf("handoff: %+v %v", got, err)
	}
	if _, err := s.ConsumeGoogleHandoff(raw); !errors.Is(err, ErrNotFound) {
		t.Fatalf("replayed handoff: %v", err)
	}
	raw, _ = s.CreateGoogleHandoff(h, time.Minute)
	s.ExpireGoogleTokensForTest()
	if _, err := s.ConsumeGoogleHandoff(raw); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired handoff: %v", err)
	}
}
