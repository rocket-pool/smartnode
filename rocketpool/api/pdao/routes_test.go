package pdao

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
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
		{"two with spaces", addrA + ", " + addrB, []string{addrA, addrB}, false},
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
