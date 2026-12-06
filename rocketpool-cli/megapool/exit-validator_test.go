package megapool

import (
	"reflect"
	"strings"
	"testing"

	"github.com/rocket-pool/smartnode/shared/types/api"
)

func TestParseValidatorIDList(t *testing.T) {
	ids, err := parseValidatorIDList("0, 2,3")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids, []uint64{0, 2, 3}) {
		t.Fatalf("ids = %v", ids)
	}

	for _, value := range []string{"", "1,,2", "1, 2, 1", "abc", "4294967296"} {
		if _, err := parseValidatorIDList(value); err == nil {
			t.Fatalf("expected error for %q", value)
		}
	}
}

func TestSelectExitableValidatorIDs(t *testing.T) {
	active := []api.MegapoolValidatorDetails{{ValidatorId: 1}, {ValidatorId: 4}, {ValidatorId: 9}}

	ids, err := selectExitableValidatorIDs(active, "9, 1")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids, []uint64{9, 1}) {
		t.Fatalf("ids = %v", ids)
	}

	_, err = selectExitableValidatorIDs(active, "1, 2")
	if err == nil || !strings.Contains(err.Error(), "2") {
		t.Fatalf("got %v", err)
	}

	_, err = selectListedValidatorIDs(active, "4, 7", "notified")
	if err == nil || !strings.Contains(err.Error(), "cannot be notified") {
		t.Fatalf("got %v", err)
	}
}
