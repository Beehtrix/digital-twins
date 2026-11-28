package orgdomain

import (
	"fmt"
	"maps"
	"slices"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
)

// Event types for Apps and their installations.
const (
	TypeAppRegistered          eventlog.Type = "app_registered"
	TypeAppInstalled           eventlog.Type = "app_installed"
	TypeAppInstallationChanged eventlog.Type = "app_installation_changed"
	TypeAppUninstalled         eventlog.Type = "app_uninstalled"
)

// AppRegistered is a user registering a GitHub App, for themselves or for an
// organisation they own. It creates the App and its bot, whose login is
// "<slug>[bot]" and which can then act. Both take the event's database ID.
type AppRegistered struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Owner is the user or organisation that owns the App.
	Owner string `json:"owner"`
}

// EventType implements eventlog.Payload.
func (AppRegistered) EventType() eventlog.Type { return TypeAppRegistered }

func (p AppRegistered) check(d *Domain, ev eventlog.Event) error {
	if !slugPattern.MatchString(p.Slug) {
		return fmt.Errorf("%w: slug %q", eventlog.ErrInvalid, p.Slug)
	}
	if p.Name == "" {
		return fmt.Errorf("%w: an App needs a name", eventlog.ErrInvalid)
	}
	if err := d.requireUserActor(ev); err != nil {
		return err
	}
	if o := d.orgs[fold(p.Owner)]; o != nil {
		if !o.isOwner(ev.Actor) {
			return fmt.Errorf("%w: %q is not an owner of %s", eventlog.ErrNotAllowed, ev.Actor, o.login)
		}
	} else if u, err := d.user(p.Owner); err != nil {
		return fmt.Errorf("owner of the App: %w", err)
	} else if fold(u.login) != fold(ev.Actor) {
		return fmt.Errorf("%w: %q can't register an App for %q", eventlog.ErrNotAllowed, ev.Actor, u.login)
	}
	if d.apps[fold(p.Slug)] != nil {
		return fmt.Errorf("%w: App %q", eventlog.ErrExists, p.Slug)
	}
	return nil
}

func (p AppRegistered) apply(d *Domain, ev eventlog.Event) {
	d.apps[fold(p.Slug)] = &app{slug: p.Slug, owner: p.Owner, id: ev.Seq}
}

// AppInstalled is an organisation owner installing an App on the
// organisation, on all repositories or a chosen few, with the permissions the
// installation holds (permission name to "read", "write" or "admin").
type AppInstalled struct {
	App         string            `json:"app"`
	Org         string            `json:"org"`
	Selection   Selection         `json:"repository_selection"`
	Repos       []string          `json:"repositories,omitempty"`
	Permissions map[string]string `json:"permissions"`
}

// EventType implements eventlog.Payload.
func (AppInstalled) EventType() eventlog.Type { return TypeAppInstalled }

func (p AppInstalled) check(d *Domain, ev eventlog.Event) error {
	if _, err := d.requireOwner(p.Org, ev); err != nil {
		return err
	}
	if d.apps[fold(p.App)] == nil {
		return fmt.Errorf("%w: App %q", eventlog.ErrReference, p.App)
	}
	if d.installations[installKey(p.Org, p.App)] != nil {
		return fmt.Errorf("%w: %s is already installed on %s", eventlog.ErrExists, p.App, p.Org)
	}
	return checkInstallation(d, p.Org, p.Selection, p.Repos, p.Permissions)
}

func (p AppInstalled) apply(d *Domain, _ eventlog.Event) {
	d.installations[installKey(p.Org, p.App)] = newInstallation(p.Selection, p.Repos, p.Permissions)
}

// AppInstallationChanged is an owner replacing an installation's repository
// selection and permissions with new ones.
type AppInstallationChanged struct {
	App         string            `json:"app"`
	Org         string            `json:"org"`
	Selection   Selection         `json:"repository_selection"`
	Repos       []string          `json:"repositories,omitempty"`
	Permissions map[string]string `json:"permissions"`
}

// EventType implements eventlog.Payload.
func (AppInstallationChanged) EventType() eventlog.Type { return TypeAppInstallationChanged }

func (p AppInstallationChanged) check(d *Domain, ev eventlog.Event) error {
	if _, err := d.requireOwner(p.Org, ev); err != nil {
		return err
	}
	if d.installations[installKey(p.Org, p.App)] == nil {
		return fmt.Errorf("%w: %s is not installed on %s", eventlog.ErrReference, p.App, p.Org)
	}
	return checkInstallation(d, p.Org, p.Selection, p.Repos, p.Permissions)
}

func (p AppInstallationChanged) apply(d *Domain, _ eventlog.Event) {
	d.installations[installKey(p.Org, p.App)] = newInstallation(p.Selection, p.Repos, p.Permissions)
}

// AppUninstalled is an owner removing an installation.
type AppUninstalled struct {
	App string `json:"app"`
	Org string `json:"org"`
}

// EventType implements eventlog.Payload.
func (AppUninstalled) EventType() eventlog.Type { return TypeAppUninstalled }

func (p AppUninstalled) check(d *Domain, ev eventlog.Event) error {
	if _, err := d.requireOwner(p.Org, ev); err != nil {
		return err
	}
	if d.installations[installKey(p.Org, p.App)] == nil {
		return fmt.Errorf("%w: %s is not installed on %s", eventlog.ErrReference, p.App, p.Org)
	}
	return nil
}

func (p AppUninstalled) apply(d *Domain, _ eventlog.Event) {
	delete(d.installations, installKey(p.Org, p.App))
}

func checkInstallation(d *Domain, orgLogin string, sel Selection, repos []string, perms map[string]string) error {
	if !sel.valid() {
		return fmt.Errorf("%w: repository selection %q (want all or selected)", eventlog.ErrInvalid, sel)
	}
	if sel == SelectionAll && len(repos) > 0 {
		return fmt.Errorf("%w: repositories given for selection all", eventlog.ErrInvalid)
	}
	if sel == SelectionSelected && len(repos) == 0 {
		return fmt.Errorf("%w: selection selected needs repositories", eventlog.ErrInvalid)
	}
	seen := map[string]bool{}
	for _, name := range repos {
		if seen[fold(name)] {
			return fmt.Errorf("%w: repository %q listed twice", eventlog.ErrInvalid, name)
		}
		seen[fold(name)] = true
		if !d.RepoExists(orgLogin + "/" + name) {
			return fmt.Errorf("%w: repository %s/%s", eventlog.ErrReference, orgLogin, name)
		}
	}
	if len(perms) == 0 {
		return fmt.Errorf("%w: an installation needs permissions", eventlog.ErrInvalid)
	}
	for _, name := range slices.Sorted(maps.Keys(perms)) {
		level := perms[name]
		if name == "" || !slices.Contains([]string{"read", "write", "admin"}, level) {
			return fmt.Errorf("%w: permission %q: %q (want read, write or admin)", eventlog.ErrInvalid, name, level)
		}
	}
	return nil
}

func newInstallation(sel Selection, repos []string, perms map[string]string) *installation {
	in := &installation{selection: sel, repos: map[string]bool{}, permissions: map[string]string{}}
	for _, name := range repos {
		in.repos[fold(name)] = true
	}
	maps.Copy(in.permissions, perms)
	return in
}
