package resource

// PeerSnapshot visits one already-captured ordered batch of cached peer values.
// Its producer acquires the batch before the Workspace lock, without discovery
// or provider requests. Each visit is synchronous, restarts from the beginning,
// stops when visit returns false, and retains no visit callback. Values remain
// observations, never authenticated identity or permission.
type PeerSnapshot func(visit func(WorkspacePeer) bool)

// Visit treats an absent snapshot as an empty batch. Repeated visits are needed
// when selection and refresh inspect the same captured discovery observation.
func (s PeerSnapshot) Visit(visit func(WorkspacePeer) bool) {
	if s != nil && visit != nil {
		s(visit)
	}
}
