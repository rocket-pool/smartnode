package services

import (
	"errors"
	"testing"
)

func TestSuccessOnceRetriesUntilSuccess(t *testing.T) {
	var o successOnce
	calls := 0
	fail := errors.New("not ready")
	f := func() error {
		calls++
		if calls < 3 {
			return fail
		}
		return nil
	}

	for i := 0; i < 2; i++ {
		if err := o.Do(f); !errors.Is(err, fail) {
			t.Fatalf("attempt %d: got %v, want %v", i+1, err, fail)
		}
	}
	for i := 0; i < 2; i++ {
		if err := o.Do(f); err != nil {
			t.Fatalf("got %v after success", err)
		}
	}
	if calls != 3 {
		t.Fatalf("f called %d times, want 3", calls)
	}
}
