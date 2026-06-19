package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/dr-toke/api/internal/catalog/scraper"
	"github.com/dr-toke/api/internal/config"
)

type ScrapeArgs struct {
	Source string `json:"source"`
	Type   string `json:"type"` // "full" | "single"
	URL    string `json:"url,omitempty"`
}

func (ScrapeArgs) Kind() string { return "scrape" }

type ScrapeWorker struct {
	river.WorkerDefaults[ScrapeArgs]
	Pool   *pgxpool.Pool
	Cfg    *config.Config
	client *river.Client[pgx.Tx]
}

func (w *ScrapeWorker) SetClient(c *river.Client[pgx.Tx]) { w.client = c }

func (w *ScrapeWorker) Work(ctx context.Context, job *river.Job[ScrapeArgs]) error {
	slog.Info("scrape job started", "source", job.Args.Source, "type", job.Args.Type)

	s, err := scraper.New(job.Args.Source, w.Cfg.ScrapeUserAgent, w.Cfg.ScrapeRateLimitMS)
	if err != nil {
		return fmt.Errorf("scrape job: %w", err)
	}

	var inserted, updated int

	err = s.ScrapeAll(ctx, func(p scraper.RawProduct) error {
		rawDataJSON, err := json.Marshal(p.RawData)
		if err != nil {
			rawDataJSON = []byte("{}")
		}

		tag, err := w.Pool.Exec(ctx, `
			INSERT INTO raw_products
				(source_slug, source_url, source_sku, raw_name, raw_brand, raw_price,
				 raw_description, raw_image_url, raw_category, raw_data)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			ON CONFLICT (source_slug, source_url)
			DO UPDATE SET
				-- raw_name MUST refresh: when it didn't, a row kept one variant's
				-- name while raw_price was overwritten by another's — mixed rows
				-- ("15ml/4500mg" titled, ₹999-for-3ml priced).
				raw_name        = EXCLUDED.raw_name,
				raw_brand       = EXCLUDED.raw_brand,
				raw_category    = EXCLUDED.raw_category,
				raw_price       = EXCLUDED.raw_price,
				raw_description = EXCLUDED.raw_description,
				raw_image_url   = EXCLUDED.raw_image_url,
				raw_data        = EXCLUDED.raw_data,
				scraped_at      = now(),
				-- reset normalisation only if the name changed (product update);
				-- raw_products.raw_name here is the OLD value (Postgres evaluates
				-- the target row pre-update), so the comparison stays valid.
				normalised      = CASE WHEN raw_products.raw_name != EXCLUDED.raw_name
				                       THEN false ELSE raw_products.normalised END,
				compliance_status = CASE WHEN raw_products.raw_name != EXCLUDED.raw_name
				                         THEN 'pending' ELSE raw_products.compliance_status END
		`,
			p.SourceSlug, p.SourceURL, nullStr(p.SourceSKU),
			p.Name, nullStr(p.Brand), nullStr(p.Price),
			nullStr(p.Description), nullStr(p.ImageURL), nullStr(p.Category),
			rawDataJSON,
		)
		if err != nil {
			slog.Warn("scrape: upsert failed", "url", p.SourceURL, "err", err)
			return nil // skip, don't abort the whole scrape
		}

		if tag.RowsAffected() > 0 {
			// Fetch the id of the newly inserted/updated row, enqueue normalise
			var id string
			err := w.Pool.QueryRow(ctx,
				`SELECT id FROM raw_products WHERE source_slug=$1 AND source_url=$2`,
				p.SourceSlug, p.SourceURL,
			).Scan(&id)
			if err == nil {
				if _, err := w.client.Insert(ctx, NormaliseArgs{RawProductID: id}, nil); err != nil {
					slog.Warn("scrape: enqueue normalise failed", "id", id, "err", err)
				}
			}
			inserted++
		} else {
			updated++
		}

		return nil
	})

	slog.Info("scrape job complete",
		"source", job.Args.Source,
		"inserted", inserted,
		"updated", updated,
	)
	return err
}

func nullStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
