package hljson

import (
	"strings"
	"testing"
)

func TestMarshalCIDAsHashLink(t *testing.T) {
	var cid CID
	for i := range len(cid) {
		cid[i] = byte(i)
	}

	b, err := Marshal(cid)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 44 {
		t.Fatalf("len(marshal CID) = %d, want 44", len(b))
	}
	if b[0] != '@' {
		t.Fatalf("marshal CID prefix = %q, want @", b[0])
	}
}

func TestUnmarshalCIDFromHashLink(t *testing.T) {
	var want CID
	for i := range len(want) {
		want[i] = byte(31 - i)
	}

	in := string(appendHashLink(nil, want))
	var got CID
	if err := Unmarshal([]byte(in), &got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("CID mismatch")
	}
}

func TestUnmarshalShortCIDHashLink(t *testing.T) {
	var got CID
	if err := Unmarshal([]byte("@z"), &got); err != nil {
		t.Fatal(err)
	}
	if got[0] != 252 {
		t.Fatalf("first byte = %d, want 252", got[0])
	}
	for i := 1; i < len(got); i++ {
		if got[i] != 0 {
			t.Fatalf("byte %d = %d, want 0", i, got[i])
		}
	}
}

func TestUnmarshalAnyHashLinkAsCID(t *testing.T) {
	var cid CID
	cid[0] = 7
	in := appendHashLink(nil, cid)

	var got any
	if err := Unmarshal(in, &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got.(CID); !ok {
		t.Fatalf("dynamic any type = %T, want hljson.CID", got)
	}
}

func TestMapKeyCIDRemainsStringObjectName(t *testing.T) {
	var cid CID
	cid[0] = 9
	name := cid.String()
	in := `{"` + name + `":1}`

	var got map[CID]int
	if err := Unmarshal([]byte(in), &got); err != nil {
		t.Fatal(err)
	}
	if got[cid] != 1 {
		t.Fatalf("map value = %d, want 1", got[cid])
	}

	out, err := Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, `"`+name+`"`) {
		t.Fatalf("marshal map key should be quoted CID string, got %s", s)
	}
}
