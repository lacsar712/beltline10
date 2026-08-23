package belt

import (
	"errors"
	"fmt"
	"strings"
)

// FanoutMark runs fn against each fan-out target (e.g. parallel belt scale
// platforms under one inbound shift) and reports both a completion mark and a
// branch error. The two MUST agree: done is the marker the upstream shift reads
// as "this batch is fully metered", err is what the duty log inspects for the
// failing branch. When any single branch fails, the aggregate is not complete,
// so Done must report an error too — otherwise the upstream assumes full
// metering while a scale platform silently dropped its reading.
func FanoutMark(targets []string, fn func(string) error) (done bool, err error) {
	if len(targets) == 0 {
		return true, nil
	}
	// Collect every branch failure, not just the first: one failed platform is
	// enough to void the batch, but duty needs to see all of them.
	var errs []error
	for _, t := range targets {
		if e := fn(t); e != nil {
			errs = append(errs, fmt.Errorf("%s: %w", t, e))
		}
	}
	if len(errs) > 0 {
		// done=false keeps the completion mark aligned with the branch error:
		// an incomplete fan-out must never read as "done" upstream.
		return false, fmt.Errorf("beltline fanout failed (%d/%d): %w", len(errs), len(targets), errors.Join(errs...))
	}
	return true, nil
}

// FanoutSummary renders a fan-out error for the duty log without the leading
// "beltline fanout failed" prefix, so callers can compose their own framing.
func FanoutSummary(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if i := strings.Index(msg, ": "); i >= 0 {
		msg = msg[i+2:]
	}
	return msg
}
