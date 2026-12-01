package server

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	core "github.com/abjelosevic88/pocket-homelab-core/sdk"
)

// The pocket:records contract (docs/records.md in pocket-homelab-core): Bob's
// clothes, days worn and outfits, cut down to the listed fields; never
// Alice's, never a photo, a note, a size or a care note; the scope reaches
// this route and nothing else. POCKET_RECORDS_FIXTURE=<file> writes the
// answer (test data only) for Pocket Insights' fixture.
func TestRecordsContract(t *testing.T) {
	a := moveLinks(t)
	const secret = "SECRET-NOTE-kept-in-the-app"
	a.expect(201, a.alice, "POST", "/api/v1/items", map[string]any{"name": "Alice's scarf", "kind": "scarf"})
	shirt := a.expect(201, a.bob, "POST", "/api/v1/items", map[string]any{"name": "Oxford shirt", "kind": "shirt", "category": "top",
		"colors": []map[string]any{{"hex": "#dfe8f5", "name": "light blue"}}, "pattern": "plain", "material": "cotton", "seasons": []string{"spring", "autumn"},
		"styles": []string{"smart_casual"}, "brand": "Uniqlo", "size": "M-SECRETSIZE", "price": 3990, "currency": "EUR", "bought_on": "2026-02-10",
		"shop": "Uniqlo Vienna", "favourite": true, "notes": secret, "care": "Wash cold " + secret, "source": "money", "source_ref": "tx:9001"})
	jeans := a.expect(201, a.bob, "POST", "/api/v1/items", map[string]any{"name": "Old jeans", "kind": "jeans", "price": 5000, "bought_on": "2023-04-01"})
	a.expect(200, a.bob, "POST", "/api/v1/items/"+id(jeans)+"/gone", map[string]any{"reason": "sold", "date": "2026-11-20", "sold_for": 1500})
	look := []int64{int64(num(shirt, "id")), int64(num(jeans, "id"))}
	o := a.expect(201, a.bob, "POST", "/api/v1/outfits", map[string]any{"name": "Office Monday", "item_ids": look, "style": "smart_casual",
		"occasion": "work", "seasons": []string{"autumn"}, "rating": 4, "favourite": true, "notes": secret})
	a.expect(201, a.bob, "POST", "/api/v1/wears", map[string]any{"date": "2026-11-10", "item_ids": look, "outfit_id": num(o, "id"), "occasion": "work",
		"event": "Board meeting SECRET-EVENT", "event_ref": "calendar:77", "feel": 4, "notes": secret})
	a.expect(201, a.bob, "POST", "/api/v1/wears", map[string]any{"date": "2026-11-12", "item_ids": look[:1], "occasion": "dinner"})

	code, body := a.raw("pcx_bob_records", "GET", core.RecordsPath, "", nil)
	if code != 200 {
		t.Fatalf("records → %d %s", code, body)
	}
	var out struct {
		Format   string `json:"format"`
		Filtered bool   `json:"filtered"`
		Meta     struct {
			App           string `json:"app"`
			SchemaVersion string `json:"schema_version"`
		} `json:"meta"`
		Changes []struct {
			Kind   string         `json:"kind"`
			ID     string         `json:"id"`
			Record map[string]any `json:"record"`
		} `json:"changes"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatal(err)
	}
	if out.Format != "pocket-records/1" || out.Meta.SchemaVersion != "1" || !out.Filtered || out.Meta.App != "pocket-wardrobe" {
		t.Fatalf("answer: %s", body)
	}
	seen := map[string]bool{}
	count := map[string]int{}
	for _, c := range out.Changes {
		count[c.Kind]++
		for _, p := range core.RecordPaths(c.Record) {
			seen[c.Kind+"."+p] = true
		}
		if c.Kind == "item" && c.Record["name"] == "Oxford shirt" && (c.Record["wears"] != 2.0 || c.Record["price"] != 3990.0 || c.Record["source_ref"] != "tx:9001") {
			t.Errorf("shirt: %v", c.Record)
		}
	}
	if count["item"] != 2 || count["wear"] != 2 || count["outfit"] != 1 {
		t.Fatalf("counts %v: %s", count, body)
	}
	for _, k := range records.Kinds {
		for _, f := range k.Fields {
			if !seen[k.Kind+"."+f] {
				t.Errorf("%s.%s is listed but in no record", k.Kind, f)
			}
		}
	}
	for _, bad := range []string{secret, "SECRETSIZE", "SECRET-EVENT", "Alice", "photo", "notes", "care", "weather"} {
		if strings.Contains(string(body), bad) {
			t.Errorf("the answer carries %q", bad)
		}
	}

	// the scope reaches this route and nothing else; move:export does not reach it
	for _, c := range []struct {
		tok, method, path string
		want              int
	}{
		{"pcx_bob_records", "GET", "/api/v1/export.json", 403},
		{"pcx_bob_records", "GET", core.PortablePath, 403},
		{"pcx_bob_records", "GET", "/api/v1/items", 403},
		{"pcx_bob_export", "GET", core.RecordsPath, 403},
		{"pcx_bob_read", "GET", core.RecordsPath, 403},
	} {
		if code, b := a.raw(c.tok, c.method, c.path, "", nil); code != c.want {
			t.Errorf("%s %s %s → %d, want %d (%s)", c.tok, c.method, c.path, code, c.want, b)
		}
	}

	if p := os.Getenv("POCKET_RECORDS_FIXTURE"); p != "" {
		var pretty any
		_ = json.Unmarshal(body, &pretty)
		b, _ := json.MarshalIndent(pretty, "", " ")
		if err := os.WriteFile(p, append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
