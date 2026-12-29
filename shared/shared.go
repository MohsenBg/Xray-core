// Package shared carries scanner-friendly transport tuning applied
// process-wide, across all core instances created in this process.
//
// Dial-time timeouts bound how long a dead destination can park resources;
// instance Close handles teardown of per-outbound transport state.
package shared

import (
	"time"

	vlessoutbound "github.com/xtls/xray-core/proxy/vless/outbound"
	vmessoutbound "github.com/xtls/xray-core/proxy/vmess/outbound"
	"github.com/xtls/xray-core/transport/internet"
)

// ScanTuning carries scanner-friendly transport limits. Zero values leave
// the corresponding upstream default untouched, so plain library users see
// no behavior change.
type ScanTuning struct {
	// DialTimeout caps TCP connect time (upstream default 16s).
	DialTimeout time.Duration
	// MaxConcurrentDials caps concurrent system dials process-wide
	// (upstream default 0 = unlimited).
	MaxConcurrentDials int
	// DialMaxAttempts caps VLESS/VMess dial attempts per dispatch
	// (upstream default 5).
	DialMaxAttempts int
}

// ApplyScanTuning installs t process-wide. Call once when creating the
// scanning service, before any scan runs.
func ApplyScanTuning(t ScanTuning) {
	if t.DialTimeout > 0 {
		internet.SystemDialTimeout = t.DialTimeout
	}
	if t.MaxConcurrentDials > 0 {
		internet.MaxConcurrentDials = t.MaxConcurrentDials
	}
	if t.DialMaxAttempts > 0 {
		vlessoutbound.DialMaxAttempts = t.DialMaxAttempts
		vmessoutbound.DialMaxAttempts = t.DialMaxAttempts
	}
}
