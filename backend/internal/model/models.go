package model

import "time"

type Language struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Category string `json:"category"`
}

type DataSource struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	MeasurementType string `json:"measurement_type"`
}

type TrendPoint struct {
	Language string   `json:"language"`
	Slug     string   `json:"slug"`
	Year     int      `json:"year"`
	Value    *float64 `json:"value"`
	Source   string   `json:"source"`
}

type RankingRow struct {
	Language                     string   `json:"language"`
	Slug                         string   `json:"slug"`
	Year                         int      `json:"year"`
	TIOBERank                    *int     `json:"tiobe_rank"`
	RedMonkRank                  *int     `json:"redmonk_rank"`
	GitHubRank                   *int     `json:"github_rank"`
	StackOverflowUsagePercentage *float64 `json:"stack_overflow_usage_percentage"`
}

type JobDemandRow struct {
	Language          string   `json:"language"`
	Slug              string   `json:"slug"`
	Year              int      `json:"year"`
	Region            string   `json:"region"`
	IndustrySector    string   `json:"industry_sector"`
	ExperienceLevel   string   `json:"experience_level"`
	JobPostings       int      `json:"job_postings"`
	SalaryMinUSD      *float64 `json:"salary_min_usd,omitempty"`
	SalaryMaxUSD      *float64 `json:"salary_max_usd,omitempty"`
	DeveloperUsagePct *float64 `json:"developer_usage_percentage,omitempty"`
	Ratio             *float64 `json:"demand_to_usage_ratio,omitempty"`
}

type SummaryCard struct {
	Label   string `json:"label"`
	Value   string `json:"value"`
	Context string `json:"context"`
	Source  string `json:"source,omitempty"`
}

type DashboardData struct {
	Cards              []SummaryCard  `json:"cards"`
	TopLanguages       []TrendPoint   `json:"top_languages"`
	PopularityOverTime []TrendPoint   `json:"popularity_over_time"`
	FastestGrowing     []GrowthMetric `json:"fastest_growing"`
	HighestJobDemand   []JobDemandBar `json:"highest_job_demand"`
	LastUpdatedAt      *time.Time     `json:"last_updated_at,omitempty"`
	DatasetStatus      DatasetStatus  `json:"dataset_status"`
}

type GrowthMetric struct {
	Language   string   `json:"language"`
	Slug       string   `json:"slug"`
	Source     string   `json:"source"`
	FirstYear  int      `json:"first_year"`
	LastYear   int      `json:"last_year"`
	FirstValue *float64 `json:"first_value"`
	LastValue  *float64 `json:"last_value"`
	GrowthRate *float64 `json:"growth_rate"`
}

type JobDemandBar struct {
	Language    string `json:"language"`
	Slug        string `json:"slug"`
	Year        int    `json:"year"`
	JobPostings int    `json:"job_postings"`
}

type ComparisonMetric struct {
	Label         string   `json:"label"`
	FirstValue    *float64 `json:"first_value,omitempty"`
	SecondValue   *float64 `json:"second_value,omitempty"`
	FirstDisplay  string   `json:"first_display"`
	SecondDisplay string   `json:"second_display"`
	LowerIsBetter bool     `json:"lower_is_better"`
}

type ComparisonResult struct {
	First       Language           `json:"first"`
	Second      Language           `json:"second"`
	Metrics     []ComparisonMetric `json:"metrics"`
	TrendSeries []TrendPoint       `json:"trend_series"`
	Summary     string             `json:"summary"`
}

type LanguageDetail struct {
	Language             Language       `json:"language"`
	LatestPopularity     *float64       `json:"latest_popularity,omitempty"`
	LatestPopularityYear *int           `json:"latest_popularity_year,omitempty"`
	PopularitySource     string         `json:"popularity_source,omitempty"`
	TrendSeries          []TrendPoint   `json:"trend_series"`
	RecentRankings       []RankingValue `json:"recent_rankings"`
	LatestJobDemand      *int           `json:"latest_job_demand,omitempty"`
}

type RankingValue struct {
	Source          string   `json:"source"`
	Year            int      `json:"year"`
	Rank            *int     `json:"rank,omitempty"`
	UsagePercentage *float64 `json:"usage_percentage,omitempty"`
}

type DatasetStatus struct {
	Label                     string     `json:"label"`
	IsSample                  bool       `json:"is_sample"`
	HasData                   bool       `json:"has_data"`
	LatestImportAt            *time.Time `json:"latest_import_at,omitempty"`
	LanguageCount             int        `json:"language_count"`
	SourceCount               int        `json:"source_count"`
	PopularityRecordCount     int        `json:"popularity_record_count"`
	RankingRecordCount        int        `json:"ranking_record_count"`
	JobDemandRecordCount      int        `json:"job_demand_record_count"`
	DeveloperUsageRecordCount int        `json:"developer_usage_record_count"`
}
