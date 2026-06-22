// Package auth provides a pluggable authentication and authorization layer for
// the Global API Server. Phase 1 ships with a header-based implementation that
// integrates with an upstream gateway (e.g. KubeSphere) and a no-op
// implementation for local development and tests.
package auth

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// User represents an authenticated caller and their visibility scopes.
type User struct {
	Name              string
	VisibleFleets     []string
	VisibleWorkspaces []string
	// VisibleNamespaces maps workspace -> allowed namespaces. An empty slice for
	// a workspace means the workspace is visible but no namespace is restricted.
	VisibleNamespaces map[string][]string
	// Admin, when true, bypasses all visibility checks.
	Admin bool
}

// CanSeeFleet reports whether the user may access the given fleet.
func (u *User) CanSeeFleet(fleet string) bool {
	if u == nil || u.Admin {
		return true
	}
	return contains(u.VisibleFleets, fleet)
}

// CanSeeWorkspace reports whether the user may access the given workspace.
func (u *User) CanSeeWorkspace(workspace string) bool {
	if u == nil || u.Admin {
		return true
	}
	return contains(u.VisibleWorkspaces, workspace)
}

// CanSeeNamespace reports whether the user may access the given namespace in a
// workspace.
func (u *User) CanSeeNamespace(workspace, namespace string) bool {
	if u == nil || u.Admin {
		return true
	}
	if !u.CanSeeWorkspace(workspace) {
		return false
	}
	nsList, ok := u.VisibleNamespaces[workspace]
	if !ok || len(nsList) == 0 {
		return true
	}
	return contains(nsList, namespace)
}

func contains(haystack []string, needle string) bool {
	for _, s := range haystack {
		if strings.TrimSpace(s) == needle {
			return true
		}
	}
	return false
}

// Authenticator extracts and validates the current user from an HTTP request.
type Authenticator interface {
	Authenticate(r *http.Request) (*User, error)
}

type contextKey struct{}

var userContextKey = &contextKey{}

// WithUser attaches a User to a context.
func WithUser(ctx context.Context, user *User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// UserFromContext retrieves the User from a context. It returns nil when there
// is no authenticated user.
func UserFromContext(ctx context.Context) *User {
	if u, ok := ctx.Value(userContextKey).(*User); ok {
		return u
	}
	return nil
}

// Noop is an authenticator that allows everything. It is the default for local
// development and tests.
type Noop struct{}

// NewNoop returns a no-op authenticator.
func NewNoop() *Noop { return &Noop{} }

// Authenticate implements Authenticator.
func (n *Noop) Authenticate(r *http.Request) (*User, error) {
	return &User{Admin: true}, nil
}

// Header extracts user identity and visibility scopes from HTTP headers. It is
// intended for phase-1 deployments where an upstream gateway performs real
// authentication and forwards the resolved identity via headers.
type Header struct {
	UserHeader      string
	FleetHeader     string
	WorkspaceHeader string
	NamespaceHeader string
	Delimiter       string
}

// NewHeader returns a Header authenticator with sensible defaults.
func NewHeader(user, fleets, workspaces, namespaces, delimiter string) *Header {
	if delimiter == "" {
		delimiter = ","
	}
	return &Header{
		UserHeader:      user,
		FleetHeader:     fleets,
		WorkspaceHeader: workspaces,
		NamespaceHeader: namespaces,
		Delimiter:       delimiter,
	}
}

// Authenticate implements Authenticator.
func (h *Header) Authenticate(r *http.Request) (*User, error) {
	user := r.Header.Get(h.UserHeader)
	if user == "" {
		return nil, fmt.Errorf("missing required header %q", h.UserHeader)
	}
	visibleFleets := splitHeader(r.Header.Get(h.FleetHeader), h.Delimiter)
	return &User{
		Name:              user,
		VisibleFleets:     visibleFleets,
		VisibleWorkspaces: splitHeader(r.Header.Get(h.WorkspaceHeader), h.Delimiter),
		VisibleNamespaces: splitNamespaceHeader(r.Header.Get(h.NamespaceHeader), h.Delimiter),
	}, nil
}

func splitHeader(value, delimiter string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, delimiter)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// splitNamespaceHeader parses "ws1:ns1,ns2;ws2:ns3" into a map.
func splitNamespaceHeader(value, delimiter string) map[string][]string {
	if value == "" {
		return nil
	}
	result := make(map[string][]string)
	groups := strings.Split(value, ";")
	for _, g := range groups {
		g = strings.TrimSpace(g)
		if g == "" {
			continue
		}
		parts := strings.SplitN(g, ":", 2)
		workspace := strings.TrimSpace(parts[0])
		if workspace == "" {
			continue
		}
		if len(parts) == 1 {
			result[workspace] = nil
			continue
		}
		result[workspace] = splitHeader(parts[1], delimiter)
	}
	return result
}
