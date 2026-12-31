package info

import (
	"fmt"
	"modules/world"
	"modules/world/bus"
	"sync"
	"testing"
)

func TestConcurrentLineOperations(t *testing.T) {
	i := New()
	b := bus.New()
	b.GetMaxLines = func() int { return 20 }
	b.GetMaxRecent = func() int { return 10 }
	b.GetMaxHistory = func() int { return 10 }
	i.Init(b)
	// Line update listeners may synchronously query the buffer.
	b.BindLinesEvent(i, func(b *bus.Bus, lines []*world.Line) { i.CurrentLines(b) })
	var wg sync.WaitGroup
	for n := 0; n < 4; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				switch n {
				case 0:
					i.onNewLine(b, &world.Line{Type: world.LineTypeReal})
				case 1:
					i.DeleteLines(b, 1)
				case 2:
					i.OmitOutput(b)
				case 3:
					i.CurrentLines(b)
					i.GetRecentLines(5)
				}
			}
		}(n)
	}
	wg.Wait()
}

func TestDisabledRecentLines(t *testing.T) {
	i := New()
	b := bus.New()
	b.GetMaxLines = func() int { return 10 }
	b.GetMaxRecent = func() int { return 0 }
	b.GetMaxHistory = func() int { return 10 }
	i.Init(b)
	i.onNewLine(b, &world.Line{Type: world.LineTypeReal})
	if got := i.GetRecentLines(1); len(got) != 0 {
		t.Fatalf("disabled recent lines = %v", got)
	}
}

func TestConcurrentHistoryNotifications(t *testing.T) {
	i := New()
	b := bus.New()
	b.GetMaxLines = func() int { return 10 }
	b.GetMaxRecent = func() int { return 10 }
	b.GetMaxHistory = func() int { return 10 }
	i.Init(b)
	const iterations = 100
	notifications := make(chan struct{}, 3*iterations)
	b.BindHistoriesEvent(i, func(_ *bus.Bus, _ []string) { notifications <- struct{}{} })
	var wg sync.WaitGroup
	for n := 0; n < 3; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				switch n {
				case 0:
					i.AddHistory(b, fmt.Sprint(j))
				case 1:
					i.GetHistories(b)
				case 2:
					i.FlushHistories(b)
				}
			}
		}(n)
	}
	wg.Wait()
	for n := 0; n < 3*iterations; n++ {
		<-notifications
	}
}
