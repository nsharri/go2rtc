package hap

import (
	"net/http"
	"net/http/httptest"

	"github.com/AlexxIT/go2rtc/pkg/hap/tlv8"
	"strings"
	"testing"
)

func TestPairingDiagnostics(t *testing.T) {
	for _, pin := range []string{"secret-pin", "00000000", "abcdefgh"} {
		_, err := SanitizePin(pin)
		if err == nil || strings.Contains(err.Error(), pin) {
			t.Fatalf("PIN not rejected safely: %v", err)
		}
	}
	if pin, err := SanitizePin("19550224"); err != nil || pin != "195-50-224" {
		t.Fatalf("valid PIN: %q %v", pin, err)
	}
	if _, err := Pair("homekit://host%invalid?pin=secret"); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("URL not rejected safely: %v", err)
	}
	for _, state := range []byte{StateM2, StateM4, StateM6} {
		if err := pairSetupResponseError(state-1, state, 0); err != nil {
			t.Fatal(err)
		}
		err := pairSetupResponseError(state-1, state, 2)
		if err == nil || !strings.Contains(err.Error(), "code 2") || !strings.Contains(err.Error(), "Setup code or signature") {
			t.Fatalf("missing pairing diagnosis: %v", err)
		}
		if err := pairSetupResponseError(state-1, 0, 0); err == nil || !strings.Contains(err.Error(), "state M0") {
			t.Fatalf("missing state diagnosis: %v", err)
		}
	}
}

// Exercise a real pair-setup response: malformed state must not dump its payload.
func TestPairingResponseDoesNotLeak(t *testing.T) {
	body, err := tlv8.Marshal(struct {
		State byte   `tlv8:"6"`
		Key   string `tlv8:"3"`
	}{State: 0, Key: "private-session-material"})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", MimeTLV8)
		_, _ = w.Write(body)
	}))
	defer server.Close()
	client := &Client{DeviceAddress: strings.TrimPrefix(server.URL, "http://")}
	err = client.Pair("0", "19550224")
	if err == nil || !strings.Contains(err.Error(), "state M0") || strings.Contains(err.Error(), "private-session-material") {
		t.Fatalf("unsafe protocol error: %v", err)
	}
}
