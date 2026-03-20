package kafkautil

import (
	"sync"

	"github.com/segmentio/kafka-go"
)

type trackedMsg struct {
	offset int64
	msg    kafka.Message
	done   bool
}

// offsetTracker отслеживает завершённые offset'ы по партициям
// и вычисляет watermark — максимальный непрерывный offset для коммита
type offsetTracker struct {
	mu      sync.Mutex
	pending map[int][]*trackedMsg // partition → упорядоченные pending сообщения
	closeCh chan struct{}
}

func newOffsetTracker() *offsetTracker {
	return &offsetTracker{
		pending: make(map[int][]*trackedMsg),
		closeCh: make(chan struct{}),
	}
}

// track регистрирует сообщение как pending
func (t *offsetTracker) track(msg kafka.Message) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.pending[msg.Partition] = append(t.pending[msg.Partition], &trackedMsg{
		offset: msg.Offset,
		msg:    msg,
	})
}

// done помечает offset как обработанный
func (t *offsetTracker) markDone(msg kafka.Message) {
	t.mu.Lock()
	defer t.mu.Unlock()

	for _, tm := range t.pending[msg.Partition] {
		if tm.offset == msg.Offset {
			tm.done = true
			return
		}
	}
}

// watermark возвращает сообщения для коммита —
// максимальный непрерывный offset по каждой партиции
//
// пример: pending=[5,6,7,8], done={5,6,8}
//
//	watermark=6 (7 ещё не готов, 8 после gap)
func (t *offsetTracker) watermark() []kafka.Message {
	t.mu.Lock()
	defer t.mu.Unlock()

	var toCommit []kafka.Message

	for p, msgs := range t.pending {
		var commitUpTo int
		for i, tm := range msgs {
			if !tm.done {
				break
			}
			commitUpTo = i + 1
		}

		if commitUpTo == 0 {
			continue
		}

		toCommit = append(toCommit, msgs[commitUpTo-1].msg)
		t.pending[p] = msgs[commitUpTo:]
	}

	return toCommit
}

func (t *offsetTracker) close() {
	close(t.closeCh)
}
