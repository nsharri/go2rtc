package homekit

import (
	"encoding/json"
	"net"
	"strings"
	"testing"

	"github.com/AlexxIT/go2rtc/pkg/mdns"
)

func TestDiscoveryReport(t *testing.T) {
	entry := &mdns.ServiceEntry{Name: "private-name", IP: net.ParseIP("192.0.2.1"), Port: 1234,
		Info: map[string]string{"md": "CMW001", "pv": "1.1", "ci": "17", "ff": "2", "sf": "5",
			"id": "private-id", "sh": "private-hash", "client_private": "private-key"}}
	report := homekitReport(entry)
	if report.Unpaired == nil || !*report.Unpaired || report.SoftwareAuthentication == nil || !*report.SoftwareAuthentication || report.HardwareAuthentication == nil || *report.HardwareAuthentication {
		t.Fatalf("incorrect flag decoding: %+v", report)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"private", "192.0.2.1", "1234"} {
		if strings.Contains(string(data), secret) {
			t.Fatalf("report leaked %s: %s", secret, data)
		}
	}
	for _, raw := range []string{"", "invalid", "-1", "18446744073709551616"} {
		if flagBit(raw, 1) != nil {
			t.Fatalf("invalid flags %q should be unknown", raw)
		}
	}
	if bit := flagBit("0", 1); bit == nil || *bit {
		t.Fatal("zero is known, not unknown")
	}
}
