package titan

import (
	"modules/world"
	"modules/world/bus"
	"testing"
	"time"
)

func TestDeleteUserItemsAutosavesWorld(t *testing.T) {
	for _, kind := range []string{"alias", "trigger", "timer"} {
		t.Run(kind, func(t *testing.T) {
			owner := New()
			owner.Path = t.TempDir()
			saved := make(chan struct{}, 1)
			w := &bus.Bus{
				GetAutoSave: func() bool { return true },
				DoEncode: func() ([]byte, error) {
					saved <- struct{}{}
					return []byte("saved"), nil
				},
			}
			owner.Worlds["game"] = w
			switch kind {
			case "alias":
				a := &world.Alias{ID: "item"}
				a.SetByUser(true)
				w.GetAlias = func(string) *world.Alias { return a }
				w.DoDeleteAlias = func(string) bool { return true }
				owner.HandleCmdDeleteAlias("game", "item")
			case "trigger":
				tr := &world.Trigger{ID: "item"}
				tr.SetByUser(true)
				w.GetTrigger = func(string) *world.Trigger { return tr }
				w.DoDeleteTrigger = func(string) bool { return true }
				owner.HandleCmdDeleteTrigger("game", "item")
			case "timer":
				ti := &world.Timer{ID: "item"}
				ti.SetByUser(true)
				w.GetTimer = func(string) *world.Timer { return ti }
				w.DoDeleteTimer = func(string) bool { return true }
				owner.HandleCmdDeleteTimer("game", "item")
			}
			select {
			case <-saved:
				// Wait for the save to finish before the temporary directory is removed.
				owner.Locker.Lock()
				owner.Locker.Unlock()
			case <-time.After(time.Second):
				t.Fatal("world was not autosaved")
			}
		})
	}
}
