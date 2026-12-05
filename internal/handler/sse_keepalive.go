package handler

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	officialtypes "aurora/typings/official"
)

// sseKeepalive holds a streaming response open while the answer is produced.
//
// The tool-calling path has to buffer the whole turn before it can parse
// <tool_call> blocks, so nothing is written for as long as the model takes.
// aurora needs 30-130s for a tool turn (chonk answers in one), and clients that
// enforce a stream idle timeout close the connection long before that — opencode
// did, and the abort surfaced as "the file-reading tool isn't responding".
//
// The frame is a real `data:` chunk carrying an empty delta, NOT an SSE comment.
// Comments are legal and every parser ignores them, but the gateway between the
// client and aurora parses SSE events and forwards only data payloads: a comment
// never reached the client, so the client still timed out on response headers.
// An empty delta changes nothing for the client and travels the normal path.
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

func startSSEKeepalive(w gin.ResponseWriter, model string, interval time.Duration) *sseKeepalive {
	k := &sseKeepalive{w: w, tick: time.NewTicker(interval), stop: make(chan struct{})}
	chunk := officialtypes.NewChatCompletionChunk("", model)
	frame := "data: " + chunk.String() + "\n\n"
	go func() {
		for {
			select {
			case <-k.stop:
				return
			case <-k.tick.C:
				k.write(frame)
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
