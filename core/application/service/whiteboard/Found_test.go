// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"testing"

	searchrepo "github.com/Jersyfi/hubtask/core/application/repository/search"
	"github.com/Jersyfi/hubtask/core/application/service/search"
	st "github.com/Jersyfi/hubtask/core/application/service/search/searchtest"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// A search finds the boards of the hubs the reader reads and counts only those; a token without
// the scope finds none rather than being refused (UC-WRK-18 check 9, Q-5).
func TestASearchFindsTheBoardsOfReadableHubsAlone(t *testing.T) {
	seen, hidden := shared.ID("0193a0c0-0000-7000-8000-0000000000b1"), shared.ID("0193a0c0-0000-7000-8000-0000000000b2")
	finder := Finder{
		Studio: Studio{UnitOfWork: st.UnitOfWork{}, Reader: st.HubReader{Hubs: map[shared.ID]bool{st.HubA: true}}},
		Names:  st.Names{Rows: []searchrepo.Row{st.Row(hidden, st.HubB, "Plan B"), st.Row(seen, st.HubA, "Plan A")}},
	}
	found, err := finder.Find(t.Context(), st.Actor(boardsRead), search.Question{Terms: []string{"plan"}, Size: 5})
	if err != nil {
		t.Fatal(err)
	}
	if found.Count != 1 || len(found.Hits) != 1 || found.Hits[0].ID != seen {
		t.Fatalf("found %+v, want only the board of the readable hub", found)
	}
	none, err := finder.Find(t.Context(), st.Actor(), search.Question{Terms: []string{"plan"}, Size: 5})
	if err != nil || none.Count != 0 {
		t.Fatalf("a token without the scope found %+v, %v", none, err)
	}
}

// UC-WRK-18 check 9: a file or comment on a board is found only in the hubs the reader reads, on
// the board it is on; a token without the scope finds none.
func TestWhatIsOnABoardIsFoundInReadableHubsAlone(t *testing.T) {
	board := shared.ID("0193a0c0-0000-7000-8000-0000000000b9")
	seen, hidden := st.Row("0193a0c0-0000-7000-8000-0000000000b3", st.HubA, "Plan A"), st.Row("0193a0c0-0000-7000-8000-0000000000b4", st.HubB, "Plan B")
	seen.OnID, seen.Text = board, "move the launch"
	for _, comments := range []bool{false, true} {
		finder := OnBoards{
			Studio:   Studio{UnitOfWork: st.UnitOfWork{}, Reader: st.HubReader{Hubs: map[shared.ID]bool{st.HubA: true}}},
			Names:    st.Names{Rows: []searchrepo.Row{hidden, seen}},
			Comments: comments,
		}
		found, err := finder.Find(t.Context(), st.Actor(boardsRead), search.Question{Terms: []string{"launch"}, Size: 5})
		if err != nil {
			t.Fatal(err)
		}
		if found.Count != 1 || found.Hits[0].ID != seen.ID || found.Hits[0].OnKind != search.KindWhiteboard || found.Hits[0].OnID != board {
			t.Fatalf("found %+v, want the one on the readable hub's board", found)
		}
		if comments != (found.Hits[0].Snippet == "move the «launch»") {
			t.Errorf("snippet %q", found.Hits[0].Snippet)
		}
		if none, err := finder.Find(t.Context(), st.Actor(), search.Question{Terms: []string{"launch"}, Size: 5}); err != nil || none.Count != 0 {
			t.Fatalf("a token without the scope found %+v, %v", none, err)
		}
	}
}

// UC-CNV-01 check 25: a board is found by its words with the passage that holds them, in the hubs
// the reader reads alone; a board found by its title and its words is one hit, in its title's
// place, with the passage where it marks a word; a token without the scope finds none.
func TestABoardIsFoundByItsWordsInReadableHubsAlone(t *testing.T) {
	titled := st.Row("0193a0c0-0000-7000-8000-0000000000c1", st.HubA, "Retro review")
	worded := st.Row("0193a0c0-0000-7000-8000-0000000000c2", st.HubA, "Sprint 24")
	hidden := st.Row("0193a0c0-0000-7000-8000-0000000000c3", st.HubB, "Plan B")
	titledWords, hiddenWords := titled, hidden
	titledWords.Text, hiddenWords.Text = "the «review» ran long", "a «review» elsewhere"
	worded.Text = "«Review» eine Stunde früher"
	var asks []searchrepo.Ask
	finder := Finder{
		Studio: Studio{UnitOfWork: st.UnitOfWork{}, Reader: st.HubReader{Hubs: map[shared.ID]bool{st.HubA: true}}},
		Names:  st.Names{Rows: []searchrepo.Row{titled}, Words: []searchrepo.Row{hiddenWords, worded, titledWords}, Asks: &asks},
	}
	found, err := finder.Find(t.Context(), st.Actor(boardsRead), search.Question{Terms: []string{"review"}, Size: 5})
	if err != nil {
		t.Fatal(err)
	}
	if found.Count != 2 || len(found.Hits) != 2 || found.More {
		t.Fatalf("found %+v, want the two boards of the readable hub", found)
	}
	if found.Hits[0].ID != titled.ID || found.Hits[0].Snippet != titledWords.Text {
		t.Errorf("first hit %+v, want the board found by its title, with the passage that holds its words", found.Hits[0])
	}
	if found.Hits[1].ID != worded.ID || found.Hits[1].Snippet != worded.Text {
		t.Errorf("second hit %+v, want the board found by its words, with the passage", found.Hits[1])
	}
	if len(asks) != 2 {
		t.Errorf("asked %d times, want the titles and the words once each", len(asks))
	}
	if none, err := finder.Find(t.Context(), st.Actor(), search.Question{Terms: []string{"review"}, Size: 5}); err != nil || none.Count != 0 {
		t.Fatalf("a token without the scope found %+v, %v", none, err)
	}
	// A passage reads all of a board's words: it is made for the hits shown alone.
	var passed []shared.ID
	finder.Names = st.Names{Rows: []searchrepo.Row{titled}, Words: []searchrepo.Row{hiddenWords, worded, titledWords}, Passed: &passed}
	one, err := finder.Find(t.Context(), st.Actor(boardsRead), search.Question{Terms: []string{"review"}, Size: 1})
	if err != nil || one.Count != 2 || len(one.Hits) != 1 {
		t.Fatalf("a page of one found %+v, %v", one, err)
	}
	if len(passed) != 1 || passed[0] != titled.ID {
		t.Errorf("passages asked for %v, want the one hit shown alone", passed)
	}
	passed = nil
	if _, err := finder.Find(t.Context(), st.Actor(boardsRead), search.Question{Terms: []string{"review"}, Size: 2}); err != nil {
		t.Fatal(err)
	}
	if len(passed) != 2 || passed[0] != titled.ID || passed[1] != worded.ID {
		t.Errorf("passages asked for %v, want the two hits shown", passed)
	}
}

// A board found by its title whose words also answer, but whose passage marks nothing - the words'
// index holds the title, the passage does not - gets no passage: it would show other words and
// hand no word to the board.
func TestABoardFoundByItsTitleGetsNoPassageThatMarksNothing(t *testing.T) {
	titled := st.Row("0193a0c0-0000-7000-8000-0000000000c4", st.HubA, "Retro review")
	titledWords := titled
	titledWords.Text = "the sprint ran long"
	finder := Finder{
		Studio: Studio{UnitOfWork: st.UnitOfWork{}, Reader: st.HubReader{Hubs: map[shared.ID]bool{st.HubA: true}}},
		Names:  st.Names{Rows: []searchrepo.Row{titled}, Words: []searchrepo.Row{titledWords}},
	}
	found, err := finder.Find(t.Context(), st.Actor(boardsRead), search.Question{Terms: []string{"review"}, Size: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(found.Hits) != 1 || found.Hits[0].ID != titled.ID || found.Hits[0].Snippet != "" {
		t.Errorf("found %+v, want the board found by its title, without a passage", found.Hits)
	}
}

// switched answers the modules on at each hub; a hub it does not hold has none.
type switched map[shared.ID]module.Set

func (s switched) On(_ context.Context, _ appshared.ActorContext, hubID shared.ID) (module.Set, error) {
	return s[hubID], nil
}

// A hub with whiteboards switched off finds none of its boards, by title or by words, nor the
// comments on them, as every other door refuses them with module.off (UC-INS-21 check 5).
func TestTheSearchFindsNoBoardWhereWhiteboardsAreOff(t *testing.T) {
	titled := st.Row("0193a0c0-0000-7000-8000-0000000000d1", st.HubA, "Plan review")
	worded := st.Row("0193a0c0-0000-7000-8000-0000000000d2", st.HubA, "Sprint 24")
	worded.Text = "«Plan» for Monday"
	comment := st.Row("0193a0c0-0000-7000-8000-0000000000d3", st.HubA, "Sprint 24")
	comment.OnID, comment.Text = worded.ID, "the plan holds"
	studio := Studio{UnitOfWork: st.UnitOfWork{}, Reader: st.HubReader{Hubs: map[shared.ID]bool{st.HubA: true}}}
	for _, row := range []struct {
		name  string
		on    module.Set
		finds int
	}{
		{"whiteboards on", module.Set{module.Whiteboard}, 3},
		{"whiteboards off, pages on", module.Set{module.Knowledge}, 0},
	} {
		t.Run(row.name, func(t *testing.T) {
			all := search.SearchAll{
				Finders: map[string]search.Finder{
					search.KindWhiteboard: Finder{Studio: studio, Names: st.Names{Rows: []searchrepo.Row{titled}, Words: []searchrepo.Row{worded}}},
					search.KindComment:    OnBoards{Studio: studio, Names: st.Names{Rows: []searchrepo.Row{comment}}, Comments: true},
				},
				Modules: switched{st.HubA: row.on},
			}
			answer, err := all.Execute(t.Context(), st.Actor(boardsRead, "items:read"), search.SearchAllQuery{Words: "plan", Kinds: []string{search.KindWhiteboard, search.KindComment}})
			if err != nil {
				t.Fatal(err)
			}
			if len(answer.Hits) != row.finds {
				t.Errorf("found %+v, want %d hits", answer.Hits, row.finds)
			}
		})
	}
}
