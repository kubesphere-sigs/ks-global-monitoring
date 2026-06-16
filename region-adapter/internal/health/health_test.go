package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Gentleelephant/global-support/region-adapter/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeState struct {
	configLoaded bool
	lastAttempt  time.Time
	lastSuccess  time.Time
	lastCycleOK  bool
}

func (f *fakeState) ConfigLoaded() bool     { return f.configLoaded }
func (f *fakeState) LastAttempt() time.Time { return f.lastAttempt }
func (f *fakeState) LastSuccess() time.Time { return f.lastSuccess }
func (f *fakeState) LastCycleOK() bool      { return f.lastCycleOK }

func TestHealth_Readyz_OKWhenFresh(t *testing.T) {
	cfg := &config.Config{FreshnessThreshold: 30 * time.Second}
	state := &fakeState{configLoaded: true, lastSuccess: time.Now(), lastCycleOK: true}
	h := New(cfg, state)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rr := httptest.NewRecorder()
	h.handleReadyz(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &body))
	assert.True(t, body["ready"].(bool))
}

func TestHealth_Readyz_503WhenStale(t *testing.T) {
	cfg := &config.Config{FreshnessThreshold: 30 * time.Second}
	state := &fakeState{configLoaded: true, lastSuccess: time.Now().Add(-time.Hour), lastCycleOK: true}
	h := New(cfg, state)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rr := httptest.NewRecorder()
	h.handleReadyz(rr, req)

	assert.Equal(t, http.StatusServiceUnavailable, rr.Code)
}

func TestHealth_StatusDegradedOnFailedCycle(t *testing.T) {
	cfg := &config.Config{FreshnessThreshold: 30 * time.Second}
	state := &fakeState{configLoaded: true, lastSuccess: time.Now(), lastCycleOK: false}
	h := New(cfg, state)
	assert.Equal(t, StatusDegraded, h.Status())
}
