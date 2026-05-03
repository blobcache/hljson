package hljson

import (
	"slices"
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

func TestAllRefs(t *testing.T) {
	var cid1, cid2 CID
	cid1[0] = 1
	cid2[0] = 2

	x := map[string]any{
		"a": cid1,
		"b": []any{1, cid2, map[string]any{"c": cid1}},
	}

	got := slices.Collect(AllLinks(x))
	if len(got) != 3 {
		t.Fatalf("len(AllRefs) = %d, want 3", len(got))
	}

	seen1 := 0
	seen2 := 0
	for _, c := range got {
		switch c {
		case cid1:
			seen1++
		case cid2:
			seen2++
		}
	}
	if seen1 != 2 || seen2 != 1 {
		t.Fatalf("AllRefs counts = cid1:%d cid2:%d, want cid1:2 cid2:1", seen1, seen2)
	}
}

func TestAllRefsBytes(t *testing.T) {
	var cid1, cid2 CID
	cid1[0] = 3
	cid2[0] = 4

	b, err := Marshal(map[string]any{
		"x": cid1,
		"y": []any{cid2, "not-a-ref", map[string]any{"z": cid1}},
	})
	if err != nil {
		t.Fatal(err)
	}

	seq, err := AllLinksBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	got := slices.Collect(seq)
	if len(got) != 3 {
		t.Fatalf("len(AllRefsBytes) = %d, want 3", len(got))
	}

	seen1 := 0
	seen2 := 0
	for _, c := range got {
		switch c {
		case cid1:
			seen1++
		case cid2:
			seen2++
		}
	}
	if seen1 != 2 || seen2 != 1 {
		t.Fatalf("AllRefsBytes counts = cid1:%d cid2:%d, want cid1:2 cid2:1", seen1, seen2)
	}
}

func TestAllRefsBytesInvalid(t *testing.T) {
	if _, err := AllLinksBytes([]byte("{")); err == nil {
		t.Fatal("AllRefsBytes error = nil, want non-nil")
	}
}

func TestAllRefsTreeWithJSONTags(t *testing.T) {
	type Tree struct {
		Left  *Tree `json:"left,omitempty"`
		Right *Tree `json:"right,omitempty"`
		Value int   `json:"value"`
		Link  *CID  `json:"link,omitempty"`
	}

	var cidA, cidB CID
	cidA[0] = 10
	cidB[0] = 11

	root := Tree{
		Value: 1,
		Link:  &cidA,
		Left: &Tree{
			Value: 2,
			Link:  &cidB,
		},
		Right: &Tree{
			Value: 3,
			Link:  &cidA,
			Left:  &Tree{Value: 4},
		},
	}

	got := slices.Collect(AllLinks(root))
	if len(got) != 3 {
		t.Fatalf("len(AllRefs(tree)) = %d, want 3", len(got))
	}

	seenA := 0
	seenB := 0
	for _, c := range got {
		switch c {
		case cidA:
			seenA++
		case cidB:
			seenB++
		}
	}
	if seenA != 2 || seenB != 1 {
		t.Fatalf("AllRefs(tree) counts = cidA:%d cidB:%d, want cidA:2 cidB:1", seenA, seenB)
	}

	jsonData, err := Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	seq, err := AllLinksBytes(jsonData)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes := slices.Collect(seq)
	if len(gotBytes) != 3 {
		t.Fatalf("len(AllRefsBytes(tree)) = %d, want 3", len(gotBytes))
	}

	seenA = 0
	seenB = 0
	for _, c := range gotBytes {
		switch c {
		case cidA:
			seenA++
		case cidB:
			seenB++
		}
	}
	if seenA != 2 || seenB != 1 {
		t.Fatalf("AllRefsBytes(tree) counts = cidA:%d cidB:%d, want cidA:2 cidB:1", seenA, seenB)
	}
}
