package node

import "testing"

func TestMinipoolHeadline(t *testing.T) {
	cases := []struct {
		total, staking, initialized, prelaunch, finalised int
		want                                              string
	}{
		{3, 3, 0, 0, 0, "The node has a total of 3 active minipool(s):"},
		{3, 1, 1, 1, 0, "The node has a total of 3 minipool(s): 1 staking, 2 not yet active (initialized/prelaunch):"},
		{2, 0, 2, 0, 0, "The node has a total of 2 minipool(s): 0 staking, 2 not yet active (initialized/prelaunch):"},
		{5, 2, 0, 1, 2, "The node has a total of 3 minipool(s): 2 staking, 1 not yet active (initialized/prelaunch):"},
	}
	for _, c := range cases {
		if got := minipoolHeadline(c.total, c.staking, c.initialized, c.prelaunch, c.finalised); got != c.want {
			t.Errorf("minipoolHeadline(%d,%d,%d,%d,%d) = %q, want %q",
				c.total, c.staking, c.initialized, c.prelaunch, c.finalised, got, c.want)
		}
	}
}
