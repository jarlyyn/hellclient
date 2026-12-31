package automation

import (
	"modules/world"
	"testing"
	"time"
)

func waitTimerTest(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for timer callback")
	}
}

func TestTimerStopDuringCallback(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	timer := &Timer{Data: &world.Timer{Hour: 1}, OnFire: func(*world.Timer) {
		close(entered)
		<-release
	}}
	timer.Start()
	timer.Locker.Lock()
	generation := timer.generation
	timer.Timer.Stop()
	timer.Locker.Unlock()
	go func() {
		timer.onFire(generation)
		close(done)
	}()
	waitTimerTest(t, entered)
	timer.Stop()
	close(release)
	waitTimerTest(t, done)
	timer.Locker.Lock()
	defer timer.Locker.Unlock()
	if timer.active || timer.Timer != nil {
		t.Fatal("stopped timer was rescheduled")
	}
}

func TestTimerStaleCallbackDoesNotReplaceRestart(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan struct{})
	timer := &Timer{Data: &world.Timer{Hour: 1}, OnFire: func(*world.Timer) {
		close(entered)
		<-release
	}}
	timer.Start()
	timer.Locker.Lock()
	generation := timer.generation
	timer.Timer.Stop()
	timer.Locker.Unlock()
	go func() {
		timer.onFire(generation)
		close(done)
	}()
	waitTimerTest(t, entered)
	timer.Stop()
	timer.Start()
	timer.Locker.Lock()
	restarted := timer.Timer
	timer.Locker.Unlock()
	close(release)
	waitTimerTest(t, done)
	timer.Locker.Lock()
	if timer.Timer != restarted || !timer.active {
		timer.Locker.Unlock()
		timer.Stop()
		t.Fatal("stale callback changed the restarted timer")
	}
	timer.Locker.Unlock()
	timer.Stop()
}

func TestTimersRemoveDuringCallback(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan struct{})
	timers := NewTimers()
	timers.OnFire = func(*world.Timer) {
		close(entered)
		<-release
		close(finished)
	}
	timers.AddTimer(&world.Timer{ID: "test", Enabled: true, Second: 0.01}, false)
	waitTimerTest(t, entered)
	timer := timers.All["test"]
	if !timers.RemoveTimer("test") {
		t.Fatal("timer was not removed")
	}
	close(release)
	waitTimerTest(t, finished)
	// Wait for onFire to finish its post-callback scheduling decision.
	timer.Locker.Lock()
	defer timer.Locker.Unlock()
	if timer.active || timer.Timer != nil {
		t.Fatal("removed timer remains active")
	}
}

func TestOneShotStaleCallbackKeepsCurrentTimer(t *testing.T) {
	for _, operation := range []string{"update", "replace", "restart"} {
		t.Run(operation, func(t *testing.T) {
			timers := NewTimers()
			fired := make(chan struct{}, 1)
			timers.OnFire = func(*world.Timer) { fired <- struct{}{} }
			data := &world.Timer{ID: "test", Name: "timer", Enabled: true, OneShot: true, Hour: 1}
			if !timers.AddTimer(data, false) {
				t.Fatal("could not add timer")
			}
			t.Cleanup(timers.Flush)
			original := timers.All[data.ID]
			entered := make(chan struct{})
			release := make(chan struct{})
			done := make(chan struct{})
			original.Locker.Lock()
			generation := original.generation
			original.Timer.Stop()
			callback := original.onFireWithGeneration
			original.onFireWithGeneration = func(data *world.Timer, generation uint64) {
				close(entered)
				<-release
				callback(data, generation)
			}
			original.Locker.Unlock()
			go func() {
				original.onFire(generation)
				close(done)
			}()
			waitTimerTest(t, entered)

			switch operation {
			case "update":
				updated := *data
				updated.Hour = 2
				if timers.DoUpdateTimer(&updated) != world.UpdateOK {
					t.Fatal("could not update timer")
				}
			case "replace":
				if !timers.RemoveTimer(data.ID) || !timers.AddTimer(&world.Timer{ID: data.ID, Name: data.Name, Enabled: true, OneShot: true, Hour: 2}, false) {
					t.Fatal("could not replace timer")
				}
			case "restart":
				if !timers.EnableTimerByName(data.PrefixedName(), false) || !timers.EnableTimerByName(data.PrefixedName(), true) {
					t.Fatal("could not restart timer")
				}
			}
			close(release)
			waitTimerTest(t, done)
			if timers.GetTimer(data.ID) == nil {
				t.Fatal("stale callback removed the current timer")
			}
			select {
			case <-fired:
				t.Fatal("stale callback fired")
			default:
			}
		})
	}
}

func TestOneShotCurrentCallbackRemovesTimer(t *testing.T) {
	timers := NewTimers()
	fired := make(chan struct{}, 1)
	timers.OnFire = func(*world.Timer) { fired <- struct{}{} }
	if !timers.AddTimer(&world.Timer{ID: "test", Enabled: true, OneShot: true, Hour: 1}, false) {
		t.Fatal("could not add timer")
	}
	t.Cleanup(timers.Flush)
	timer := timers.All["test"]
	timer.Locker.Lock()
	generation := timer.generation
	timer.Timer.Stop()
	timer.Locker.Unlock()
	timer.onFire(generation)
	waitTimerTest(t, fired)
	if timers.GetTimer("test") != nil {
		t.Fatal("one-shot timer was not removed")
	}
}

func TestSetTimerGroupRemovesOldIndex(t *testing.T) {
	timers := NewTimers()
	data := &world.Timer{ID: "test", Name: "timer", Group: "old"}
	if !timers.AddTimer(data, false) {
		t.Fatal("could not add timer")
	}
	if result, ok, found := timers.SetTimerOption(data.PrefixedName(), "group", "new"); !result || !ok || !found {
		t.Fatal("could not update timer group")
	}
	if _, exists := timers.Grouped["old"]; exists {
		t.Fatal("old group retained a reference to the timer")
	}
	if timers.Grouped["new"][data.ID] == nil {
		t.Fatal("new group does not contain the timer")
	}
	timers.RemoveTimer(data.ID)
	if len(timers.Grouped) != 0 {
		t.Fatal("group index retained a removed timer")
	}
}
