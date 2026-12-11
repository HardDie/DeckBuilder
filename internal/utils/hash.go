package utils

import (
	"crypto/md5" //nolint:gosec // G501: a cache-busting tag, not security.
	"encoding/binary"
	"encoding/hex"
	"time"
)

func HashForTime(t *time.Time) string {
	if t == nil {
		t = &time.Time{}
	}
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, uint32(t.Nanosecond())) //nolint:gosec // G115: nanoseconds fit in 30 bits.
	hashByte := md5.Sum(buf)                                   //nolint:gosec // G401: a cache-busting tag, not security.
	return hex.EncodeToString(hashByte[:])
}
