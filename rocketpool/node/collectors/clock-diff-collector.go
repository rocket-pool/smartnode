package collectors

import (
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	clockDiffCheckInterval = time.Minute
	clockDiffQueryTimeout  = 5 * time.Second
	ntpDefaultPort         = "123"

	// Seconds between the NTP epoch (1900) and the Unix epoch (1970)
	ntpEpochOffset = 2208988800
)

// ClockDiffCollector exposes the offset of the local clock relative to a set of NTP servers.
type ClockDiffCollector struct {
	clockDiff *prometheus.Desc
	rtt       *prometheus.Desc
	endpoints []string
	logf      func(string, ...interface{})

	// Overridable for tests
	query func(endpoint string) (offset time.Duration, rtt time.Duration, err error)

	mu          sync.Mutex
	results     map[string]ntpResult
	lastChecked time.Time
}

type ntpResult struct {
	offset time.Duration
	rtt    time.Duration
}

// NewClockDiffCollector creates a collector that queries the given NTP servers at most once per minute.
func NewClockDiffCollector(endpoints []string, logf func(string, ...interface{})) *ClockDiffCollector {
	return &ClockDiffCollector{
		clockDiff: prometheus.NewDesc(prometheus.BuildFQName(namespace, "node", "clock_diff_ms"),
			"Offset of the local clock relative to an NTP server in milliseconds (positive means the local clock is behind)",
			[]string{"endpoint"}, nil,
		),
		rtt: prometheus.NewDesc(prometheus.BuildFQName(namespace, "node", "clock_diff_rtt_ms"),
			"Round-trip time of the NTP query used to measure clock_diff_ms, in milliseconds; the offset's error is at most half of this",
			[]string{"endpoint"}, nil,
		),
		endpoints: endpoints,
		logf:      logf,
		query:     querySNTP,
		results:   map[string]ntpResult{},
	}
}

// Describe writes metric descriptions to the Prometheus channel.
func (collector *ClockDiffCollector) Describe(channel chan<- *prometheus.Desc) {
	channel <- collector.clockDiff
	channel <- collector.rtt
}

// Collect emits the most recent measurement for every endpoint that answered.
func (collector *ClockDiffCollector) Collect(channel chan<- prometheus.Metric) {
	collector.mu.Lock()
	defer collector.mu.Unlock()

	if time.Since(collector.lastChecked) >= clockDiffCheckInterval {
		collector.lastChecked = time.Now()
		collector.results = collector.measure()
	}

	for endpoint, result := range collector.results {
		channel <- prometheus.MustNewConstMetric(
			collector.clockDiff, prometheus.GaugeValue, durationToMs(result.offset), endpoint)
		channel <- prometheus.MustNewConstMetric(
			collector.rtt, prometheus.GaugeValue, durationToMs(result.rtt), endpoint)
	}
}

// Query all endpoints in parallel. Endpoints that fail are omitted so stale values never linger.
func (collector *ClockDiffCollector) measure() map[string]ntpResult {
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make(map[string]ntpResult, len(collector.endpoints))
	for _, endpoint := range collector.endpoints {
		wg.Add(1)
		go func(endpoint string) {
			defer wg.Done()
			offset, rtt, err := collector.query(endpoint)
			if err != nil {
				if collector.logf != nil {
					collector.logf("Error measuring clock offset against %s: %v", endpoint, err)
				}
				return
			}
			mu.Lock()
			results[endpoint] = ntpResult{offset: offset, rtt: rtt}
			mu.Unlock()
		}(endpoint)
	}
	wg.Wait()
	return results
}

func durationToMs(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}

// querySNTP performs a single SNTPv4 (RFC 4330) client request and returns the clock offset and round-trip delay.
func querySNTP(endpoint string) (time.Duration, time.Duration, error) {
	address := endpoint
	if _, _, err := net.SplitHostPort(endpoint); err != nil {
		address = net.JoinHostPort(endpoint, ntpDefaultPort)
	}

	conn, err := net.DialTimeout("udp", address, clockDiffQueryTimeout)
	if err != nil {
		return 0, 0, fmt.Errorf("error connecting: %w", err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(clockDiffQueryTimeout)); err != nil {
		return 0, 0, fmt.Errorf("error setting deadline: %w", err)
	}

	request := make([]byte, 48)
	request[0] = 0x23 // LI = 0, VN = 4, Mode = 3 (client)
	t1 := time.Now()
	binary.BigEndian.PutUint64(request[40:], toNtpTime(t1))
	if _, err := conn.Write(request); err != nil {
		return 0, 0, fmt.Errorf("error sending request: %w", err)
	}

	response := make([]byte, 48)
	n, err := conn.Read(response)
	t4 := time.Now()
	if err != nil {
		return 0, 0, fmt.Errorf("error reading response: %w", err)
	}

	offset, rtt, err := parseSNTPResponse(response[:n], request[40:48], t1, t4)
	if err != nil {
		return 0, 0, err
	}
	return offset, rtt, nil
}

// parseSNTPResponse validates a server response and computes offset = ((T2-T1)+(T3-T4))/2 and delay = (T4-T1)-(T3-T2).
func parseSNTPResponse(response []byte, sentTransmit []byte, t1 time.Time, t4 time.Time) (time.Duration, time.Duration, error) {
	if len(response) < 48 {
		return 0, 0, fmt.Errorf("short response (%d bytes)", len(response))
	}
	if mode := response[0] & 0x07; mode != 4 {
		return 0, 0, fmt.Errorf("unexpected mode %d", mode)
	}
	if li := response[0] >> 6; li == 3 {
		return 0, 0, fmt.Errorf("server clock is unsynchronized")
	}
	if stratum := response[1]; stratum == 0 || stratum > 15 {
		return 0, 0, fmt.Errorf("invalid stratum %d (kiss-o'-death)", stratum)
	}
	// Originate timestamp must echo our transmit timestamp
	if string(response[24:32]) != string(sentTransmit) {
		return 0, 0, fmt.Errorf("originate timestamp mismatch")
	}

	t2 := fromNtpTime(binary.BigEndian.Uint64(response[32:40]))
	t3 := fromNtpTime(binary.BigEndian.Uint64(response[40:48]))
	if t3.Before(t2) {
		return 0, 0, fmt.Errorf("server transmit time precedes receive time")
	}

	offset := (t2.Sub(t1) + t3.Sub(t4)) / 2
	rtt := t4.Sub(t1) - t3.Sub(t2)
	if rtt < 0 {
		rtt = 0
	}
	return offset, rtt, nil
}

func toNtpTime(t time.Time) uint64 {
	seconds := uint64(t.Unix() + ntpEpochOffset)
	fraction := (uint64(t.Nanosecond()) << 32) / uint64(time.Second)
	return seconds<<32 | fraction
}

func fromNtpTime(ntp uint64) time.Time {
	seconds := int64(ntp>>32) - ntpEpochOffset
	nanos := int64(((ntp & 0xffffffff) * uint64(time.Second)) >> 32)
	return time.Unix(seconds, nanos)
}
