package metronome

import (
	"modules/world"
	"modules/world/bus"
	"reflect"
	"testing"
	"time"
)

func TestQueueReturnsOnlyCommands(t *testing.T) {
	m := New()
	m.append([]*world.Command{{Message: "one"}, {Message: "two"}}, true)
	m.append([]*world.Command{{Message: "three"}}, false)
	if got, want := m.Queue(), []string{"one", "two", "three"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Queue() = %v, want %v", got, want)
	}
}

func TestCleanRemovesEveryExpiredEntry(t *testing.T) {
	m := New()
	for i := 0; i < 3; i++ {
		old := time.Now().Add(-time.Hour)
		m.sent.PushBack(&old)
	}
	recent := time.Now()
	m.sent.PushBack(&recent)
	m.clean()
	if m.sent.Len() != 1 || m.sent.Front().Value != &recent {
		t.Fatalf("expected only the recent entry, got %d entries", m.sent.Len())
	}
}

func TestTickerRestartAndStop(t *testing.T) {
	m := New()
	b := &bus.Bus{GetConnConnected: func() bool { return false }}
	m.SetInterval(b, time.Hour)
	old := m.tickerC
	for i := 0; i < 1000; i++ {
		m.SetInterval(b, time.Hour)
	}
	select {
	case <-old:
	default:
		t.Fatal("restarting did not stop the previous ticker")
	}
	last := m.tickerC
	m.Stop(b)
	m.Stop(b)
	select {
	case <-last:
	default:
		t.Fatal("Stop did not stop the ticker")
	}
	if m.tickerC != nil {
		t.Fatal("Stop did not clear the ticker channel")
	}
}
