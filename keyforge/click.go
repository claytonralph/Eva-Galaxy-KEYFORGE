package keyforge

import (
	"bufio"
	"bytes"
	"errors"
	"strconv"
	"strings"
)

const MaxPublicFile = 65536

// ClickReport never contains timestamps or entropy estimates.
type ClickReport struct {
	Label  string `json:"label"`
	Events int    `json:"events"`
	Credit int    `json:"secret_entropy_credit_bits"`
}

func AnalyseClicks(p []byte) (ClickReport, error) {
	r := ClickReport{Label: LabLabel}
	if len(p) == 0 || len(p) > MaxPublicFile || p[len(p)-1] != '\n' {
		return r, errors.New("invalid size or truncated line")
	}
	s := bufio.NewScanner(bytes.NewReader(p))
	s.Buffer(make([]byte, 256), 256)
	header := false
	var prev uint64
	for s.Scan() {
		v := strings.TrimSpace(s.Text())
		switch {
		case v == "# SIMULATED" || v == "# GENESIS-QRNG 1":
			if header || r.Events > 0 {
				return r, errors.New("restart or repeated header")
			}
			header = true
			continue
		case v == "":
			continue
		case strings.HasPrefix(v, "#"):
			return r, errors.New("lost/used/unknown marker")
		}
		if len(v) > 8 || len(v) == 0 || strings.ContainsAny(v, "+-") {
			return r, errors.New("invalid timestamp")
		}
		n, e := strconv.ParseUint(v, 16, 32)
		if e != nil {
			return r, errors.New("invalid timestamp")
		}
		if r.Events > 0 && (n <= prev || n-prev < 2000) {
			return r, errors.New("duplicate, short gap, out-of-order or ambiguous rollover")
		}
		prev = n
		r.Events++
	}
	if s.Err() != nil || !header || r.Events < 97 {
		return r, errors.New("insufficient or malformed recording")
	}
	return r, nil
}
