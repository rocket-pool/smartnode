package node

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestParseSendParams(t *testing.T) {
	const addr = "0x1111111111111111111111111111111111111111"
	tests := []struct {
		name    string
		token   string
		to      string
		wantErr bool
	}{
		{"named token", "eth", addr, false},
		{"token address", "0x2222222222222222222222222222222222222222", addr, false},
		{"missing recipient", "eth", "", true},
		{"short recipient", "eth", "0x1234", true},
		{"zero recipient", "eth", "0x0000000000000000000000000000000000000000", true},
		{"short token address", "0x2222", addr, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := url.Values{"token": {tt.token}, "to": {tt.to}}
			for _, method := range []string{"GET", "POST"} {
				var r = httptest.NewRequest(method, "/api/node/send?"+values.Encode(), nil)
				if method == "POST" {
					r = httptest.NewRequest(method, "/api/node/send", strings.NewReader(values.Encode()))
					r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				}
				token, to, err := parseSendParams(r)
				if (err != nil) != tt.wantErr {
					t.Fatalf("%s: err = %v, wantErr %v", method, err, tt.wantErr)
				}
				if !tt.wantErr && (token != tt.token || to != common.HexToAddress(tt.to)) {
					t.Fatalf("%s: got (%s, %s)", method, token, to.Hex())
				}
			}
		})
	}
}
