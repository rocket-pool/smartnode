package rocketpool

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// newTestAPIClient returns a client that talks to the given test server instead of loading the config
func newTestAPIClient(url string) *Client {
	c := &Client{apiURL: url}
	c.apiURLOnce.Do(func() {})
	return c
}

func TestNodeSendAmountIsNotTruncated(t *testing.T) {
	var gotAmount string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("error parsing request: %v", err)
			return
		}
		gotAmount = r.Form.Get("amountRaw")
		_, _ = w.Write([]byte(`{"status":"success","error":""}`))
	}))
	defer srv.Close()
	c := newTestAPIClient(srv.URL)
	to := common.HexToAddress("0x1111111111111111111111111111111111111111")

	amounts := []float64{1, 0.5, 1.23456789012345, 0.00000000001, 0.00000000006}
	for _, amount := range amounts {
		if _, err := c.CanNodeSend(amount, "eth", to); err != nil {
			t.Fatalf("CanNodeSend(%v) failed: %v", amount, err)
		}
		if parsed, err := strconv.ParseFloat(gotAmount, 64); err != nil || parsed != amount {
			t.Errorf("CanNodeSend(%v) sent amountRaw=%q to the API", amount, gotAmount)
		}

		if _, err := c.NodeSend(amount, "eth", to); err != nil {
			t.Fatalf("NodeSend(%v) failed: %v", amount, err)
		}
		if parsed, err := strconv.ParseFloat(gotAmount, 64); err != nil || parsed != amount {
			t.Errorf("NodeSend(%v) sent amountRaw=%q to the API", amount, gotAmount)
		}
	}
}
