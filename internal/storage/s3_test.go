package storage_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/shridarpatil/whatomate/internal/config"
	"github.com/shridarpatil/whatomate/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// NewS3Client validation: bucket and region required.

func TestNewS3Client_RequiresBucket(t *testing.T) {
	_, err := storage.NewS3Client(&config.StorageConfig{
		S3Region: "us-east-1",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "s3_bucket")
}

func TestNewS3Client_RequiresRegion(t *testing.T) {
	_, err := storage.NewS3Client(&config.StorageConfig{
		S3Bucket: "my-bucket",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "s3_region")
}

func TestNewS3Client_Succeeds_WithBucketAndRegion(t *testing.T) {
	c, err := storage.NewS3Client(&config.StorageConfig{
		S3Bucket: "b",
		S3Region: "us-east-1",
	})
	require.NoError(t, err)
	assert.NotNil(t, c)
}

func TestNewS3Client_AcceptsStaticCredentials(t *testing.T) {
	c, err := storage.NewS3Client(&config.StorageConfig{
		S3Bucket: "b",
		S3Region: "us-east-1",
		S3Key:    "AKIA...",
		S3Secret: "secret",
	})
	require.NoError(t, err)
	assert.NotNil(t, c)
}

// Without s3_key/s3_secret the AWS default credential chain is used, so an
// attached IAM role (or, here, the environment) supplies the credentials.
func TestNewS3Client_UsesDefaultCredentialChain(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAFROMENV")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "envsecret")

	c, err := storage.NewS3Client(&config.StorageConfig{
		S3Bucket: "b",
		S3Region: "us-east-1",
	})
	require.NoError(t, err)

	url, err := c.GetPresignedURL(context.Background(), "recordings/1.wav", 15*time.Minute)
	require.NoError(t, err)
	assert.Contains(t, url, "AKIAFROMENV")
}

// A custom endpoint (Cloudflare R2 in production) must be used instead of AWS,
// with path-style addressing. Presigning is offline, so this needs no network.
func TestNewS3Client_CustomEndpoint_UsedForPresignedURLs(t *testing.T) {
	c, err := storage.NewS3Client(&config.StorageConfig{
		S3Bucket:   "watix-media",
		S3Region:   "auto",
		S3Key:      "key",
		S3Secret:   "secret",
		S3Endpoint: "https://acct123.r2.cloudflarestorage.com",
	})
	require.NoError(t, err)

	url, err := c.GetPresignedURL(context.Background(), "media/images/a.jpg", 15*time.Minute)
	require.NoError(t, err)
	assert.Contains(t, url, "https://acct123.r2.cloudflarestorage.com/watix-media/media/images/a.jpg")
	assert.NotContains(t, url, "amazonaws.com")
}

// Exists talks to the configured endpoint, so a fake S3 server can stand in
// for R2 and report found / not found / broken.
func newExistsTestClient(t *testing.T, status int) *storage.S3Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodHead, r.Method)
		assert.Equal(t, "/bucket/media/videos/a.mp4", r.URL.Path)
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	c, err := storage.NewS3Client(&config.StorageConfig{
		S3Bucket: "bucket", S3Region: "auto", S3Key: "k", S3Secret: "s", S3Endpoint: srv.URL,
	})
	require.NoError(t, err)
	return c
}

func TestS3Client_Exists(t *testing.T) {
	ctx := context.Background()

	exists, err := newExistsTestClient(t, http.StatusOK).Exists(ctx, "media/videos/a.mp4")
	require.NoError(t, err)
	assert.True(t, exists, "200 means the object is there")

	exists, err = newExistsTestClient(t, http.StatusNotFound).Exists(ctx, "media/videos/a.mp4")
	require.NoError(t, err)
	assert.False(t, exists, "404 means the object was removed (e.g. lifecycle rule)")

	exists, err = newExistsTestClient(t, http.StatusForbidden).Exists(ctx, "media/videos/a.mp4")
	assert.Error(t, err, "other failures are reported, not treated as missing")
	assert.True(t, exists, "callers fail open on errors")
}
