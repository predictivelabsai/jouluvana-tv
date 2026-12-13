package store

import "testing"

func TestFlagCallOnce(t *testing.T) {
	st, err := Open("", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.FlagCall("call1", "distress"); err != nil {
		t.Fatal(err)
	}
	if err := st.FlagCall("call1", "distress"); err != nil {
		t.Fatal(err)
	}
	if err := st.FlagCall("call1", "personal"); err != nil {
		t.Fatal(err)
	}
	fl, err := st.CallFlags("call1")
	if err != nil || len(fl) != 2 {
		t.Fatalf("flags=%v err=%v", fl, err)
	}
}
