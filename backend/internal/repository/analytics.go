package repository

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"programming-language-trends/backend/internal/model"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListLanguages(ctx context.Context) ([]model.Language, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, slug, category
		FROM languages
		ORDER BY name
	`)
	if err != nil {
		return nil, fmt.Errorf("list languages: %w", err)
	}
	defer rows.Close()

	var languages []model.Language
	for rows.Next() {
		var language model.Language
		if err := rows.Scan(&language.ID, &language.Name, &language.Slug, &language.Category); err != nil {
			return nil, fmt.Errorf("scan language: %w", err)
		}
		languages = append(languages, language)
	}

	return languages, rows.Err()
}

func (r *Repository) GetLanguageBySlug(ctx context.Context, slug string) (model.Language, error) {
	var language model.Language
	if err := r.db.QueryRow(ctx, `
		SELECT id, name, slug, category
		FROM languages
		WHERE slug = $1
	`, slug).Scan(&language.ID, &language.Name, &language.Slug, &language.Category); err != nil {
		return model.Language{}, fmt.Errorf("get language by slug: %w", err)
	}

	return language, nil
}

func (r *Repository) ListSources(ctx context.Context) ([]model.DataSource, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, description, measurement_type
		FROM data_sources
		ORDER BY name
	`)
	if err != nil {
		return nil, fmt.Errorf("list data sources: %w", err)
	}
	defer rows.Close()

	var sources []model.DataSource
	for rows.Next() {
		var source model.DataSource
		if err := rows.Scan(&source.ID, &source.Name, &source.Description, &source.MeasurementType); err != nil {
			return nil, fmt.Errorf("scan data source: %w", err)
		}
		sources = append(sources, source)
	}

	return sources, rows.Err()
}

func (r *Repository) CurrentDatasetStatus(ctx context.Context) (model.DatasetStatus, *time.Time, error) {
	status := model.DatasetStatus{
		Label: "Imported dataset",
	}

	err := r.db.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM languages),
			(SELECT COUNT(*) FROM data_sources),
			(SELECT COUNT(*) FROM popularity_records),
			(SELECT COUNT(*) FROM ranking_records),
			(SELECT COUNT(*) FROM job_demand_records),
			(SELECT COUNT(*) FROM developer_usage_records)
	`).Scan(
		&status.LanguageCount,
		&status.SourceCount,
		&status.PopularityRecordCount,
		&status.RankingRecordCount,
		&status.JobDemandRecordCount,
		&status.DeveloperUsageRecordCount,
	)
	if err != nil {
		return model.DatasetStatus{}, nil, fmt.Errorf("dataset record counts: %w", err)
	}

	status.HasData = status.PopularityRecordCount > 0 ||
		status.RankingRecordCount > 0 ||
		status.JobDemandRecordCount > 0 ||
		status.DeveloperUsageRecordCount > 0

	var latestImportAt *time.Time
	var label *string
	var isSample *bool
	err = r.db.QueryRow(ctx, `
		SELECT dataset_label, is_sample, imported_at
		FROM import_runs
		ORDER BY imported_at DESC
		LIMIT 1
	`).Scan(&label, &isSample, &latestImportAt)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			if !status.HasData {
				status.Label = "No data imported"
			}
			return status, nil, nil
		}
		return model.DatasetStatus{}, nil, fmt.Errorf("latest import run: %w", err)
	}

	if label != nil && strings.TrimSpace(*label) != "" {
		status.Label = *label
	}
	if isSample != nil {
		status.IsSample = *isSample
	}
	status.LatestImportAt = latestImportAt

	return status, latestImportAt, nil
}

func (r *Repository) CountLanguages(ctx context.Context) (int, error) {
	var count int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM languages`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count languages: %w", err)
	}
	return count, nil
}

func (r *Repository) CountSources(ctx context.Context) (int, error) {
	var count int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM data_sources`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count sources: %w", err)
	}
	return count, nil
}

func (r *Repository) YearBounds(ctx context.Context) (int, int, error) {
	var minYear, maxYear int
	if err := r.db.QueryRow(ctx, `
		SELECT COALESCE(MIN(year), 2015), COALESCE(MAX(year), 2024)
		FROM (
			SELECT year FROM popularity_records
			UNION ALL
			SELECT year FROM ranking_records
			UNION ALL
			SELECT year FROM job_demand_records
			UNION ALL
			SELECT year FROM developer_usage_records
		) AS years
	`).Scan(&minYear, &maxYear); err != nil {
		return 0, 0, fmt.Errorf("year bounds: %w", err)
	}

	return minYear, maxYear, nil
}

func (r *Repository) LatestPopularityYear(ctx context.Context, source string) (int, error) {
	var year int
	if err := r.db.QueryRow(ctx, `
		SELECT COALESCE(MAX(pr.year), 2024)
		FROM popularity_records pr
		JOIN data_sources ds ON ds.id = pr.source_id
		WHERE ds.name = $1
	`, source).Scan(&year); err != nil {
		return 0, fmt.Errorf("latest popularity year: %w", err)
	}
	return year, nil
}

func (r *Repository) TopLanguagesByPopularity(ctx context.Context, source string, year, limit int) ([]model.TrendPoint, error) {
	rows, err := r.db.Query(ctx, `
		SELECT l.name, l.slug, pr.year, pr.value, ds.name
		FROM popularity_records pr
		JOIN languages l ON l.id = pr.language_id
		JOIN data_sources ds ON ds.id = pr.source_id
		WHERE ds.name = $1 AND pr.year = $2
		ORDER BY pr.value DESC, l.name ASC
		LIMIT $3
	`, source, year, limit)
	if err != nil {
		return nil, fmt.Errorf("top languages by popularity: %w", err)
	}
	defer rows.Close()

	return scanTrendPoints(rows)
}

func (r *Repository) PopularitySeries(ctx context.Context, source string, limit int) ([]model.TrendPoint, error) {
	rows, err := r.db.Query(ctx, `
		WITH ranked AS (
			SELECT pr.language_id
			FROM popularity_records pr
			JOIN data_sources ds ON ds.id = pr.source_id
			WHERE ds.name = $1
			GROUP BY pr.language_id
			ORDER BY AVG(pr.value) DESC
			LIMIT $2
		)
		SELECT l.name, l.slug, pr.year, pr.value, ds.name
		FROM popularity_records pr
		JOIN ranked rnk ON rnk.language_id = pr.language_id
		JOIN languages l ON l.id = pr.language_id
		JOIN data_sources ds ON ds.id = pr.source_id
		WHERE ds.name = $1
		ORDER BY l.name, pr.year
	`, source, limit)
	if err != nil {
		return nil, fmt.Errorf("popularity series: %w", err)
	}
	defer rows.Close()

	return scanTrendPoints(rows)
}

func (r *Repository) TrendSeries(ctx context.Context, slugs []string, source string, startYear, endYear int) ([]model.TrendPoint, error) {
	rows, err := r.db.Query(ctx, `
		SELECT l.name, l.slug, pr.year, pr.value, ds.name
		FROM popularity_records pr
		JOIN languages l ON l.id = pr.language_id
		JOIN data_sources ds ON ds.id = pr.source_id
		WHERE l.slug = ANY($1)
		  AND ds.name = $2
		  AND pr.year BETWEEN $3 AND $4
		ORDER BY l.name, pr.year
	`, slugs, source, startYear, endYear)
	if err != nil {
		return nil, fmt.Errorf("trend series: %w", err)
	}
	defer rows.Close()

	return scanTrendPoints(rows)
}

func (r *Repository) GrowthCandidates(ctx context.Context, source string, startYear, endYear int) ([]model.TrendPoint, error) {
	rows, err := r.db.Query(ctx, `
		SELECT l.name, l.slug, pr.year, pr.value, ds.name
		FROM popularity_records pr
		JOIN languages l ON l.id = pr.language_id
		JOIN data_sources ds ON ds.id = pr.source_id
		WHERE ds.name = $1
		  AND pr.year BETWEEN $2 AND $3
		ORDER BY l.name, pr.year
	`, source, startYear, endYear)
	if err != nil {
		return nil, fmt.Errorf("growth candidates: %w", err)
	}
	defer rows.Close()

	return scanTrendPoints(rows)
}

func (r *Repository) LatestJobDemandYear(ctx context.Context) (int, error) {
	var year int
	if err := r.db.QueryRow(ctx, `SELECT COALESCE(MAX(year), 2024) FROM job_demand_records`).Scan(&year); err != nil {
		return 0, fmt.Errorf("latest job demand year: %w", err)
	}
	return year, nil
}

func (r *Repository) TopJobDemand(ctx context.Context, year int, region string, limit int) ([]model.JobDemandBar, error) {
	rows, err := r.db.Query(ctx, `
		SELECT l.name, l.slug, jdr.year, SUM(jdr.job_postings) AS total_postings
		FROM job_demand_records jdr
		JOIN languages l ON l.id = jdr.language_id
		WHERE jdr.year = $1
		  AND ($2 = '' OR jdr.region = $2)
		GROUP BY l.name, l.slug, jdr.year
		ORDER BY total_postings DESC, l.name ASC
		LIMIT $3
	`, year, region, limit)
	if err != nil {
		return nil, fmt.Errorf("top job demand: %w", err)
	}
	defer rows.Close()

	var results []model.JobDemandBar
	for rows.Next() {
		var row model.JobDemandBar
		if err := rows.Scan(&row.Language, &row.Slug, &row.Year, &row.JobPostings); err != nil {
			return nil, fmt.Errorf("scan top job demand: %w", err)
		}
		results = append(results, row)
	}

	return results, rows.Err()
}

func (r *Repository) Rankings(ctx context.Context, year *int, source, search string) ([]model.RankingRow, error) {
	query := `
		SELECT
			l.name,
			l.slug,
			rr.year,
			MAX(CASE WHEN ds.name = 'TIOBE' THEN rr.rank END) AS tiobe_rank,
			MAX(CASE WHEN ds.name = 'RedMonk' THEN rr.rank END) AS redmonk_rank,
			MAX(CASE WHEN ds.name = 'GitHub' THEN rr.rank END) AS github_rank,
			MAX(CASE WHEN ds.name = 'Stack Overflow' THEN rr.usage_percentage END) AS stack_overflow_usage_percentage
		FROM ranking_records rr
		JOIN languages l ON l.id = rr.language_id
		JOIN data_sources ds ON ds.id = rr.source_id
		WHERE ($1::int IS NULL OR rr.year = $1)
		  AND ($2 = '' OR l.name ILIKE '%' || $2 || '%' OR l.slug ILIKE '%' || $2 || '%')
		GROUP BY l.name, l.slug, rr.year
		ORDER BY rr.year DESC, l.name ASC
	`

	rows, err := r.db.Query(ctx, query, year, search)
	if err != nil {
		return nil, fmt.Errorf("rankings query: %w", err)
	}
	defer rows.Close()

	var results []model.RankingRow
	for rows.Next() {
		var row model.RankingRow
		if err := rows.Scan(&row.Language, &row.Slug, &row.Year, &row.TIOBERank, &row.RedMonkRank, &row.GitHubRank, &row.StackOverflowUsagePercentage); err != nil {
			return nil, fmt.Errorf("scan ranking row: %w", err)
		}
		results = append(results, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if source == "" {
		return results, nil
	}

	filtered := results[:0]
	for _, row := range results {
		switch source {
		case "TIOBE":
			if row.TIOBERank != nil {
				filtered = append(filtered, row)
			}
		case "RedMonk":
			if row.RedMonkRank != nil {
				filtered = append(filtered, row)
			}
		case "GitHub":
			if row.GitHubRank != nil {
				filtered = append(filtered, row)
			}
		case "Stack Overflow":
			if row.StackOverflowUsagePercentage != nil {
				filtered = append(filtered, row)
			}
		}
	}

	return filtered, nil
}

func (r *Repository) JobDemandRows(ctx context.Context, year *int, region string) ([]model.JobDemandRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			l.name,
			l.slug,
			jdr.year,
			jdr.region,
			jdr.industry_sector,
			jdr.experience_level,
			jdr.job_postings,
			jdr.salary_min_usd,
			jdr.salary_max_usd,
			dur.usage_percentage
		FROM job_demand_records jdr
		JOIN languages l ON l.id = jdr.language_id
		LEFT JOIN data_sources ds_usage ON ds_usage.name = 'Stack Overflow'
		LEFT JOIN developer_usage_records dur
			ON dur.language_id = jdr.language_id
			AND dur.year = jdr.year
			AND dur.region = 'Global'
			AND dur.source_id = ds_usage.id
		WHERE ($1::int IS NULL OR jdr.year = $1)
		  AND ($2 = '' OR jdr.region = $2)
		ORDER BY jdr.year DESC, jdr.job_postings DESC, l.name ASC
	`, year, region)
	if err != nil {
		return nil, fmt.Errorf("job demand rows: %w", err)
	}
	defer rows.Close()

	var results []model.JobDemandRow
	for rows.Next() {
		var row model.JobDemandRow
		if err := rows.Scan(
			&row.Language,
			&row.Slug,
			&row.Year,
			&row.Region,
			&row.IndustrySector,
			&row.ExperienceLevel,
			&row.JobPostings,
			&row.SalaryMinUSD,
			&row.SalaryMaxUSD,
			&row.DeveloperUsagePct,
		); err != nil {
			return nil, fmt.Errorf("scan job demand row: %w", err)
		}
		results = append(results, row)
	}

	return results, rows.Err()
}

func (r *Repository) LatestPopularityValue(ctx context.Context, slug, source string) (*float64, *int, error) {
	var value *float64
	var year *int
	if err := r.db.QueryRow(ctx, `
		SELECT pr.value, pr.year
		FROM popularity_records pr
		JOIN languages l ON l.id = pr.language_id
		JOIN data_sources ds ON ds.id = pr.source_id
		WHERE l.slug = $1 AND ds.name = $2
		ORDER BY pr.year DESC
		LIMIT 1
	`, slug, source).Scan(&value, &year); err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return nil, nil, nil
		}
		return nil, nil, fmt.Errorf("latest popularity value: %w", err)
	}
	return value, year, nil
}

func (r *Repository) RecentRankingsForLanguage(ctx context.Context, slug string) ([]model.RankingValue, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ds.name, rr.year, rr.rank, rr.usage_percentage
		FROM ranking_records rr
		JOIN languages l ON l.id = rr.language_id
		JOIN data_sources ds ON ds.id = rr.source_id
		WHERE l.slug = $1
		ORDER BY rr.year DESC, ds.name ASC
	`, slug)
	if err != nil {
		return nil, fmt.Errorf("recent rankings for language: %w", err)
	}
	defer rows.Close()

	var values []model.RankingValue
	for rows.Next() {
		var value model.RankingValue
		if err := rows.Scan(&value.Source, &value.Year, &value.Rank, &value.UsagePercentage); err != nil {
			return nil, fmt.Errorf("scan ranking value: %w", err)
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

func (r *Repository) LatestJobDemandForLanguage(ctx context.Context, slug string) (*int, error) {
	var jobPostings *int
	if err := r.db.QueryRow(ctx, `
		SELECT jdr.job_postings
		FROM job_demand_records jdr
		JOIN languages l ON l.id = jdr.language_id
		WHERE l.slug = $1
		ORDER BY jdr.year DESC
		LIMIT 1
	`, slug).Scan(&jobPostings); err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return nil, nil
		}
		return nil, fmt.Errorf("latest job demand for language: %w", err)
	}
	return jobPostings, nil
}

func (r *Repository) LatestRankingBySource(ctx context.Context, slug, source string, endYear int) (*int, *float64, error) {
	var rank *int
	var usage *float64
	if err := r.db.QueryRow(ctx, `
		SELECT rr.rank, rr.usage_percentage
		FROM ranking_records rr
		JOIN languages l ON l.id = rr.language_id
		JOIN data_sources ds ON ds.id = rr.source_id
		WHERE l.slug = $1
		  AND ds.name = $2
		  AND rr.year <= $3
		ORDER BY rr.year DESC
		LIMIT 1
	`, slug, source, endYear).Scan(&rank, &usage); err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return nil, nil, nil
		}
		return nil, nil, fmt.Errorf("latest ranking by source: %w", err)
	}
	return rank, usage, nil
}

func (r *Repository) LatestJobDemandMetric(ctx context.Context, slug string, endYear int) (*int, error) {
	var jobPostings *int
	if err := r.db.QueryRow(ctx, `
		SELECT SUM(jdr.job_postings)::int
		FROM job_demand_records jdr
		JOIN languages l ON l.id = jdr.language_id
		WHERE l.slug = $1 AND jdr.year <= $2
		GROUP BY jdr.year
		ORDER BY jdr.year DESC
		LIMIT 1
	`, slug, endYear).Scan(&jobPostings); err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return nil, nil
		}
		return nil, fmt.Errorf("latest job demand metric: %w", err)
	}
	return jobPostings, nil
}

func SortRankings(rows []model.RankingRow, sortKey, order string) {
	slices.SortFunc(rows, func(a, b model.RankingRow) int {
		direction := 1
		if strings.EqualFold(order, "desc") {
			direction = -1
		}

		switch sortKey {
		case "language":
			return direction * strings.Compare(a.Language, b.Language)
		case "year":
			if a.Year == b.Year {
				return strings.Compare(a.Language, b.Language)
			}
			if a.Year < b.Year {
				return -direction
			}
			return direction
		case "tiobe_rank":
			return compareOptionalInt(a.TIOBERank, b.TIOBERank, direction)
		case "redmonk_rank":
			return compareOptionalInt(a.RedMonkRank, b.RedMonkRank, direction)
		case "github_rank":
			return compareOptionalInt(a.GitHubRank, b.GitHubRank, direction)
		case "stack_overflow_usage_percentage":
			return compareOptionalFloat(a.StackOverflowUsagePercentage, b.StackOverflowUsagePercentage, direction)
		default:
			return direction * strings.Compare(a.Language, b.Language)
		}
	})
}

func scanTrendPoints(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) ([]model.TrendPoint, error) {
	var points []model.TrendPoint
	for rows.Next() {
		var point model.TrendPoint
		if err := rows.Scan(&point.Language, &point.Slug, &point.Year, &point.Value, &point.Source); err != nil {
			return nil, fmt.Errorf("scan trend point: %w", err)
		}
		points = append(points, point)
	}
	return points, rows.Err()
}

func compareOptionalInt(a, b *int, direction int) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	case *a == *b:
		return 0
	case *a < *b:
		return -direction
	default:
		return direction
	}
}

func compareOptionalFloat(a, b *float64, direction int) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	case *a == *b:
		return 0
	case *a < *b:
		return -direction
	default:
		return direction
	}
}
