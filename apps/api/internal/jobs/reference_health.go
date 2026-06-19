package jobs

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/dr-toke/api/internal/config"
)

// ReferenceHealthArgs drives the self-correction sweep over reference content
// (states, aggregators). It HTTP-checks every external URL we publish and
// recomputes aggregator counts from our own catalogue. Runs periodically and
// on startup, and can be triggered on demand via /admin/reference/recheck.
type ReferenceHealthArgs struct{}

func (ReferenceHealthArgs) Kind() string { return "reference_health" }

type ReferenceHealthWorker struct {
	river.WorkerDefaults[ReferenceHealthArgs]
	Pool   *pgxpool.Pool
	Cfg    *config.Config
	client *river.Client[pgx.Tx]
}

func (w *ReferenceHealthWorker) SetClient(c *river.Client[pgx.Tx]) { w.client = c }

// linkBrokenThreshold is the consecutive-failure count after which a link is
// considered broken and dropped from the public API.
const linkBrokenThreshold = 3

func (w *ReferenceHealthWorker) Work(ctx context.Context, _ *river.Job[ReferenceHealthArgs]) error {
	hc := &http.Client{
		Timeout: 12 * time.Second,
		// Don't follow redirects — a 3xx still means the host is alive, and we
		// want to record "redirect" distinctly from "ok".
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	pause := time.Duration(w.Cfg.ScrapeRateLimitMS) * time.Millisecond

	checked := w.checkStates(ctx, hc, pause)
	checked += w.checkAggregators(ctx, hc, pause)
	w.deriveAggregatorCounts(ctx)

	slog.Info("reference health sweep complete", "links_checked", checked)
	return nil
}

// classify performs a HEAD (falling back to GET) and maps the result to a
// link_status value. ok=2xx, redirect=3xx, anything else / transport error =>
// failed (caller increments the failure counter).
func classifyLink(ctx context.Context, hc *http.Client, url string) (status string, ok bool) {
	probe := func(method string) (int, bool) {
		req, err := http.NewRequestWithContext(ctx, method, url, nil)
		if err != nil {
			return 0, false
		}
		req.Header.Set("User-Agent", "DrToke-LinkCheck/1.0 (+https://drtoke.in/about)")
		resp, err := hc.Do(req)
		if err != nil {
			return 0, false
		}
		_ = resp.Body.Close()
		return resp.StatusCode, true
	}

	code, reached := probe(http.MethodHead)
	// Some servers reject HEAD (405/501) or mishandle it — retry with GET.
	if !reached || code == http.StatusMethodNotAllowed || code == http.StatusNotImplemented || code >= 500 {
		if c2, reached2 := probe(http.MethodGet); reached2 {
			code, reached = c2, true
		}
	}
	switch {
	case !reached:
		return "broken", false
	case code >= 200 && code < 300:
		return "ok", true
	case code >= 300 && code < 400:
		return "redirect", true
	default:
		return "broken", false
	}
}

func (w *ReferenceHealthWorker) checkStates(ctx context.Context, hc *http.Client, pause time.Duration) int {
	rows, err := w.Pool.Query(ctx,
		`SELECT id::text, excise_url FROM states WHERE excise_url IS NOT NULL AND excise_url <> ''`)
	if err != nil {
		slog.Warn("reference health: query states failed", "err", err)
		return 0
	}
	type item struct{ id, url string }
	var items []item
	for rows.Next() {
		var it item
		if rows.Scan(&it.id, &it.url) == nil {
			items = append(items, it)
		}
	}
	rows.Close()

	n := 0
	for _, it := range items {
		status, ok := classifyLink(ctx, hc, it.url)
		w.recordLinkResult(ctx, "states", it.id, status, ok)
		n++
		sleep(ctx, pause)
	}
	return n
}

func (w *ReferenceHealthWorker) checkAggregators(ctx context.Context, hc *http.Client, pause time.Duration) int {
	rows, err := w.Pool.Query(ctx,
		`SELECT id::text, url FROM aggregators WHERE url IS NOT NULL AND url <> ''`)
	if err != nil {
		slog.Warn("reference health: query aggregators failed", "err", err)
		return 0
	}
	type item struct{ id, url string }
	var items []item
	for rows.Next() {
		var it item
		if rows.Scan(&it.id, &it.url) == nil {
			items = append(items, it)
		}
	}
	rows.Close()

	n := 0
	for _, it := range items {
		status, ok := classifyLink(ctx, hc, it.url)
		w.recordLinkResult(ctx, "aggregators", it.id, status, ok)
		n++
		sleep(ctx, pause)
	}
	return n
}

// recordLinkResult updates link_status/checked_at and the consecutive-failure
// counter (reset to 0 on success, incremented on failure). table is a trusted
// constant ("states" | "aggregators"), never user input.
func (w *ReferenceHealthWorker) recordLinkResult(ctx context.Context, table, id, status string, ok bool) {
	var q string
	switch table {
	case "states":
		q = `UPDATE states SET link_status=$2, link_checked_at=now(), updated_at=now(),
		         link_failures = CASE WHEN $3 THEN 0 ELSE link_failures + 1 END
		     WHERE id=$1`
	case "aggregators":
		q = `UPDATE aggregators SET link_status=$2, link_checked_at=now(), updated_at=now(),
		         link_failures = CASE WHEN $3 THEN 0 ELSE link_failures + 1 END
		     WHERE id=$1`
	default:
		return
	}
	if _, err := w.Pool.Exec(ctx, q, id, status, ok); err != nil {
		slog.Warn("reference health: record link result failed", "table", table, "id", id, "err", err)
	}
}

// deriveAggregatorCounts recomputes brand/product counts from our own catalogue
// for aggregators we actually scrape (source_slug set). This keeps the "80+
// brands / 3500+ products" claims honest instead of frozen marketing copy.
func (w *ReferenceHealthWorker) deriveAggregatorCounts(ctx context.Context) {
	_, err := w.Pool.Exec(ctx, `
		UPDATE aggregators a
		SET derived_brand_count = sub.brands,
		    derived_product_count = sub.products,
		    updated_at = now()
		FROM (
			SELECT s.slug,
			       (SELECT count(*) FROM brand_sources bs WHERE bs.source_slug = s.slug)        AS brands,
			       (SELECT count(*) FROM raw_products rp WHERE rp.source_slug = s.slug)          AS products
			FROM scrape_sources s
		) sub
		WHERE a.source_slug = sub.slug`)
	if err != nil {
		slog.Warn("reference health: derive aggregator counts failed", "err", err)
	}
}

func sleep(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}
