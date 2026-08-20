package store

func (memory *Memory) Counts() (int, int) {
	memory.mu.RLock()
	defer memory.mu.RUnlock()
	return len(memory.protocols), len(memory.runs)
}
