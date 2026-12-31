package info

import (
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
