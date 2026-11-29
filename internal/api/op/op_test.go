package op

import "testing"

func TestBearerMask(t *testing.T) {
	var seen BearerKind
	for _, kind := range []BearerKind{Operator, Registration, Base, Session} {
		if kind == 0 || kind&(kind-1) != 0 || seen&kind != 0 {
			t.Fatalf("invalid or duplicate bearer bit %b", kind)
		}
		seen |= kind
	}
	mask := Operator | Session
	if mask&Session == 0 || mask&Operator == 0 || mask&Registration != 0 || mask&Base != 0 {
		t.Fatalf("bad bearer mask %b", mask)
	}
}
