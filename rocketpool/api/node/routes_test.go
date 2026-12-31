package node

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestParseNodeAddress(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"valid", "0x1111111111111111111111111111111111111111", false},
		{"missing", "", true},
		{"short", "0x1234", true},
		{"zero", "0x0000000000000000000000000000000000000000", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := url.Values{"address": {tt.value}}
			for _, method := range []string{"GET", "POST"} {
				var r = httptest.NewRequest(method, "/api/node/can-set-primary-withdrawal-address?"+values.Encode(), nil)
				if method == "POST" {
					r = httptest.NewRequest(method, "/api/node/set-primary-withdrawal-address", strings.NewReader(values.Encode()))
					r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				}
				addr, err := parseNodeAddress(r, "address")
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
