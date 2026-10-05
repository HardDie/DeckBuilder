package script

import (
	"encoding/json"
	"fmt"
	"testing"

	entitiesGame "github.com/HardDie/DeckBuilder/internal/entities/game"
	"github.com/HardDie/DeckBuilder/internal/entities/style"
	"github.com/HardDie/DeckBuilder/internal/render/generate/catalog"
	"github.com/HardDie/DeckBuilder/internal/render/generate/fake"
	"github.com/HardDie/DeckBuilder/internal/tts_entity"
)

func TestBuildOneCardAndADeck(t *testing.T) {
	w := &fake.World{
		Collections: []*fake.Coll{{
			ID: "base",
			Decks: []*fake.Deck{
				{
					ID: "crew", Name: "Crew",
					Cards: []*fake.Card{
						{ID: 2, Name: "Ada", Description: "Pilot", Count: 2, Variables: map[string]string{"seat": "left"}},
						{ID: 3, Name: "Bo", Description: "Gunner", Count: 1},
					},
				},
				{
					ID: "bandits", Name: "Bandits",
					Cards: []*fake.Card{
						{ID: 1, Name: "Lookout", Description: "Watches the road", Count: 1, Variables: map[string]string{"role": "scout"}},
					},
				},
			},
		}},
	}
	gameStyle := style.Style{CardScale: 1.25}
	grouped, order, err := catalog.Collect("raid", "name", gameStyle, fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w})
	if err != nil {
		t.Fatal(err)
	}
	pages := []Page{
		{DeckID: "bandits", Index: 1, Image: "/sheets/bandits.jpg", Back: "/sheets/bandits.png", Cols: 2, Rows: 2},
		{DeckID: "crew", Index: 1, Image: "/sheets/crew.jpg", Back: "/sheets/crew.png", Cols: 2, Rows: 2},
	}
	doc, err := Build(t.TempDir(), &entitiesGame.Game{ID: "raid", Name: "Raid"}, grouped, order, pages, fake.Cards{World: w})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Root.ObjectStates[0].Nickname != "Raid" {
		t.Fatalf("game %s", doc.Root.ObjectStates[0].Nickname)
	}
	col := doc.Root.ObjectStates[0].ContainedObjects[0].(*tts_entity.Bag)
	if col.Nickname != "base" || len(col.ContainedObjects) != 2 {
		t.Fatalf("collection %+v", col.Nickname)
	}
	card := col.ContainedObjects[0].(tts_entity.Card)
	if card.Name != "Card" || card.Nickname != "Lookout" || card.CardID != 100 || card.LuaScript != `role="scout"` {
		t.Fatalf("card %+v", card)
	}
	deck := col.ContainedObjects[1].(tts_entity.DeckObject)
	if deck.Name != "Deck" || deck.Nickname != "Crew" || len(deck.DeckIDs) != 3 {
		t.Fatalf("deck %+v ids %v", deck.Name, deck.DeckIDs)
	}
	if deck.DeckIDs[0] != 200 || deck.DeckIDs[2] != 201 {
		t.Fatalf("ids %v", deck.DeckIDs)
	}
	// TTS scales a card in X and Z only; thickness (Y) stays 1.
	want := tts_entity.Transform{ScaleX: 1.25, ScaleY: 1, ScaleZ: 1.25}
	if card.Transform == nil || *card.Transform != want || deck.Transform != want {
		t.Fatalf("card scale %+v, deck scale %+v", card.Transform, deck.Transform)
	}
	face := card.CustomDeck[1].FaceURL
	if face != "file:////sheets/bandits.jpg" {
		t.Fatalf("face %s", face)
	}
}

// The same catalog gives the same JSON on every build:
// collection bags by collection id, Lua lines by variable name.
func TestBuildIsStable(t *testing.T) {
	deck := func(id string) *fake.Deck {
		return &fake.Deck{ID: id, Name: id, Cards: []*fake.Card{
			{ID: 1, Name: "Ada", Count: 1, Variables: map[string]string{"hp": "2", "atk": "1", "def": "3", "name": "Ada"}},
		}}
	}
	w := &fake.World{Collections: []*fake.Coll{
		{ID: "zeta", Decks: []*fake.Deck{deck("z")}},
		{ID: "alpha", Decks: []*fake.Deck{deck("a")}},
		{ID: "mid", Decks: []*fake.Deck{deck("m")}},
	}}
	grouped, order, err := catalog.Collect("raid", "name", style.Default(), fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w})
	if err != nil {
		t.Fatal(err)
	}
	var pages []Page
	for _, id := range []string{"z", "a", "m"} {
		pages = append(pages, Page{DeckID: id, Index: 1, Image: "/" + id + ".jpg", Back: "/" + id + ".png", Cols: 2, Rows: 2})
	}

	build := func() (string, *tts_entity.Bag) {
		doc, err := Build(t.TempDir(), &entitiesGame.Game{ID: "raid", Name: "Raid"}, grouped, order, pages, fake.Cards{World: w})
		if err != nil {
			t.Fatal(err)
		}
		doc.Root.ObjectStates[0].Description = "" // the clock
		body, err := json.Marshal(doc.Root)
		if err != nil {
			t.Fatal(err)
		}
		return string(body), &doc.Root.ObjectStates[0]
	}
	first, bag := build()
	for i := 0; i < 20; i++ {
		if got, _ := build(); got != first {
			t.Fatalf("build %d differs from the first", i+1)
		}
	}

	var nicknames []string
	for _, obj := range bag.ContainedObjects {
		nicknames = append(nicknames, obj.(*tts_entity.Bag).Nickname)
	}
	if want := []string{"alpha", "mid", "zeta"}; len(nicknames) != 3 || nicknames[0] != want[0] || nicknames[1] != want[1] || nicknames[2] != want[2] {
		t.Fatalf("collection bags %v, want %v", nicknames, want)
	}
	card := bag.ContainedObjects[0].(*tts_entity.Bag).ContainedObjects[0].(tts_entity.Card)
	if want := "atk=\"1\"\ndef=\"3\"\nhp=\"2\"\nname=\"Ada\""; card.LuaScript != want {
		t.Fatalf("LuaScript %q, want %q", card.LuaScript, want)
	}
}

// A deck override sets the scale of that deck only (ADR 029).
// Copies of one deck in two collections stay one sheet set.
func TestBuildStyleOverrides(t *testing.T) {
	scale := 3.0
	big := style.Override{CardScale: &scale}
	crew := func() *fake.Deck {
		return &fake.Deck{ID: "crew", Name: "Crew", Image: "crew.png", Style: big, Cards: []*fake.Card{{ID: 1, Name: "Ada", Count: 1}}}
	}
	w := &fake.World{Collections: []*fake.Coll{
		{ID: "base", Decks: []*fake.Deck{crew()}},
		{ID: "dlc", Decks: []*fake.Deck{crew(), {ID: "loot", Name: "Loot", Cards: []*fake.Card{{ID: 2, Name: "Gold", Count: 1}}}}},
	}}
	grouped, order, err := catalog.Collect("raid", "name", style.Style{CardScale: 1.5}, fake.Collections{World: w}, fake.Decks{World: w}, fake.Cards{World: w})
	if err != nil {
		t.Fatal(err)
	}
	var pages []Page
	for _, d := range order {
		pages = append(pages, Page{DeckID: d.ID, Index: 1, Image: fmt.Sprintf("/%s.jpg", d.ID), Back: "/back.png", Cols: 2, Rows: 2})
	}
	doc, err := Build(t.TempDir(), &entitiesGame.Game{ID: "raid", Name: "Raid"}, grouped, order, pages, fake.Cards{World: w})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]float64{}
	for _, obj := range doc.Bag.ContainedObjects {
		bag := obj.(*tts_entity.Bag)
		for _, inner := range bag.ContainedObjects {
			card := inner.(tts_entity.Card)
			got[bag.Nickname+"/"+card.Nickname] = card.Transform.ScaleX
		}
	}
	want := map[string]float64{"base/Ada": 3, "dlc/Ada": 3, "dlc/Gold": 1.5}
	for key, v := range want {
		if got[key] != v {
			t.Errorf("%s scale %v, want %v (all %v)", key, got[key], v, got)
		}
	}
	if len(order) != 2 {
		t.Errorf("decks %d, want 2: crew copies merge", len(order))
	}
}
