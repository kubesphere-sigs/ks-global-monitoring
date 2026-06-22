package apidoc

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenAPICoversAllRegisteredRoutes(t *testing.T) {
	routesGo, err := os.ReadFile(filepath.Join("..", "server", "routes.go"))
	require.NoError(t, err)

	re := regexp.MustCompile(`HandleFunc\("GET "\+prefix\+"([^"]+)"`)
	matches := re.FindAllStringSubmatch(string(routesGo), -1)
	require.NotEmpty(t, matches)

	want := make([]string, 0, len(matches))
	for _, m := range matches {
		want = append(want, apiPrefix+m[1])
	}
	sort.Strings(want)

	spec := BuildOpenAPI()
	got := make([]string, 0, len(spec.Paths))
	for path := range spec.Paths {
		got = append(got, path)
	}
	sort.Strings(got)

	assert.Equal(t, want, got)
}

func TestGeneratedArtifactsAreUpToDate(t *testing.T) {
	openapiBytes, err := RenderOpenAPIJSON()
	require.NoError(t, err)
	postmanBytes, err := RenderPostmanCollectionJSON()
	require.NoError(t, err)

	openapiOnDisk, err := os.ReadFile(filepath.Join("..", "..", defaultDocFile))
	require.NoError(t, err)
	postmanOnDisk, err := os.ReadFile(filepath.Join("..", "..", defaultPostmanFile))
	require.NoError(t, err)

	assert.True(t, bytes.Equal(append(openapiBytes, '\n'), openapiOnDisk), "openapi doc is stale; run `make generate-api-docs`")
	assert.True(t, bytes.Equal(append(postmanBytes, '\n'), postmanOnDisk), "postman collection is stale; run `make generate-api-docs`")
}

