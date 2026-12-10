package homekit

import (
	"strconv"

	"github.com/AlexxIT/go2rtc/pkg/hap"
	"github.com/AlexxIT/go2rtc/pkg/mdns"
)

// Deliberately omit names, addresses, device IDs, setup hashes and stream URLs.
type discoveryReport struct {
	Model                  string `json:"model"`
	Protocol               string `json:"protocol"`
	Category               string `json:"category"`
	FeatureFlags           string `json:"feature_flags"`
	StatusFlags            string `json:"status_flags"`
	Unpaired               *bool  `json:"unpaired"`
	HardwareAuthentication *bool  `json:"hardware_authentication"`
	SoftwareAuthentication *bool  `json:"software_authentication"`
}

func homekitReport(entry *mdns.ServiceEntry) discoveryReport {
	info := entry.Info
	return discoveryReport{
		Model: info[hap.TXTModel], Protocol: info[hap.TXTProtoVersion],
		Category: info[hap.TXTCategory], FeatureFlags: info[hap.TXTFeatureFlags],
		StatusFlags: info[hap.TXTStatusFlags], Unpaired: flagBit(info[hap.TXTStatusFlags], 1),
		HardwareAuthentication: flagBit(info[hap.TXTFeatureFlags], 1),
		SoftwareAuthentication: flagBit(info[hap.TXTFeatureFlags], 2),
	}
}

func flagBit(raw string, mask uint64) *bool {
	flags, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return nil
	}
	set := flags&mask != 0
	return &set
}
