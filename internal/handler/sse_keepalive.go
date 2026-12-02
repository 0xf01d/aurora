package handler

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// sseKeepalive holds a streaming response open while the answer is produced.
//
// The tool-calling path has to buffer the whole turn before it can parse
// <tool_call> blocks, so nothing is written for as long as the model takes.
// aurora needs 30-130s for a tool turn (chonk answers in one), and clients that
// enforce a stream idle timeout close the connection long before that — opencode
// did, and the abort surfaced as "the file-reading tool isn't responding".
//
// Comment frames (a line starting with ':') are valid SSE that every parser
// ignores, so they keep the socket alive without inventing content.
//
// The first frame is only written on the first tick. A turn that finishes
// sooner never touches the response, which leaves the normal JSON error path
// intact for fast failures.
type sseKeepalive struct {
	mu   sync.Mutex
	w    gin.ResponseWriter
	tick *time.Ticker
	stop chan struct{}
	once sync.Once
}

func startSSEKeepalive(w gin.ResponseWriter, interval time.Duration) *sseKeepalive {
	k := &sseKeepalive{w: w, tick: time.NewTicker(interval), stop: make(chan struct{})}
	go func() {
		for {
			select {
			case <-k.stop:
				return
			case <-k.tick.C:
				k.mu.Lock()
				if _, err := k.w.WriteString(": keepalive\n\n"); err == nil {
					k.w.Flush()
				}
				k.mu.Unlock()
			}
		}
	}()
	return k
}

// write emits one SSE frame while holding the same lock the keepalive uses, so
// a tick can never land in the middle of a frame.
func (k *sseKeepalive) write(frame string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if _, err := k.w.WriteString(frame); err == nil {
		k.w.Flush()
	}
}

func (k *sseKeepalive) close() {
	k.once.Do(func() {
		k.tick.Stop()
		close(k.stop)
	})
}
