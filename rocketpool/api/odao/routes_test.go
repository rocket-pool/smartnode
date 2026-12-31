package odao

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func newRequests(path string, values url.Values) map[string]*http.Request {
	post := httptest.NewRequest("POST", path, strings.NewReader(values.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return map[string]*http.Request{
		"GET":  httptest.NewRequest("GET", path+"?"+values.Encode(), nil),
		"POST": post,
	}
}

func TestParseAddress(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"valid", "0x1111111111111111111111111111111111111111", false},
		{"missing", "", true},
		{"short", "0x1234", true},
		{"malformed", "0x111111111111111111111111111111111111111g", true},
		{"zero", "0x0000000000000000000000000000000000000000", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for method, r := range newRequests("/api/odao/leave", url.Values{"bondRefundAddress": {tt.value}}) {
				addr, err := parseAddress(r, "bondRefundAddress")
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

// A truncated address must not reach the proposal or penalty as a left-padded address nobody holds.
func TestParamsRejectTruncatedAddress(t *testing.T) {
	short := "0x1234"
	for method, r := range newRequests("/api/odao/propose-invite", url.Values{"address": {short}, "memberId": {"id"}, "memberUrl": {"url"}}) {
		if _, _, _, err := parseInviteParams(r); err == nil {
			t.Errorf("%s invite: a truncated address was accepted", method)
		}
	}
	for method, r := range newRequests("/api/odao/propose-kick", url.Values{"address": {short}, "fineAmountWei": {"0"}}) {
		if _, _, err := parseKickParams(r); err == nil {
			t.Errorf("%s kick: a truncated address was accepted", method)
		}
	}
	for method, r := range newRequests("/api/odao/penalise-megapool", url.Values{"megapoolAddress": {short}, "block": {"1"}, "amountWei": {"1"}}) {
		if _, _, _, err := parsePenaliseParams(r); err == nil {
			t.Errorf("%s penalise: a truncated megapool address was accepted", method)
		}
	}
}
