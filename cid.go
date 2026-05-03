package hljson

import (
	"encoding/base64"
	"fmt"

	"blobcache.io/blobcache/src/blobcache"
)

// CID is a hash-link value.
// It aliases blobcache.CID.
type CID = blobcache.CID

const hashLinkPrefix = '@'

var hashLinkEncoding = base64.NewEncoding(blobcache.Base64Alphabet).WithPadding(base64.NoPadding)

func appendHashLink(dst []byte, cid CID) []byte {
	dst = append(dst, hashLinkPrefix)
	buf := make([]byte, hashLinkEncoding.EncodedLen(len(cid)))
	hashLinkEncoding.Encode(buf, cid[:])
	return append(dst, buf...)
}

func parseHashLinkValue(src []byte) (CID, error) {
	var cid CID
	if len(src) == 0 || src[0] != hashLinkPrefix {
		return CID{}, fmt.Errorf("invalid hash-link")
	}
	src = src[1:]
	if len(src) > hashLinkEncoding.EncodedLen(len(cid)) {
		return CID{}, fmt.Errorf("hash-link is too long")
	}

	decodeBase64Prefix(cid[:], src)
	return cid, nil
}

func decodeBase64Prefix(dst []byte, src []byte) error {
	var buf uint32
	var bits uint
	var out int
	for _, c := range src {
		v, ok := decodeBase64Char(c)
		if !ok {
			return fmt.Errorf("invalid hash-link character %q", c)
		}
		buf = (buf << 6) | uint32(v)
		bits += 6
		for bits >= 8 && out < len(dst) {
			bits -= 8
			dst[out] = byte(buf >> bits)
			out++
			buf &= (1 << bits) - 1
		}
	}
	if bits > 0 && out < len(dst) {
		dst[out] = byte(buf << (8 - bits))
	}
	return nil
}

func decodeBase64Char(c byte) (byte, bool) {
	switch {
	case c == '-':
		return 0, true
	case '0' <= c && c <= '9':
		return c - '0' + 1, true
	case 'A' <= c && c <= 'Z':
		return c - 'A' + 11, true
	case c == '_':
		return 37, true
	case 'a' <= c && c <= 'z':
		return c - 'a' + 38, true
	default:
		return 0, false
	}
}
