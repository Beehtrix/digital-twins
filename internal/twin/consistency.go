package twin

import (
	"context"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/consistdomain"
)

// Consistency reports the consistency settings in force at the clock's now
// (card 023). A setting scheduled for later isn't in force until the clock
// reaches it.
func (t *Twin) Consistency(ctx context.Context) (consistdomain.Settings, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.healthy(); err != nil {
		return consistdomain.Settings{}, err
	}
	s, err := t.consistency.Settings(ctx)
	if err != nil {
		return consistdomain.Settings{}, fmt.Errorf("consistency: %w", err)
	}
	return s, nil
}
