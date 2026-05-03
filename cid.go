package hljson

import (
	"context"
	"encoding/base64"
	"fmt"
	"iter"
	"slices"

	"blobcache.io/blobcache/src/bcsdk"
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

// AllLinks lists all the CIDs in the object
func AllLinks(x any) iter.Seq[CID] {
	data, err := Marshal(x)
	if err != nil {
		return func(func(CID) bool) {}
	}
	seq, err := AllLinksBytes(data)
	if err != nil {
		return func(func(CID) bool) {}
	}
	return seq
}

// AllLinksBytes lists all the CIDs in a hljson object from its encoded representation.
func AllLinksBytes(jsonData []byte) (iter.Seq[CID], error) {
	var v any
	if err := Unmarshal(jsonData, &v); err != nil {
		return nil, err
	}
	return func(yield func(CID) bool) {
		walkLinks(v, yield)
	}, nil
}

func walkLinks(v any, yield func(CID) bool) bool {
	switch x := v.(type) {
	case CID:
		return yield(x)
	case []any:
		for _, elem := range x {
			if !walkLinks(elem, yield) {
				return false
			}
		}
	case map[string]any:
		for _, elem := range x {
			if !walkLinks(elem, yield) {
				return false
			}
		}
	}
	return true
}

func CanPost[T any](ctx context.Context, s bcsdk.WO, x T) (bool, error) {
	pointsTo := slices.Collect(AllLinks(x))
	yes := make([]bool, len(pointsTo))
	if err := s.Exists(ctx, pointsTo, yes); err != nil {
		return false, err
	}
	for _, y := range yes {
		if !y {
			return false, nil
		}
	}
	return true, nil
}

func Post[T any](ctx context.Context, s bcsdk.WO, x T) (CID, error) {
	if yes, err := CanPost(ctx, s, x); err != nil {
		return CID{}, err
	} else if !yes {
		return CID{}, fmt.Errorf("posting would create dangling reference")
	}
	data, err := Marshal(x)
	if err != nil {
		return CID{}, err
	}
	return s.Post(ctx, data)
}

func Get[T any](ctx context.Context, s bcsdk.RO, cid CID, dst *T) error {
	buf := make([]byte, s.MaxSize())
	n, err := s.Get(ctx, cid, buf)
	if err != nil {
		return err
	}
	return Unmarshal(buf[:n], dst)
}
