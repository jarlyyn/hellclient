package conn

import (
	"io"
	"modules/world/bus"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/jarlyyn/telnet"
)

type notifyingConn struct {
	net.Conn
	once    sync.Once
	reading chan struct{}
}

func (c *notifyingConn) Read(p []byte) (int, error) {
	c.once.Do(func() { close(c.reading) })
	return c.Conn.Read(p)
}

func TestOldReceiverCannotCloseNewConnection(t *testing.T) {
	oldSocket, oldPeer := net.Pipe()
	defer oldSocket.Close()
	defer oldPeer.Close()
	newSocket, newPeer := net.Pipe()
	defer newSocket.Close()
	defer newPeer.Close()
	old := &notifyingConn{Conn: oldSocket, reading: make(chan struct{})}
	oldTelnet, err := telnet.NewConn(old)
	if err != nil {
		t.Fatal(err)
	}
	newTelnet, err := telnet.NewConn(newSocket)
	if err != nil {
		t.Fatal(err)
	}
	c := New()
	c.telnet = oldTelnet
	c.running.Store(true)
	b := bus.New()
	b.HandleConnError = func(error) {}
	b.HandleConnPrompt = func([]byte) {}
	done := make(chan struct{})
	go func() {
		c.receiver(b, oldTelnet)
		close(done)
	}()
	select {
	case <-old.reading:
	case <-time.After(time.Second):
		t.Fatal("old receiver did not start reading")
	}
	// Simulate a reconnect while the old reader is still blocked.
	c.ConnectLock.Lock()
	c.BufferLock.Lock()
	c.SendLock.Lock()
	c.telnet = newTelnet
	c.SendLock.Unlock()
	c.BufferLock.Unlock()
	c.ConnectLock.Unlock()
	oldPeer.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("old receiver did not stop")
	}
	if !c.Connected(b) || c.telnet != newTelnet {
		t.Fatal("old receiver closed the new connection")
	}
	read := make(chan error, 1)
	go func() {
		buf := make([]byte, 1)
		_, err := io.ReadFull(newPeer, buf)
		if err == nil && buf[0] != 'x' {
			err = io.ErrUnexpectedEOF
		}
		read <- err
	}()
	c.Send(b, []byte("x"))
	if err := <-read; err != nil {
		t.Fatalf("new connection is unusable: %v", err)
	}
	if err := c.Close(b); err != nil {
		t.Fatal(err)
	}
}

func TestOldReceiverCannotAppendToNewBuffer(t *testing.T) {
	oldSocket, oldPeer := net.Pipe()
	defer oldSocket.Close()
	defer oldPeer.Close()
	newSocket, newPeer := net.Pipe()
	defer newSocket.Close()
	defer newPeer.Close()
	old := &notifyingConn{Conn: oldSocket, reading: make(chan struct{})}
	oldTelnet, err := telnet.NewConn(old)
	if err != nil {
		t.Fatal(err)
	}
	newTelnet, err := telnet.NewConn(newSocket)
	if err != nil {
		t.Fatal(err)
	}
	c := New()
	c.telnet = oldTelnet
	c.running.Store(true)
	b := bus.New()
	b.HandleConnError = func(error) {}
	done := make(chan struct{})
	go func() {
		c.receiver(b, oldTelnet)
		close(done)
	}()
	select {
	case <-old.reading:
	case <-time.After(time.Second):
		t.Fatal("old receiver did not start reading")
	}
	c.ConnectLock.Lock()
	c.BufferLock.Lock()
	c.SendLock.Lock()
	c.telnet = newTelnet
	c.buffer = []byte("new")
	c.SendLock.Unlock()
	c.BufferLock.Unlock()
	c.ConnectLock.Unlock()
	written := make(chan error, 1)
	go func() {
		_, err := oldPeer.Write([]byte("x"))
		written <- err
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("old receiver did not stop")
	}
	if err := <-written; err != nil {
		t.Fatal(err)
	}
	if got := string(c.Buffer(b)); got != "new" {
		t.Fatalf("old receiver modified new buffer: %q", got)
	}
}
