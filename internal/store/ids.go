package store

import (
	"fmt"
	"sync/atomic"
)

type IDs struct {
	protocol uint64
	run      uint64
}

func (ids *IDs) NextProtocol() string {
	value := atomic.AddUint64(&ids.protocol, 1)
	return fmt.Sprintf("protocol-%03d", value)
}

func (ids *IDs) NextRun() string {
	value := atomic.AddUint64(&ids.run, 1)
	return fmt.Sprintf("run-%03d", value)
}
