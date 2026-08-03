package service

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ImportStats struct {
	FileName string `json:"file_name"`
	Imported int    `json:"imported"`
	Updated  int    `json:"updated"`
	Skipped  int    `json:"skipped"`
	Rejected int    `json:"rejected"`
}

type importOutcome string

const (
	outcomeImported importOutcome = "imported"
	outcomeUpdated  importOutcome = "updated"
	outcomeSkipped  importOutcome = "skipped"
)

type Importer struct {
	db *pgxpool.Pool
}

func NewImporter(db *pgxpool.Pool) *Importer {
	return &Importer{db: db}
}

func (i *Importer) ImportAll(ctx context.Context, dataDir string) ([]ImportStats, error) {
	files := []struct {
		name string
		fn   func(context.Context, string) (ImportStats, error)
	}{
		{name: "languages.csv", fn: i.ImportLanguages},
		{name: "popularity.csv", fn: i.ImportPopularity},
		{name: "rankings.csv", fn: i.ImportRankings},
		{name: "job_demand.csv", fn: i.ImportJobDemand},
		{name: "developer_usage.csv", fn: i.ImportDeveloperUsage},
	}

	stats := make([]ImportStats, 0, len(files))
	for _, file := range files {
		path := filepath.Join(dataDir, file.name)
		stat, err := file.fn(ctx, path)
		if err != nil {
			return nil, fmt.Errorf("import %s: %w", file.name, err)
		}
		stats = append(stats, stat)
	}

	if err := i.recordImportRun(ctx, dataDir, stats); err != nil {
		return nil, err
	}

	return stats, nil
}

func (i *Importer) ImportLanguages(ctx context.Context, path string) (ImportStats, error) {
	required := []string{"name", "category"}
	rows, headers, file, err := openCSV(path, required)
	if err != nil {
		return ImportStats{}, err
	}
	defer file.Close()

	headerIndex := indexHeaders(headers)
	stats := ImportStats{FileName: filepath.Base(path)}

	for {
		record, err := rows.Read()
		if errors.Is(err, io.EOF) {
			return stats, nil
		}
		if err != nil {
			return stats, fmt.Errorf("read csv row: %w", err)
		}

		name := normalizeLanguage(record[headerIndex["name"]])
		category := strings.TrimSpace(record[headerIndex["category"]])
		if name == "" || category == "" {
			stats.Rejected++
			continue
		}

		outcome, err := i.upsertLanguage(ctx, name, slugify(name), category)
		if err != nil {
			return stats, err
		}
		applyOutcome(&stats, outcome)
	}
}

func (i *Importer) ImportPopularity(ctx context.Context, path string) (ImportStats, error) {
	required := []string{"language", "year", "source", "value"}
	rows, headers, file, err := openCSV(path, required)
	if err != nil {
		return ImportStats{}, err
	}
	defer file.Close()

	headerIndex := indexHeaders(headers)
	stats := ImportStats{FileName: filepath.Base(path)}

	for {
		record, err := rows.Read()
		if errors.Is(err, io.EOF) {
			return stats, nil
		}
		if err != nil {
			return stats, fmt.Errorf("read csv row: %w", err)
		}

		language := normalizeLanguage(record[headerIndex["language"]])
		year, err := parseYear(record[headerIndex["year"]])
		if err != nil {
			stats.Rejected++
			continue
		}
		source := normalizeSource(record[headerIndex["source"]])
		value, err := parseFloat(record[headerIndex["value"]], false)
		if err != nil {
			stats.Rejected++
			continue
		}

		if err := i.ensureLanguageAndSource(ctx, language, source); err != nil {
			return stats, err
		}

		outcome, err := i.upsertPopularity(ctx, language, source, year, value)
		if err != nil {
			return stats, err
		}
		applyOutcome(&stats, outcome)
	}
}

func (i *Importer) ImportRankings(ctx context.Context, path string) (ImportStats, error) {
	required := []string{"language", "year", "source", "rank", "usage_percentage"}
	rows, headers, file, err := openCSV(path, required)
	if err != nil {
		return ImportStats{}, err
	}
	defer file.Close()

	headerIndex := indexHeaders(headers)
	stats := ImportStats{FileName: filepath.Base(path)}

	for {
		record, err := rows.Read()
		if errors.Is(err, io.EOF) {
			return stats, nil
		}
		if err != nil {
			return stats, fmt.Errorf("read csv row: %w", err)
		}

		language := normalizeLanguage(record[headerIndex["language"]])
		year, err := parseYear(record[headerIndex["year"]])
		if err != nil {
			stats.Rejected++
			continue
		}
		source := normalizeSource(record[headerIndex["source"]])
		rank, err := parseOptionalInt(record[headerIndex["rank"]])
		if err != nil {
			stats.Rejected++
			continue
		}
		usage, err := parseOptionalFloat(record[headerIndex["usage_percentage"]])
		if err != nil {
			stats.Rejected++
			continue
		}
		if rank == nil && usage == nil {
			stats.Rejected++
			continue
		}

		if err := i.ensureLanguageAndSource(ctx, language, source); err != nil {
			return stats, err
		}

		outcome, err := i.upsertRanking(ctx, language, source, year, rank, usage)
		if err != nil {
			return stats, err
		}
		applyOutcome(&stats, outcome)
	}
}

func (i *Importer) ImportJobDemand(ctx context.Context, path string) (ImportStats, error) {
	required := []string{"language", "year", "source", "region", "industry_sector", "experience_level", "job_postings", "salary_min_usd", "salary_max_usd"}
	rows, headers, file, err := openCSV(path, required)
	if err != nil {
		return ImportStats{}, err
	}
	defer file.Close()

	headerIndex := indexHeaders(headers)
	stats := ImportStats{FileName: filepath.Base(path)}

	for {
		record, err := rows.Read()
		if errors.Is(err, io.EOF) {
			return stats, nil
		}
		if err != nil {
			return stats, fmt.Errorf("read csv row: %w", err)
		}

		language := normalizeLanguage(record[headerIndex["language"]])
		year, err := parseYear(record[headerIndex["year"]])
		if err != nil {
			stats.Rejected++
			continue
		}
		source := normalizeSource(record[headerIndex["source"]])
		region := strings.TrimSpace(record[headerIndex["region"]])
		sector := strings.TrimSpace(record[headerIndex["industry_sector"]])
		level := strings.TrimSpace(record[headerIndex["experience_level"]])
		postings, err := parseInt(record[headerIndex["job_postings"]], false)
		if err != nil {
			stats.Rejected++
			continue
		}
		salaryMin, err := parseOptionalFloat(record[headerIndex["salary_min_usd"]])
		if err != nil {
			stats.Rejected++
			continue
		}
		salaryMax, err := parseOptionalFloat(record[headerIndex["salary_max_usd"]])
		if err != nil {
			stats.Rejected++
			continue
		}

		if err := i.ensureLanguageAndSource(ctx, language, source); err != nil {
			return stats, err
		}

		outcome, err := i.upsertJobDemand(ctx, language, source, year, region, sector, level, postings, salaryMin, salaryMax)
		if err != nil {
			return stats, err
		}
		applyOutcome(&stats, outcome)
	}
}

func (i *Importer) ImportDeveloperUsage(ctx context.Context, path string) (ImportStats, error) {
	required := []string{"language", "year", "source", "region", "usage_percentage"}
	rows, headers, file, err := openCSV(path, required)
	if err != nil {
		return ImportStats{}, err
	}
	defer file.Close()

	headerIndex := indexHeaders(headers)
	stats := ImportStats{FileName: filepath.Base(path)}

	for {
		record, err := rows.Read()
		if errors.Is(err, io.EOF) {
			return stats, nil
		}
		if err != nil {
			return stats, fmt.Errorf("read csv row: %w", err)
		}

		language := normalizeLanguage(record[headerIndex["language"]])
		year, err := parseYear(record[headerIndex["year"]])
		if err != nil {
			stats.Rejected++
			continue
		}
		source := normalizeSource(record[headerIndex["source"]])
		region := strings.TrimSpace(record[headerIndex["region"]])
		usage, err := parseFloat(record[headerIndex["usage_percentage"]], false)
		if err != nil {
			stats.Rejected++
			continue
		}

		if err := i.ensureLanguageAndSource(ctx, language, source); err != nil {
			return stats, err
		}

		outcome, err := i.upsertDeveloperUsage(ctx, language, source, year, region, usage)
		if err != nil {
			return stats, err
		}
		applyOutcome(&stats, outcome)
	}
}

func applyOutcome(stats *ImportStats, outcome importOutcome) {
	switch outcome {
	case outcomeImported:
		stats.Imported++
	case outcomeUpdated:
		stats.Updated++
	default:
		stats.Skipped++
	}
}

func openCSV(path string, required []string) (*csv.Reader, []string, *os.File, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("open csv: %w", err)
	}

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	headers, err := reader.Read()
	if err != nil {
		file.Close()
		return nil, nil, nil, fmt.Errorf("read headers: %w", err)
	}

	if err := validateHeaders(headers, required); err != nil {
		file.Close()
		return nil, nil, nil, err
	}

	return reader, normalizeHeaders(headers), file, nil
}

func validateHeaders(headers, required []string) error {
	headerMap := make(map[string]struct{}, len(headers))
	for _, header := range normalizeHeaders(headers) {
		headerMap[header] = struct{}{}
	}

	for _, requirement := range required {
		if _, exists := headerMap[requirement]; !exists {
			return fmt.Errorf("missing required column %q", requirement)
		}
	}

	return nil
}

func normalizeHeaders(headers []string) []string {
	result := make([]string, len(headers))
	for index, header := range headers {
		result[index] = strings.TrimSpace(strings.ToLower(header))
	}
	return result
}

func indexHeaders(headers []string) map[string]int {
	indexes := make(map[string]int, len(headers))
	for index, header := range headers {
		indexes[header] = index
	}
	return indexes
}

func parseYear(value string) (int, error) {
	year, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, err
	}
	if year < 2015 || year > 2024 {
		return 0, fmt.Errorf("year must be between 2015 and 2024")
	}
	return year, nil
}

func parseFloat(value string, optional bool) (float64, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" && optional {
		return 0, nil
	}
	parsed, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, err
	}
	if parsed < 0 {
		return 0, fmt.Errorf("value must be non-negative")
	}
	return parsed, nil
}

func parseOptionalFloat(value string) (*float64, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := parseFloat(trimmed, false)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func parseInt(value string, optional bool) (int, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" && optional {
		return 0, nil
	}
	parsed, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, err
	}
	if parsed < 0 {
		return 0, fmt.Errorf("value must be non-negative")
	}
	return parsed, nil
}

func parseOptionalInt(value string) (*int, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := parseInt(trimmed, false)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func normalizeLanguage(value string) string {
	value = strings.TrimSpace(value)
	replacements := map[string]string{
		"golang": "Go",
		"c/c++":  "C++",
		"js":     "JavaScript",
		"ts":     "TypeScript",
	}
	if normalized, ok := replacements[strings.ToLower(value)]; ok {
		return normalized
	}
	return value
}

func normalizeSource(value string) string {
	value = strings.TrimSpace(value)
	replacements := map[string]string{
		"stackoverflow":    "Stack Overflow",
		"stack overflow":   "Stack Overflow",
		"tiobe index":      "TIOBE",
		"github octoverse": "GitHub",
		"job postings":     "Job Postings",
	}
	if normalized, ok := replacements[strings.ToLower(value)]; ok {
		return normalized
	}
	return value
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	lastDash := false
	for _, r := range value {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			builder.WriteRune(r)
			lastDash = false
		case r == '+' || r == '#':
			builder.WriteString(strings.NewReplacer("+", "plus", "#", "sharp").Replace(string(r)))
			lastDash = false
		default:
			if !lastDash {
				builder.WriteRune('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(builder.String(), "-")
}

func sourceMetadata(source string) (string, string) {
	switch source {
	case "TIOBE":
		return "Search-interest based popularity index for programming languages.", "popularity_index"
	case "RedMonk":
		return "Combined language ranking based on GitHub and Stack Overflow signals.", "composite_ranking"
	case "GitHub":
		return "Repository and activity-based measure of developer usage.", "repository_activity"
	case "Stack Overflow":
		return "Developer survey data reflecting self-reported language usage.", "developer_survey"
	case "Job Postings":
		return "Aggregated employer demand from job-posting datasets.", "employer_demand"
	default:
		return "Imported dataset source.", "other"
	}
}

func (i *Importer) ensureLanguageAndSource(ctx context.Context, language, source string) error {
	if _, err := i.upsertLanguage(ctx, language, slugify(language), defaultCategory(language)); err != nil {
		return err
	}
	description, measurementType := sourceMetadata(source)
	if _, err := i.upsertSource(ctx, source, description, measurementType); err != nil {
		return err
	}
	return nil
}

func defaultCategory(language string) string {
	switch language {
	case "Python", "Java", "Go", "Ruby":
		return "General Purpose"
	case "JavaScript", "TypeScript", "PHP":
		return "Web"
	case "C", "C++", "Rust":
		return "Systems"
	case "Kotlin", "Swift":
		return "Mobile"
	case "R":
		return "Data and Statistics"
	default:
		return "General Purpose"
	}
}

func (i *Importer) upsertLanguage(ctx context.Context, name, slug, category string) (importOutcome, error) {
	var existingName, existingCategory string
	err := i.db.QueryRow(ctx, `
		SELECT name, category
		FROM languages
		WHERE slug = $1
	`, slug).Scan(&existingName, &existingCategory)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		_, err = i.db.Exec(ctx, `
			INSERT INTO languages (name, slug, category)
			VALUES ($1, $2, $3)
			ON CONFLICT (slug) DO UPDATE
			SET name = EXCLUDED.name,
			    category = EXCLUDED.category
		`, name, slug, category)
		if err != nil {
			return outcomeSkipped, fmt.Errorf("upsert language: %w", err)
		}
		return outcomeImported, nil
	case err != nil:
		return outcomeSkipped, fmt.Errorf("load existing language: %w", err)
	case existingName == name && existingCategory == category:
		return outcomeSkipped, nil
	}

	_, err = i.db.Exec(ctx, `
		INSERT INTO languages (name, slug, category)
		VALUES ($1, $2, $3)
		ON CONFLICT (slug) DO UPDATE
		SET name = EXCLUDED.name,
		    category = EXCLUDED.category
	`, name, slug, category)
	if err != nil {
		return outcomeSkipped, fmt.Errorf("upsert language: %w", err)
	}
	return outcomeUpdated, nil
}

func (i *Importer) upsertSource(ctx context.Context, name, description, measurementType string) (importOutcome, error) {
	var existingDescription, existingMeasurementType string
	err := i.db.QueryRow(ctx, `
		SELECT description, measurement_type
		FROM data_sources
		WHERE name = $1
	`, name).Scan(&existingDescription, &existingMeasurementType)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		_, err = i.db.Exec(ctx, `
			INSERT INTO data_sources (name, description, measurement_type)
			VALUES ($1, $2, $3)
			ON CONFLICT (name) DO UPDATE
			SET description = EXCLUDED.description,
			    measurement_type = EXCLUDED.measurement_type
		`, name, description, measurementType)
		if err != nil {
			return outcomeSkipped, fmt.Errorf("upsert source: %w", err)
		}
		return outcomeImported, nil
	case err != nil:
		return outcomeSkipped, fmt.Errorf("load existing source: %w", err)
	case existingDescription == description && existingMeasurementType == measurementType:
		return outcomeSkipped, nil
	}

	_, err = i.db.Exec(ctx, `
		INSERT INTO data_sources (name, description, measurement_type)
		VALUES ($1, $2, $3)
		ON CONFLICT (name) DO UPDATE
		SET description = EXCLUDED.description,
		    measurement_type = EXCLUDED.measurement_type
	`, name, description, measurementType)
	if err != nil {
		return outcomeSkipped, fmt.Errorf("upsert source: %w", err)
	}
	return outcomeUpdated, nil
}

func (i *Importer) upsertPopularity(ctx context.Context, language, source string, year int, value float64) (importOutcome, error) {
	var existingValue float64
	err := i.db.QueryRow(ctx, `
		SELECT pr.value
		FROM popularity_records pr
		JOIN languages l ON l.id = pr.language_id
		JOIN data_sources ds ON ds.id = pr.source_id
		WHERE l.slug = $1 AND ds.name = $2 AND pr.year = $3
	`, slugify(language), source, year).Scan(&existingValue)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		_, err = i.db.Exec(ctx, `
			INSERT INTO popularity_records (language_id, source_id, year, value)
			VALUES (
				(SELECT id FROM languages WHERE slug = $1),
				(SELECT id FROM data_sources WHERE name = $2),
				$3,
				$4
			)
			ON CONFLICT (language_id, source_id, year) DO UPDATE
			SET value = EXCLUDED.value
		`, slugify(language), source, year, value)
		if err != nil {
			return outcomeSkipped, fmt.Errorf("upsert popularity: %w", err)
		}
		return outcomeImported, nil
	case err != nil:
		return outcomeSkipped, fmt.Errorf("load existing popularity: %w", err)
	case existingValue == value:
		return outcomeSkipped, nil
	}

	_, err = i.db.Exec(ctx, `
		INSERT INTO popularity_records (language_id, source_id, year, value)
		VALUES (
			(SELECT id FROM languages WHERE slug = $1),
			(SELECT id FROM data_sources WHERE name = $2),
			$3,
			$4
		)
		ON CONFLICT (language_id, source_id, year) DO UPDATE
		SET value = EXCLUDED.value
	`, slugify(language), source, year, value)
	if err != nil {
		return outcomeSkipped, fmt.Errorf("upsert popularity: %w", err)
	}
	return outcomeUpdated, nil
}

func (i *Importer) upsertRanking(ctx context.Context, language, source string, year int, rank *int, usage *float64) (importOutcome, error) {
	var existingRank *int
	var existingUsage *float64
	err := i.db.QueryRow(ctx, `
		SELECT rr.rank, rr.usage_percentage
		FROM ranking_records rr
		JOIN languages l ON l.id = rr.language_id
		JOIN data_sources ds ON ds.id = rr.source_id
		WHERE l.slug = $1 AND ds.name = $2 AND rr.year = $3
	`, slugify(language), source, year).Scan(&existingRank, &existingUsage)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		_, err = i.db.Exec(ctx, `
			INSERT INTO ranking_records (language_id, source_id, year, rank, usage_percentage)
			VALUES (
				(SELECT id FROM languages WHERE slug = $1),
				(SELECT id FROM data_sources WHERE name = $2),
				$3,
				$4,
				$5
			)
			ON CONFLICT (language_id, source_id, year) DO UPDATE
			SET rank = EXCLUDED.rank,
			    usage_percentage = EXCLUDED.usage_percentage
		`, slugify(language), source, year, rank, usage)
		if err != nil {
			return outcomeSkipped, fmt.Errorf("upsert ranking: %w", err)
		}
		return outcomeImported, nil
	case err != nil:
		return outcomeSkipped, fmt.Errorf("load existing ranking: %w", err)
	case optionalIntsEqual(existingRank, rank) && optionalFloatsEqual(existingUsage, usage):
		return outcomeSkipped, nil
	}

	_, err = i.db.Exec(ctx, `
		INSERT INTO ranking_records (language_id, source_id, year, rank, usage_percentage)
		VALUES (
			(SELECT id FROM languages WHERE slug = $1),
			(SELECT id FROM data_sources WHERE name = $2),
			$3,
			$4,
			$5
		)
		ON CONFLICT (language_id, source_id, year) DO UPDATE
		SET rank = EXCLUDED.rank,
		    usage_percentage = EXCLUDED.usage_percentage
	`, slugify(language), source, year, rank, usage)
	if err != nil {
		return outcomeSkipped, fmt.Errorf("upsert ranking: %w", err)
	}
	return outcomeUpdated, nil
}

func (i *Importer) upsertJobDemand(ctx context.Context, language, source string, year int, region, sector, level string, postings int, salaryMin, salaryMax *float64) (importOutcome, error) {
	var existingPostings int
	var existingSalaryMin, existingSalaryMax *float64
	err := i.db.QueryRow(ctx, `
		SELECT jdr.job_postings, jdr.salary_min_usd, jdr.salary_max_usd
		FROM job_demand_records jdr
		JOIN languages l ON l.id = jdr.language_id
		JOIN data_sources ds ON ds.id = jdr.source_id
		WHERE l.slug = $1
		  AND ds.name = $2
		  AND jdr.year = $3
		  AND jdr.region = $4
		  AND jdr.industry_sector = $5
		  AND jdr.experience_level = $6
	`, slugify(language), source, year, region, sector, level).Scan(&existingPostings, &existingSalaryMin, &existingSalaryMax)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		_, err = i.db.Exec(ctx, `
			INSERT INTO job_demand_records (
				language_id, source_id, year, region, industry_sector, experience_level, job_postings, salary_min_usd, salary_max_usd
			)
			VALUES (
				(SELECT id FROM languages WHERE slug = $1),
				(SELECT id FROM data_sources WHERE name = $2),
				$3, $4, $5, $6, $7, $8, $9
			)
			ON CONFLICT (language_id, source_id, year, region, industry_sector, experience_level) DO UPDATE
			SET job_postings = EXCLUDED.job_postings,
			    salary_min_usd = EXCLUDED.salary_min_usd,
			    salary_max_usd = EXCLUDED.salary_max_usd
		`, slugify(language), source, year, region, sector, level, postings, salaryMin, salaryMax)
		if err != nil {
			return outcomeSkipped, fmt.Errorf("upsert job demand: %w", err)
		}
		return outcomeImported, nil
	case err != nil:
		return outcomeSkipped, fmt.Errorf("load existing job demand: %w", err)
	case existingPostings == postings &&
		optionalFloatsEqual(existingSalaryMin, salaryMin) &&
		optionalFloatsEqual(existingSalaryMax, salaryMax):
		return outcomeSkipped, nil
	}

	_, err = i.db.Exec(ctx, `
		INSERT INTO job_demand_records (
			language_id, source_id, year, region, industry_sector, experience_level, job_postings, salary_min_usd, salary_max_usd
		)
		VALUES (
			(SELECT id FROM languages WHERE slug = $1),
			(SELECT id FROM data_sources WHERE name = $2),
			$3, $4, $5, $6, $7, $8, $9
		)
		ON CONFLICT (language_id, source_id, year, region, industry_sector, experience_level) DO UPDATE
		SET job_postings = EXCLUDED.job_postings,
		    salary_min_usd = EXCLUDED.salary_min_usd,
		    salary_max_usd = EXCLUDED.salary_max_usd
	`, slugify(language), source, year, region, sector, level, postings, salaryMin, salaryMax)
	if err != nil {
		return outcomeSkipped, fmt.Errorf("upsert job demand: %w", err)
	}
	return outcomeUpdated, nil
}

func (i *Importer) upsertDeveloperUsage(ctx context.Context, language, source string, year int, region string, usage float64) (importOutcome, error) {
	var existingUsage float64
	err := i.db.QueryRow(ctx, `
		SELECT dur.usage_percentage
		FROM developer_usage_records dur
		JOIN languages l ON l.id = dur.language_id
		JOIN data_sources ds ON ds.id = dur.source_id
		WHERE l.slug = $1 AND ds.name = $2 AND dur.year = $3 AND dur.region = $4
	`, slugify(language), source, year, region).Scan(&existingUsage)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		_, err = i.db.Exec(ctx, `
			INSERT INTO developer_usage_records (language_id, source_id, year, region, usage_percentage)
			VALUES (
				(SELECT id FROM languages WHERE slug = $1),
				(SELECT id FROM data_sources WHERE name = $2),
				$3, $4, $5
			)
			ON CONFLICT (language_id, source_id, year, region) DO UPDATE
			SET usage_percentage = EXCLUDED.usage_percentage
		`, slugify(language), source, year, region, usage)
		if err != nil {
			return outcomeSkipped, fmt.Errorf("upsert developer usage: %w", err)
		}
		return outcomeImported, nil
	case err != nil:
		return outcomeSkipped, fmt.Errorf("load existing developer usage: %w", err)
	case existingUsage == usage:
		return outcomeSkipped, nil
	}

	_, err = i.db.Exec(ctx, `
		INSERT INTO developer_usage_records (language_id, source_id, year, region, usage_percentage)
		VALUES (
			(SELECT id FROM languages WHERE slug = $1),
			(SELECT id FROM data_sources WHERE name = $2),
			$3, $4, $5
		)
		ON CONFLICT (language_id, source_id, year, region) DO UPDATE
		SET usage_percentage = EXCLUDED.usage_percentage
	`, slugify(language), source, year, region, usage)
	if err != nil {
		return outcomeSkipped, fmt.Errorf("upsert developer usage: %w", err)
	}
	return outcomeUpdated, nil
}

func (i *Importer) recordImportRun(ctx context.Context, dataDir string, stats []ImportStats) error {
	label, isSample := datasetStatusForDir(dataDir)

	var totalImported, totalUpdated, totalSkipped, totalRejected int
	for _, stat := range stats {
		totalImported += stat.Imported
		totalUpdated += stat.Updated
		totalSkipped += stat.Skipped
		totalRejected += stat.Rejected
	}

	_, err := i.db.Exec(ctx, `
		INSERT INTO import_runs (
			data_dir,
			dataset_label,
			is_sample,
			total_imported,
			total_updated,
			total_skipped,
			total_rejected
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, dataDir, label, isSample, totalImported, totalUpdated, totalSkipped, totalRejected)
	if err != nil {
		return fmt.Errorf("record import run: %w", err)
	}

	return nil
}

func datasetStatusForDir(dataDir string) (string, bool) {
	cleaned := filepath.Clean(dataDir)
	switch filepath.Base(cleaned) {
	case "data":
		return "Imported public dataset", false
	default:
		return "Imported dataset", false
	}
}

func optionalIntsEqual(left, right *int) bool {
	switch {
	case left == nil && right == nil:
		return true
	case left == nil || right == nil:
		return false
	default:
		return *left == *right
	}
}

func optionalFloatsEqual(left, right *float64) bool {
	switch {
	case left == nil && right == nil:
		return true
	case left == nil || right == nil:
		return false
	default:
		return *left == *right
	}
}

func IsNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
