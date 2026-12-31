package automation

import (
	"modules/world"
	"testing"
)

func TestTrigger(t *testing.T) {

}

func TestSetTriggerOptionReindexesAndRejectsDuplicateName(t *testing.T) {
	triggers := NewTriggers()
	first := &world.Trigger{ID: "1", Name: "first", Group: "old"}
	second := &world.Trigger{ID: "2", Name: "second"}
	triggers.AddTrigger(first, false)
	triggers.AddTrigger(second, false)
	if result, ok, found := triggers.SetTriggerOption(first.PrefixedName(), "group", "new"); !result || !ok || !found {
		t.Fatal("group update failed")
	}
	if len(triggers.Grouped["old"]) != 0 || triggers.Grouped["new"][first.ID] == nil {
		t.Fatal("group indexes were not updated")
	}
	if result, ok, found := triggers.SetTriggerOption(first.PrefixedName(), "name", "second"); result || !ok || !found {
		t.Fatal("duplicate name was accepted")
	}
	if triggers.Named[first.PrefixedName()].Data.ID != "1" || triggers.Named[second.PrefixedName()].Data.ID != "2" {
		t.Fatal("duplicate name changed indexes")
	}
	old := first.PrefixedName()
	if result, ok, found := triggers.SetTriggerOption(old, "name", "renamed"); !result || !ok || !found {
		t.Fatal("name update failed")
	}
	if triggers.HasNamedTrigger(old) || !triggers.HasNamedTrigger(first.PrefixedName()) {
		t.Fatal("name indexes were not updated")
	}
}

func TestSequenceOptionsResortQueues(t *testing.T) {
	triggers := NewTriggers()
	triggers.AddTrigger(&world.Trigger{ID: "1", Name: "first", Sequence: 1}, false)
	triggers.AddTrigger(&world.Trigger{ID: "2", Name: "second", Sequence: 2}, false)
	triggers.Queue()
	if result, ok, found := triggers.SetTriggerOption(world.PrefixedName("second", false), "sequence", "0"); !result || !ok || !found {
		t.Fatal("trigger sequence update failed")
	}
	if triggers.Queue()[0].Data.ID != "2" {
		t.Fatal("trigger queue was not resorted")
	}
	aliases := NewAliases()
	aliases.AddAlias(&world.Alias{ID: "1", Name: "first", Sequence: 1}, false)
	aliases.AddAlias(&world.Alias{ID: "2", Name: "second", Sequence: 2}, false)
	aliases.Queue()
	if result, ok, found := aliases.SetAliasOption(world.PrefixedName("second", false), "sequence", "0"); !result || !ok || !found {
		t.Fatal("alias sequence update failed")
	}
	if aliases.Queue()[0].Data.ID != "2" {
		t.Fatal("alias queue was not resorted")
	}
}
