package queue

import (
	"modules/world"
	"modules/world/bus"
	"testing"
	"time"
)

func TestFlushKeepsLockedCommandsWithoutDeadlock(t *testing.T) {
	q := New()
	b := &bus.Bus{GetQueueDelay: func() int { return 60000 }}
	q.Append(b, &world.Command{Message: "keep", Locked: true})
	q.Append(b, &world.Command{Message: "discard"})
	done := make(chan int, 1)
	go func() { done <- q.Flush(b, false) }()
	select {
	case removed := <-done:
		if removed != 1 {
			t.Fatalf("removed %d commands, want 1", removed)
		}
	case <-time.After(time.Second):
		t.Fatal("Flush deadlocked")
	}
	remaining := q.ListQueue()
	if len(remaining) != 1 || remaining[0].Message != "keep" {
		t.Fatalf("unexpected remaining commands: %v", remaining)
	}
	q.Flush(b, true)
}

func TestFlushResumesIdleLockedCommands(t *testing.T) {
	q := New()
	q.List.PushBack(&world.Command{Message: "keep", Locked: true})
	var sent []string
	b := &bus.Bus{
		GetQueueDelay:   func() int { return 0 },
		DoMetronomeSend: func(cmd *world.Command) { sent = append(sent, cmd.Message) },
	}
	if removed := q.Flush(b, false); removed != 0 {
		t.Fatalf("removed %d commands, want 0", removed)
	}
	if len(sent) != 1 || sent[0] != "keep" {
		t.Fatalf("unexpected sent commands: %v", sent)
	}
}

func TestStaleTimerDoesNotSendNewCommands(t *testing.T) {
	for _, reset := range []string{"flush", "delay update"} {
		t.Run(reset, func(t *testing.T) {
			q := New()
			var sent []string
			b := &bus.Bus{
				GetQueueDelay:   func() int { return 60000 },
				DoMetronomeSend: func(cmd *world.Command) { sent = append(sent, cmd.Message) },
			}
			q.Append(b, &world.Command{Message: "old"})
			oldGeneration := q.generation
			if reset == "flush" {
				q.Flush(b, true)
				q.Append(b, &world.Command{Message: "new"})
			} else {
				q.onDelayUpdate(b)
			}
			q.afterDelay(b, oldGeneration)
			if len(sent) != 0 || !q.Pending || q.List.Len() != 1 {
				t.Fatalf("stale callback changed queue: sent=%v pending=%v length=%d", sent, q.Pending, q.List.Len())
			}
			q.afterDelay(b, q.generation)
			if len(sent) != 1 || q.Pending || q.List.Len() != 0 {
				t.Fatalf("current callback failed: sent=%v pending=%v length=%d", sent, q.Pending, q.List.Len())
			}
		})
	}
}
