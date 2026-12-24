package kerneltest

import "github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"

// AgentsLock is a fake agentslock.Store. It keeps the encoded lock, so it
// validates and orders rows as the real store does.
type AgentsLock struct {
	Data    []byte // lock bytes; empty means an absent lock
	LoadErr error
	SaveErr error
	Saves   int // successful saves
}

var _ agentslock.Store = (*AgentsLock)(nil)

// Load returns the saved rows in lock order.
func (l *AgentsLock) Load() ([]agentslock.Row, error) {
	if l.LoadErr != nil {
		return nil, l.LoadErr
	}
	return agentslock.Parse(l.Data)
}

// Save replaces the rows, or returns SaveErr and keeps them.
func (l *AgentsLock) Save(rows []agentslock.Row) error {
	if l.SaveErr != nil {
		return l.SaveErr
	}
	data, err := agentslock.Encode(rows)
	if err != nil {
		return err
	}
	l.Data = data
	l.Saves++
	return nil
}
