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
