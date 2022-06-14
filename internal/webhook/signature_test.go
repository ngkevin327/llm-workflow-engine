package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"testing"
	"time"
)

func TestVerifySignature_rejectsStaleTimestamp(t *testing.T) {
	secret := []byte("whsec_test")
	body := []byte(`{"run_id":"r1"}`)
	now := time.Unix(1650000000, 0)
	ts := now.Add(-10 * time.Minute).Unix()
	hdr := signHeader(secret, body, ts)
	if err := VerifySignature(secret, body, hdr, now, time.Minute); err == nil {
		t.Fatal("expected skew error")
	}
}

func signHeader(secret, body []byte, ts int64) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(strconv.FormatInt(ts, 10)))
	mac.Write([]byte("."))
	mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))
	return "t=" + strconv.FormatInt(ts, 10) + ",v1=" + sig
}
