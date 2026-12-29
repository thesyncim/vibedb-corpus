package zonemap

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestZoneMapIsNullNotNullMatchesRef(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	const leaves = 200
	nulls := make([]byte, (leaves+3)/4)
	for i := range nulls {
		nulls[i] = byte(rng.Intn(256))
	}
	var wantIsNull, wantNotNull []uint32
	for i := range leaves {
		f := vzmGetNullFlag(nulls, i)
		if f != 0 {
			wantIsNull = append(wantIsNull, uint32(i))
		}
		if f&vzmNullAll == 0 {
			wantNotNull = append(wantNotNull, uint32(i))
		}
	}
	gotIsNull := vzmFilterIsNullScalar(nulls, leaves, nil)
	gotNotNull := vzmFilterNotNullScalar(nulls, leaves, nil)
	if fmt.Sprint(gotIsNull) != fmt.Sprint(wantIsNull) {
		t.Fatalf("IsNull mismatch: got %d want %d", len(gotIsNull), len(wantIsNull))
	}
	if fmt.Sprint(gotNotNull) != fmt.Sprint(wantNotNull) {
		t.Fatalf("NotNull mismatch: got %d want %d", len(gotNotNull), len(wantNotNull))
	}
}
