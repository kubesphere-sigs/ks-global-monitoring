package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNoop_AllowsAll(t *testing.T) {
	noop := NewNoop()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	user, err := noop.Authenticate(req)
	require.NoError(t, err)
	assert.True(t, user.Admin)
	assert.True(t, user.CanSeeRegion("any"))
	assert.True(t, user.CanSeeWorkspace("any"))
	assert.True(t, user.CanSeeNamespace("any", "any"))
}

func TestHeader_MissingUser(t *testing.T) {
	h := NewHeader("X-User", "X-Regions", "X-Workspaces", "X-Namespaces", ",")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	_, err := h.Authenticate(req)
	require.Error(t, err)
}

func TestHeader_ParsesVisibility(t *testing.T) {
	h := NewHeader("X-User", "X-Regions", "X-Workspaces", "X-Namespaces", ",")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-User", "alice")
	req.Header.Set("X-Regions", "region-a, region-b")
	req.Header.Set("X-Workspaces", "ws1, ws2")
	req.Header.Set("X-Namespaces", "ws1:ns1,ns2;ws2:")

	user, err := h.Authenticate(req)
	require.NoError(t, err)
	assert.Equal(t, "alice", user.Name)
	assert.True(t, user.CanSeeRegion("region-a"))
	assert.False(t, user.CanSeeRegion("region-c"))
	assert.True(t, user.CanSeeWorkspace("ws1"))
	assert.True(t, user.CanSeeNamespace("ws1", "ns1"))
	assert.False(t, user.CanSeeNamespace("ws1", "ns3"))
	assert.True(t, user.CanSeeNamespace("ws2", "any"))
}

func TestUserFromContext_Missing(t *testing.T) {
	ctx := context.Background()
	assert.Nil(t, UserFromContext(ctx))
}

func TestWithUser(t *testing.T) {
	ctx := WithUser(context.Background(), &User{Name: "bob"})
	assert.Equal(t, "bob", UserFromContext(ctx).Name)
}
