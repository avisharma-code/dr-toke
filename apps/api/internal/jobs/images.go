package jobs

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/riverqueue/river"

	"github.com/dr-toke/api/internal/config"
)

type ImageArgs struct {
	ClusterID string `json:"cluster_id"`
	SourceURL string `json:"source_url"`
}

func (ImageArgs) Kind() string { return "image" }

type ImageWorker struct {
	river.WorkerDefaults[ImageArgs]
	Pool   *pgxpool.Pool
	Minio  *minio.Client
	Cfg    *config.Config
	client *river.Client[pgx.Tx]
	http   *http.Client
}

func (w *ImageWorker) SetClient(c *river.Client[pgx.Tx]) { w.client = c }

func (w *ImageWorker) Work(ctx context.Context, job *river.Job[ImageArgs]) error {
	if w.Minio == nil {
		return nil // MinIO not configured, skip
	}
	if job.Args.SourceURL == "" {
		return nil
	}

	// Download image
	httpClient := w.http
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}

	req, err := http.NewRequestWithContext(ctx, "GET", job.Args.SourceURL, nil)
	if err != nil {
		return nil // bad URL, skip silently
	}
	req.Header.Set("User-Agent", w.Cfg.ScrapeUserAgent)

	resp, err := httpClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		slog.Warn("image download failed", "url", job.Args.SourceURL)
		return nil // don't fail the job — image is optional
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20)) // 10MB cap
	if err != nil {
		return nil
	}

	// SHA-256 content hash — dedup
	hash := sha256.Sum256(data)
	hashHex := fmt.Sprintf("%x", hash[:])

	// Check if already stored
	var existingKey string
	err = w.Pool.QueryRow(ctx,
		`SELECT minio_key FROM product_images WHERE sha256=$1`, hashHex,
	).Scan(&existingKey)

	if err == nil {
		// Already stored — just update cluster image_url
		url := minioURL(w.Cfg, existingKey)
		_, _ = w.Pool.Exec(ctx,
			`UPDATE product_clusters SET image_url=$1 WHERE id=$2 AND (image_url IS NULL OR image_url NOT LIKE $3)`,
			url, job.Args.ClusterID, "http%://"+w.Cfg.MinioEndpoint+"%",
		)
		return nil
	}

	// Determine content type + extension
	contentType := http.DetectContentType(data)
	ext := extFromContentType(contentType, job.Args.SourceURL)
	objectKey := fmt.Sprintf("products/%s/%s%s", job.Args.ClusterID, hashHex[:8], ext)

	// Upload to MinIO
	_, err = w.Minio.PutObject(ctx, w.Cfg.MinioBucket, objectKey,
		bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: contentType},
	)
	if err != nil {
		slog.Warn("minio upload failed", "key", objectKey, "err", err)
		return nil
	}

	publicURL := minioURL(w.Cfg, objectKey)

	// Store in product_images
	_, _ = w.Pool.Exec(ctx, `
		INSERT INTO product_images (cluster_id, sha256, minio_key, source_url)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (sha256) DO NOTHING`,
		job.Args.ClusterID, hashHex, objectKey, job.Args.SourceURL,
	)

	// Update cluster image_url
	_, _ = w.Pool.Exec(ctx,
		`UPDATE product_clusters SET image_url=$1 WHERE id=$2`,
		publicURL, job.Args.ClusterID,
	)

	slog.Debug("image stored", "cluster", job.Args.ClusterID, "key", objectKey)
	return nil
}

func minioURL(cfg *config.Config, key string) string {
	scheme := "http"
	if cfg.MinioUseSSL {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", scheme, cfg.MinioEndpoint, cfg.MinioBucket, key)
}

func extFromContentType(ct, url string) string {
	switch {
	case strings.Contains(ct, "jpeg") || strings.Contains(ct, "jpg"):
		return ".jpg"
	case strings.Contains(ct, "png"):
		return ".png"
	case strings.Contains(ct, "webp"):
		return ".webp"
	case strings.Contains(ct, "gif"):
		return ".gif"
	default:
		// Fall back to URL extension
		e := path.Ext(strings.Split(url, "?")[0])
		if e != "" {
			return e
		}
		return ".jpg"
	}
}
