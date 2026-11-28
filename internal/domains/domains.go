// Package domains is the one list of event-log domains the twin runs. The
// twin, the story builder and anything else that needs a log built like the
// twin's call All, so a new domain (pull requests, card 017) is added here
// and nowhere else. It imports only the domains, so it is cheap to depend on.
package domains

import (
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
)

// All builds a fresh set of every domain. It is an eventlog.Factory: the log
// calls it once for itself and once for each dry run of its schedule.
func All() []eventlog.Domain { return []eventlog.Domain{orgdomain.New()} }
