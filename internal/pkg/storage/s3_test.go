package storage_test

import (
	"bytes"
	"context"
	"net/http"
	"testing"
	"time"

	"moodo/internal/pkg/storage"
	"moodo/internal/testing/containers"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGenerateUploadURL_SignatureValidForPublicEndpoint verifies that the presigned
// URL is signed for the public endpoint (not the internal one), so browsers can PUT
// directly to MinIO without a Host-header signature mismatch.
//
// We simulate the Docker production split by pointing:
//   - endpoint       → "http://localhost:PORT"  (internal, signs the URL)
//   - publicEndpoint → "http://127.0.0.1:PORT"  (public, what the browser uses)
//
// Both addresses reach the same MinIO container. But they have different Host headers,
// so MinIO's signature validation will reject a PUT if the URL was signed for "localhost"
// but sent with Host "127.0.0.1". The test asserts the PUT succeeds only when the
// presigned URL is signed directly for the public endpoint.
func TestGenerateUploadURL_SignatureValidForPublicEndpoint(t *testing.T) {
	ctx := context.Background()
	c := containers.Init(ctx, t)

	// Two "addresses" for the same MinIO — simulates minio:9000 vs localhost:9000
	internalEndpoint := containers.NewTestMinioEndpoint(ctx, c.Minio)
	publicEndpoint := containers.NewTestMinioEndpointAlt(ctx, c.Minio)

	require.NotEqual(t, internalEndpoint, publicEndpoint,
		"endpoints must differ to reproduce the production hostname split")

	internalClient := containers.NewTestMinio(ctx, c.Minio)
	presignClient := containers.NewTestMinioClientWithEndpoint(c.Minio, publicEndpoint)
	store, err := storage.NewS3StorageFromClients(internalClient, presignClient, "profile-sig-test", internalEndpoint, publicEndpoint)
	require.NoError(t, err)
	require.NoError(t, store.CreateBucket(ctx))

	uploadURL, err := store.GenerateUploadURL(ctx, "test/avatar.jpg", time.Minute)
	require.NoError(t, err)

	// The URL must use the public endpoint hostname so the browser's Host header matches
	assert.Contains(t, uploadURL, publicEndpoint,
		"presigned URL must be rooted at publicEndpoint so the browser Host header matches the signature")

	// PUT must succeed: signature was computed for publicEndpoint, request Host=publicEndpoint
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader([]byte("fake-image")))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "image/png")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode,
		"PUT must succeed: if it 403s, the presigned signature uses the wrong (internal) hostname")

	// Object must be findable via the internal client (HeadObject goes through internal endpoint)
	exists, err := store.ObjectExists(ctx, "test/avatar.jpg")
	require.NoError(t, err)
	assert.True(t, exists, "object must exist after a successful PUT")
}
