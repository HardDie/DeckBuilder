package catalog

import (
	"testing"

	"github.com/HardDie/DeckBuilder/internal/entities/style"
	"github.com/HardDie/DeckBuilder/internal/render/generate/fake"
)

func TestCollectSortsDecksAndSkipsEmpty(t *testing.T) {
	w := &fake.World{
		Collections: []*fake.Coll{{
			ID: "base",
			Decks: []*fake.Deck{
				{ID: "late", Name: "Zebra", Cards: []*fake.Card{{ID: 1, Count: 1}}},
				{ID: "empty", Name: "Middle"},
				{ID: "early", Name: "Apple", Cards: []*fake.Card{{ID: 2, Count: 3}}},
			},
		}},
	}
	grouped, order, err := Collect("raid", "name", style.Default(), fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w})
	if err != nil {
		t.Fatal(err)
	}
	if len(order) != 2 || order[0].Name != "Apple" || order[1].Name != "Zebra" {
		t.Fatalf("order %+v", order)
	}
	if grouped[order[0]][0].Count != 3 || grouped[order[1]][0].ID != 1 {
		t.Fatalf("cards %+v", grouped)
	}
	sorts := w.Sorts()
	if len(sorts) != 5 {
		t.Fatalf("sort fields %v", sorts)
	}
	for _, field := range sorts {
		if field != "name" {
			t.Fatalf("sort fields %v", sorts)
		}
	}
}

func TestCollectMergesTheSameDeck(t *testing.T) {
	same := fake.Deck{ID: "crew", Name: "Crew", Image: "crew.png"}
	w := &fake.World{
		Collections: []*fake.Coll{
			{ID: "base", Decks: []*fake.Deck{{
				ID: same.ID, Name: same.Name, Image: same.Image,
				Cards: []*fake.Card{{ID: 1, Count: 1}},
			}}},
			{ID: "promo", Decks: []*fake.Deck{{
				ID: same.ID, Name: same.Name, Image: same.Image,
				Cards: []*fake.Card{{ID: 2, Count: 4}},
			}}},
		},
	}
	grouped, order, err := Collect("raid", "", style.Default(), fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w})
	if err != nil {
		t.Fatal(err)
	}
	if len(order) != 1 {
		t.Fatalf("decks %d", len(order))
	}
	cards := grouped[order[0]]
	if len(cards) != 2 || cards[0].CollectionID != "base" || cards[1].CollectionID != "promo" {
		t.Fatalf("cards %+v", cards)
	}
}

// Style is the game's with the deck's overrides applied, field by field (ADR 029).
// Copies of one deck merge even when their styles differ; the first copy's wins.
func TestCollectResolvesStyle(t *testing.T) {
	scale := func(v float64) *float64 { return &v }
	shadow := func(v bool) *bool { return &v }
	game := style.Style{CardScale: 1.5, BackShadow: true}
	w := &fake.World{
		Collections: []*fake.Coll{
			{ID: "base", Decks: []*fake.Deck{
				{ID: "crew", Name: "Crew", Cards: []*fake.Card{{ID: 1, Count: 1}}},
				{ID: "loot", Name: "Loot", Style: style.Override{CardScale: scale(0.5)}, Cards: []*fake.Card{{ID: 2, Count: 1}}},
				{ID: "mobs", Name: "Mobs", Style: style.Override{BackShadow: shadow(false)}, Cards: []*fake.Card{{ID: 4, Count: 1}}},
			}},
			{ID: "dlc", Decks: []*fake.Deck{
				{ID: "crew", Name: "Crew", Style: style.Override{CardScale: scale(3)}, Cards: []*fake.Card{{ID: 3, Count: 1}}},
			}},
		},
	}
	grouped, order, err := Collect("raid", "", game, fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w})
	if err != nil {
		t.Fatal(err)
	}
	if len(order) != 3 {
		t.Fatalf("decks %d, want 3: crew copies merge", len(order))
	}
	got := map[int64]style.Style{}
	for _, d := range order {
		for _, c := range grouped[d] {
			got[c.ID] = d.Style
		}
	}
	want := map[int64]style.Style{
		1: game,
		2: {CardScale: 0.5, BackShadow: true},
		3: game,
		4: {CardScale: 1.5, BackShadow: false},
	}
	for id, s := range want {
		if got[id] != s {
			t.Errorf("card %d style %+v, want %+v", id, got[id], s)
		}
	}
}
