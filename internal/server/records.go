package server

import (
	"net/http"
	"strconv"

	core "github.com/abjelosevic88/pocket-homelab-core/sdk"
	"github.com/abjelosevic88/pocket-homelab-wardrobe/internal/store"
)

// records is what a reader that only analyses (Pocket Insights) may read
// under pocket:records (docs/records.md in pocket-homelab-core): the
// person's clothes, the days they wore them and their outfits, cut down to
// these fields. Never photos, notes, care notes, sizes, the weather kept
// with a day or the calendar event's title.
var records = &core.Records{
	Schema: "1",
	Meta: func(r *http.Request) (map[string]any, error) {
		return map[string]any{"app": "pocket-wardrobe", "version": Version}, nil
	},
	Kinds: []core.RecordKind{
		{
			Kind: "item",
			Fields: []string{"id", "name", "category", "kind", "colors[].name", "colors[].hex", "pattern", "material", "seasons[]", "styles[]",
				"brand", "price", "currency", "bought_on", "shop", "status", "favourite", "gone", "gone_on", "sold_for",
				"wears", "last_worn", "per_wear", "source", "source_ref", "created_at", "updated_at"},
		},
		{
			Kind:   "wear",
			Fields: []string{"id", "date", "planned", "outfit_id", "item_ids[]", "occasion", "event_ref", "feel", "created_at"},
		},
		{
			Kind:   "outfit",
			Fields: []string{"id", "name", "item_ids[]", "style", "occasion", "seasons[]", "rating", "favourite", "wears", "last_worn", "created_at", "updated_at"},
		},
	},
}

// recordsRoute is records bound to this server's store: the same scope as
// the export (the pieces the person has and the ones gone, every day worn
// or planned, every outfit).
func (s *Server) recordsRoute() *core.Records {
	rs := *records
	rs.Kinds = append([]core.RecordKind(nil), records.Kinds...)
	rs.Kinds[0].List = func(r *http.Request) (map[string]any, error) {
		ctx := r.Context()
		uid := actorID(ctx)
		have, err := s.store.ListItems(ctx, uid, store.ItemFilter{})
		if err != nil {
			return nil, err
		}
		gone, err := s.store.ListItems(ctx, uid, store.ItemFilter{Gone: true})
		if err != nil {
			return nil, err
		}
		out := make(map[string]any, len(have)+len(gone))
		for _, it := range append(have, gone...) {
			out[strconv.FormatInt(it.ID, 10)] = it // cut down to Fields by the SDK
		}
		return out, nil
	}
	rs.Kinds[1].List = func(r *http.Request) (map[string]any, error) {
		ws, err := s.store.ListWears(r.Context(), actorID(r.Context()), "0000-01-01", "9999-12-31")
		if err != nil {
			return nil, err
		}
		out := make(map[string]any, len(ws))
		for _, w := range ws {
			out[strconv.FormatInt(w.ID, 10)] = w
		}
		return out, nil
	}
	rs.Kinds[2].List = func(r *http.Request) (map[string]any, error) {
		os, err := s.store.ListOutfits(r.Context(), actorID(r.Context()))
		if err != nil {
			return nil, err
		}
		out := make(map[string]any, len(os))
		for _, o := range os {
			out[strconv.FormatInt(o.ID, 10)] = o
		}
		return out, nil
	}
	return &rs
}
