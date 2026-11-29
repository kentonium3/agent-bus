package messaging

// Subscribe captures the generation and its wake channel in one critical
// section. A broadcast racing the caller's snapshot closes that channel.
func (n *Notifier) Subscribe() (generation uint64, changed <-chan struct{}) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.changed == nil {
		n.changed = make(chan struct{})
	}
	return n.generation, n.changed
}

func (n *Notifier) Broadcast() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.changed != nil {
		close(n.changed)
	}
	n.generation++
	n.changed = make(chan struct{})
}
