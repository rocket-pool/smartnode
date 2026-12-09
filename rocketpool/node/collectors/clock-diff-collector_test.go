package collectors

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

func TestNtpTimeRoundTrip(t *testing.T) {
	now := time.Unix(1765000000, 123456789)
	got := fromNtpTime(toNtpTime(now))
	if diff := got.Sub(now); diff < -time.Nanosecond || diff > time.Nanosecond {
		t.Fatalf("round trip off by %v", diff)
	}
}

func buildResponse(originate []byte, t2, t3 time.Time) []byte {
	resp := make([]byte, 48)
	resp[0] = 0x24 // LI 0, VN 4, mode 4
	resp[1] = 2
	copy(resp[24:32], originate)
	binary.BigEndian.PutUint64(resp[32:], toNtpTime(t2))
	binary.BigEndian.PutUint64(resp[40:], toNtpTime(t3))
	return resp
}

func TestParseSNTPResponse(t *testing.T) {
	t1 := time.Unix(1765000000, 0)
	originate := make([]byte, 8)
	binary.BigEndian.PutUint64(originate, toNtpTime(t1))

	// Server clock is 500ms ahead; one-way latency 20ms, server processing 1ms
	t2 := t1.Add(20*time.Millisecond + 500*time.Millisecond)
	t3 := t2.Add(time.Millisecond)
	t4 := t1.Add(41 * time.Millisecond)

	offset, rtt, err := parseSNTPResponse(buildResponse(originate, t2, t3), originate, t1, t4)
	if err != nil {
		t.Fatal(err)
	}
	if d := offset - 500*time.Millisecond; d < -time.Microsecond || d > time.Microsecond {
		t.Errorf("offset: want 500ms, got %v", offset)
	}
	if d := rtt - 40*time.Millisecond; d < -time.Microsecond || d > time.Microsecond {
		t.Errorf("rtt: want 40ms, got %v", rtt)
	}

	bad := buildResponse(originate, t2, t3)
	bad[1] = 0
	if _, _, err := parseSNTPResponse(bad, originate, t1, t4); err == nil {
		t.Error("expected kiss-o'-death error")
	}

	if _, _, err := parseSNTPResponse(buildResponse(make([]byte, 8), t2, t3), originate, t1, t4); err == nil {
		t.Error("expected originate mismatch error")
	}
}

func TestClockDiffCollector(t *testing.T) {
	c := NewClockDiffCollector([]string{"good", "bad"}, nil)
	c.query = func(endpoint string) (time.Duration, time.Duration, error) {
		if endpoint == "bad" {
			return 0, 0, errors.New("timeout")
		}
		return -1500 * time.Microsecond, 30 * time.Millisecond, nil
	}

	ch := make(chan prometheus.Metric, 10)
	c.Collect(ch)
	close(ch)

	got := map[string]float64{}
	for m := range ch {
		var pb dto.Metric
		if err := m.Write(&pb); err != nil {
			t.Fatal(err)
		}
		if len(pb.Label) != 1 || pb.Label[0].GetValue() != "good" {
			t.Fatalf("unexpected labels %v", pb.Label)
		}
		name := m.Desc().String()
		got[name[strings.Index(name, `"`)+1:strings.Index(name, `", help`)]] = pb.Gauge.GetValue()
	}
	if len(got) != 2 || got["rocketpool_node_clock_diff_ms"] != -1.5 || got["rocketpool_node_clock_diff_rtt_ms"] != 30 {
		t.Fatalf("unexpected metrics %v", got)
	}
}
