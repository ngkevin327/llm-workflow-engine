package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

const defaultSkew = 5 * time.Minute

// VerifySignature validates HMAC-SHA256 webhook signatures with clock skew tolerance.
func VerifySignature(secret []byte, body []byte, header string, now time.Time, skew time.Duration) error {
	if skew <= 0 {
		skew = defaultSkew
	}
	parts := strings.Split(header, ",")
	var ts int64
	var sig string
	for _, p := range parts {
		kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			ts, _ = strconv.ParseInt(kv[1], 10, 64)
		case "v1":
			sig = kv[1]
		}
	}
	if ts == 0 || sig == "" {
		return errors.New("malformed signature header")
	}
	eventTime := time.Unix(ts, 0)
	if now.Sub(eventTime) > skew || eventTime.Sub(now) > skew {
		return errors.New("signature timestamp outside allowed skew")
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(strconv.FormatInt(ts, 10)))
	mac.Write([]byte("."))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(sig)) {
		return errors.New("signature mismatch")
	}
	return nil
}
