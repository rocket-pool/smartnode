package rocketpool

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/shared/services/config"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

func TestReadFeeRecipientResponse(t *testing.T) {
	tests := []struct {
		name         string
		statusCode   int
		status       string
		body         string
		wantAddress  string
		wantNotFound bool
		wantError    string
	}{
		{
			name:        "success",
			statusCode:  http.StatusOK,
			status:      "200 OK",
			body:        `{"data":{"ethaddress":"0x1234"}}`,
			wantAddress: "0x1234",
		},
		{
			name:         "not found response",
			statusCode:   http.StatusNotFound,
			status:       "404 Not Found",
			body:         `{"message":"validator not found"}`,
			wantNotFound: true,
			wantError:    "HTTP 404",
		},
		{
			name:       "unauthorized response",
			statusCode: http.StatusUnauthorized,
			status:     "401 Unauthorized",
			body:       `{"message":"invalid token"}`,
			wantError:  "401 Unauthorized",
		},
		{
			name:       "malformed success response",
			statusCode: http.StatusOK,
			status:     "200 OK",
			body:       `{`,
			wantError:  "decoding fee recipient response",
		},
		{
			name:       "large error body is capped at 4 KiB",
			statusCode: http.StatusInternalServerError,
			status:     "500 Internal Server Error",
			body:       strings.Repeat("x", 8192),
			wantError:  "500 Internal Server Error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &http.Response{
				StatusCode: tt.statusCode,
				Status:     tt.status,
				Body:       io.NopCloser(strings.NewReader(tt.body)),
			}
			address, err := readFeeRecipientResponse(resp)
			if tt.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantError) {
					t.Fatalf("error = %v, want containing %q", err, tt.wantError)
				}
				var notFound validatorNotFoundError
				if errors.As(err, &notFound) != tt.wantNotFound {
					t.Fatalf("validatorNotFoundError = %v, want %v (err=%v)", errors.As(err, &notFound), tt.wantNotFound, err)
				}
				if len(tt.body) > 4096 && len(err.Error()) > 4200 {
					t.Fatalf("error length = %d, expected body to be capped at 4096 bytes", len(err.Error()))
				}
				if address != "" {
					t.Fatalf("address = %q, want empty", address)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if address != tt.wantAddress {
				t.Fatalf("address = %q, want %q", address, tt.wantAddress)
			}
		})
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() {
		os.Stdout = old
	}()

	fn()

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	return buf.String()
}

func TestUpdateFeeRecipientPerKeyLogs404(t *testing.T) {
	oldAddr := common.HexToAddress("0x2222222222222222222222222222222222222222")
	targetAddr := common.HexToAddress("0x4444444444444444444444444444444444444444")
	missingKey, loadedKey := types.ValidatorPubkey{1}, types.ValidatorPubkey{2}
	missingHex := "0x" + missingKey.Hex()
	loadedHex := "0x" + loadedKey.Hex()

	setup := func(t *testing.T, loaded map[string]bool) (*config.RocketPoolConfig, *map[string]string, *sync.Mutex) {
		t.Helper()
		dir := t.TempDir()
		cfg, err := config.NewRocketPoolConfig(dir, true)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Smartnode.DataPath.Value = dir
		if err := os.MkdirAll(filepath.Dir(cfg.Smartnode.GetKeymanagerTokenFilePath()), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cfg.Smartnode.GetKeymanagerTokenFilePath(), []byte("token"), 0o600); err != nil {
			t.Fatal(err)
		}

		var mu sync.Mutex
		recipients := map[string]string{loadedHex: oldAddr.Hex()}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /eth/v1/validator/{pubkey}/feerecipient", func(w http.ResponseWriter, r *http.Request) {
			pk := r.PathValue("pubkey")
			if !loaded[pk] {
				http.Error(w, `{"message":"validator not found"}`, http.StatusNotFound)
				return
			}
			mu.Lock()
			addr := recipients[pk]
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]string{"pubkey": pk, "ethaddress": addr}})
		})
		mux.HandleFunc("POST /eth/v1/validator/{pubkey}/feerecipient", func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Ethaddress string `json:"ethaddress"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			mu.Lock()
			recipients[r.PathValue("pubkey")] = body.Ethaddress
			mu.Unlock()
			w.WriteHeader(http.StatusAccepted)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		u, err := url.Parse(server.URL)
		if err != nil {
			t.Fatal(err)
		}
		port, err := strconv.ParseUint(u.Port(), 10, 16)
		if err != nil {
			t.Fatal(err)
		}
		cfg.ConsensusClientMode.Value = cfgtypes.Mode_Local
		cfg.ConsensusCommon.KeymanagerApiPort.Value = uint16(port)
		return cfg, &recipients, &mu
	}

	t.Run("partial 404 logs skipped key without all-missing warning", func(t *testing.T) {
		cfg, recipients, mu := setup(t, map[string]bool{loadedHex: true})
		var runErr error
		out := captureStdout(t, func() {
			runErr = UpdateFeeRecipientPerKey([]types.ValidatorPubkey{missingKey, loadedKey}, targetAddr, cfg)
		})
		if runErr != nil {
			t.Fatalf("unexpected error: %v", runErr)
		}
		mu.Lock()
		got := (*recipients)[loadedHex]
		mu.Unlock()
		if !strings.EqualFold(got, targetAddr.Hex()) {
			t.Fatalf("loaded key recipient = %s, want %s", got, targetAddr.Hex())
		}
		if !strings.Contains(out, "skipping fee recipient update for key "+missingHex) {
			t.Fatalf("expected 404 skip log for %s, got %q", missingHex, out)
		}
		if strings.Contains(out, "WARNING: none of the") {
			t.Fatalf("unexpected all-missing warning when one key was loaded: %q", out)
		}
	})

	t.Run("all 404 logs warning", func(t *testing.T) {
		cfg, _, _ := setup(t, map[string]bool{})
		var runErr error
		out := captureStdout(t, func() {
			runErr = UpdateFeeRecipientPerKey([]types.ValidatorPubkey{missingKey, loadedKey}, targetAddr, cfg)
		})
		if runErr != nil {
			t.Fatalf("unexpected error: %v", runErr)
		}
		if !strings.Contains(out, "skipping fee recipient update for key "+missingHex) {
			t.Fatalf("expected 404 skip log for %s, got %q", missingHex, out)
		}
		if !strings.Contains(out, "WARNING: none of the 2 megapool validator key(s) were found") {
			t.Fatalf("expected all-missing warning, got %q", out)
		}
	})

	t.Run("non-2xx GET returns error without POSTing", func(t *testing.T) {
		dir := t.TempDir()
		cfg, err := config.NewRocketPoolConfig(dir, true)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Smartnode.DataPath.Value = dir
		if err := os.MkdirAll(filepath.Dir(cfg.Smartnode.GetKeymanagerTokenFilePath()), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cfg.Smartnode.GetKeymanagerTokenFilePath(), []byte("token"), 0o600); err != nil {
			t.Fatal(err)
		}

		postCalled := false
		mux := http.NewServeMux()
		mux.HandleFunc("GET /eth/v1/validator/{pubkey}/feerecipient", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, `{"message":"invalid token"}`, http.StatusUnauthorized)
		})
		mux.HandleFunc("POST /eth/v1/validator/{pubkey}/feerecipient", func(w http.ResponseWriter, r *http.Request) {
			postCalled = true
			w.WriteHeader(http.StatusAccepted)
		})
		server := httptest.NewServer(mux)
		t.Cleanup(server.Close)

		u, err := url.Parse(server.URL)
		if err != nil {
			t.Fatal(err)
		}
		port, err := strconv.ParseUint(u.Port(), 10, 16)
		if err != nil {
			t.Fatal(err)
		}
		cfg.ConsensusClientMode.Value = cfgtypes.Mode_Local
		cfg.ConsensusCommon.KeymanagerApiPort.Value = uint16(port)

		err = UpdateFeeRecipientPerKey([]types.ValidatorPubkey{loadedKey}, targetAddr, cfg)
		if err == nil || !strings.Contains(err.Error(), "401 Unauthorized") {
			t.Fatalf("error = %v, want 401 Unauthorized", err)
		}
		if postCalled {
			t.Fatal("POST should not be called when GET returns 401")
		}
	})
}
