package model

import "time"

type Result struct {
	URL       string        `json:"url"`
	Status    int           `json:"status"`
	OK        bool          `json:"ok"`
	TTFB      time.Duration `json:"-"`
	TTFBMs    int64         `json:"ttfb_ms"`
	SizeBytes int64         `json:"size_bytes"`
	Match     bool          `json:"match"`
	Location  string        `json:"location,omitempty"`
	Error     string        `json:"error,omitempty"`
}

func (r *Result) Finalize() {
	r.TTFBMs = r.TTFB.Milliseconds()
}
