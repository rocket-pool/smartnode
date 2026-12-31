package pdao

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

const (
	addrA = "0x1111111111111111111111111111111111111111"
	addrB = "0x2222222222222222222222222222222222222222"
	addrZ = "0x0000000000000000000000000000000000000000"
)

func TestParseAddressParam(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"valid", addrA, false},
		{"missing", "", true},
		{"short", "0x1234", true},
		{"zero", addrZ, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := url.Values{"recipient": {tt.value}}
			for _, method := range []string{"GET", "POST"} {
				var r = httptest.NewRequest(method, "/api/pdao/can-propose-one-time-spend?"+values.Encode(), nil)
				if method == "POST" {
					r = httptest.NewRequest(method, "/api/pdao/propose-one-time-spend", strings.NewReader(values.Encode()))
					r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				}
				addr, err := parseAddressParam(r, "recipient")
				if (err != nil) != tt.wantErr {
					t.Fatalf("%s: err = %v, wantErr %v", method, err, tt.wantErr)
				}
				if !tt.wantErr && addr != common.HexToAddress(tt.value) {
					t.Fatalf("%s: got %s", method, addr.Hex())
				}
			}
		})
	}
}

func TestParseOneTimeSpendRejectsBadRecipient(t *testing.T) {
	values := url.Values{"invoiceId": {"inv-1"}, "recipient": {"0x1234"}, "amount": {"1000"}}
	r := httptest.NewRequest("GET", "/api/pdao/can-propose-one-time-spend?"+values.Encode(), nil)
	if _, _, _, _, err := parseOneTimeSpendParams(r); err == nil {
		t.Fatal("a truncated recipient was accepted")
	}
}

func TestParseRawAddressList(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    []string
		wantErr bool
	}{
		{"empty", "", []string{}, false},
		{"whitespace only", "   ", []string{}, false},
		{"two with spaces", addrA + ", " + addrB, []string{addrA, addrB}, false},
		{"comma only", ",", nil, true},
		{"trailing comma", addrA + ",", nil, true},
		{"empty middle", addrA + ",," + addrB, nil, true},
		{"one short", addrA + ",0x1234", nil, true},
		{"one zero", addrA + "," + addrZ, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseRawAddressList(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d addresses, want %d", len(got), len(tt.want))
			}
			for i := range got {
				if got[i] != common.HexToAddress(tt.want[i]) {
					t.Fatalf("address %d: got %s", i, got[i].Hex())
				}
			}
		})
	}
}

func TestParseAddressList(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    []string
		wantErr bool
	}{
		{"valid", addrA + "," + addrB, []string{addrA, addrB}, false},
		{"missing", "", nil, true},
		{"whitespace only", "   ", nil, true},
		{"comma only", ",", nil, true},
		{"one short", addrA + ",0x1234", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := url.Values{"addresses": {tt.raw}}
			r := httptest.NewRequest("GET", "/api/pdao/can-propose-kick-multi-from-security-council?"+values.Encode(), nil)
			got, err := parseAddressList(r, "addresses")
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d addresses, want %d", len(got), len(tt.want))
			}
			for i := range got {
				if got[i] != common.HexToAddress(tt.want[i]) {
					t.Fatalf("address %d: got %s", i, got[i].Hex())
				}
			}
		})
	}
}

func TestSignallingAddressHandlersRejectBadAddress(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value string
	}{
		{"missing", ""},
		{"short", "0x1234"},
		{"zero", addrZ},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := url.Values{"address": {tc.value}}

			// GET can-set-signalling-address
			rec := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/api/pdao/can-set-signalling-address?"+values.Encode(), nil)
			canSetSignallingAddressHandler(snroute.Context{Writer: rec, Request: r})
			var getResp api.APIResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &getResp); err != nil {
				t.Fatalf("GET decode failed: %v", err)
			}
			if getResp.Status != "error" || !strings.Contains(getResp.Error, "invalid address") {
				t.Fatalf("GET expected invalid address error, got status=%q err=%q", getResp.Status, getResp.Error)
			}

			// POST set-signalling-address
			rec = httptest.NewRecorder()
			r = httptest.NewRequest("POST", "/api/pdao/set-signalling-address", strings.NewReader(values.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			setSignallingAddressHandler(snroute.WriteContext{Context: snroute.Context{Writer: rec, Request: r}})
			var postResp api.APIResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &postResp); err != nil {
				t.Fatalf("POST decode failed: %v", err)
			}
			if postResp.Status != "error" || !strings.Contains(postResp.Error, "invalid address") {
				t.Fatalf("POST expected invalid address error, got status=%q err=%q", postResp.Status, postResp.Error)
			}
		})
	}
}
