package state

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
)

const compressThreshold = 4096

// MaybeCompress gzip-encodes payloads larger than the threshold.
func MaybeCompress(raw []byte) ([]byte, bool, error) {
	if len(raw) < compressThreshold {
		return raw, false, nil
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		return nil, false, err
	}
	if err := zw.Close(); err != nil {
		return nil, false, err
	}
	return buf.Bytes(), true, nil
}

// MaybeDecompress reverses gzip encoding when the compressed flag is set.
func MaybeDecompress(raw []byte, compressed bool) ([]byte, error) {
	if !compressed {
		return raw, nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("gzip reader: %w", err)
	}
	defer zr.Close()
	out, err := io.ReadAll(zr)
	if err != nil {
		return nil, fmt.Errorf("gzip read: %w", err)
	}
	return out, nil
}
