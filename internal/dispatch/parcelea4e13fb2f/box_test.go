package parcelea4e13fb2f

import "testing"

func TestParcelLabel(t *testing.T) {
	if ParcelLabel(2) != 12 {
		t.Fatal("unexpected demo label")
	}
}
