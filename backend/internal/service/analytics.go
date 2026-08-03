package service

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	"github.com/jackc/pgx/v5"

	"programming-language-trends/backend/internal/model"
	"programming-language-trends/backend/internal/repository"
)

type AnalyticsService struct {
	repo *repository.Repository
}

func NewAnalyticsService(repo *repository.Repository) *AnalyticsService {
	return &AnalyticsService{repo: repo}
}

func (s *AnalyticsService) Dashboard(ctx context.Context, source string) (model.DashboardData, error) {
	latestYear, err := s.repo.LatestPopularityYear(ctx, source)
	if err != nil {
		return model.DashboardData{}, err
	}

	topLanguages, err := s.repo.TopLanguagesByPopularity(ctx, source, latestYear, 8)
	if err != nil {
		return model.DashboardData{}, err
	}

	popularityOverTime, err := s.repo.PopularitySeries(ctx, source, 5)
	if err != nil {
		return model.DashboardData{}, err
	}

	growthCandidates, err := s.repo.GrowthCandidates(ctx, source, 2015, 2024)
	if err != nil {
		return model.DashboardData{}, err
	}

	fastestGrowing := summarizeGrowth(growthCandidates, 6)

	latestJobYear, err := s.repo.LatestJobDemandYear(ctx)
	if err != nil {
		return model.DashboardData{}, err
	}

	highestJobDemand, err := s.repo.TopJobDemand(ctx, latestJobYear, "Global", 6)
	if err != nil {
		return model.DashboardData{}, err
	}

	languageCount, err := s.repo.CountLanguages(ctx)
	if err != nil {
		return model.DashboardData{}, err
	}

	sourceCount, err := s.repo.CountSources(ctx)
	if err != nil {
		return model.DashboardData{}, err
	}

	minYear, maxYear, err := s.repo.YearBounds(ctx)
	if err != nil {
		return model.DashboardData{}, err
	}

	cards := buildDashboardCards(topLanguages, fastestGrowing, highestJobDemand, languageCount, sourceCount, minYear, maxYear, source)

	return model.DashboardData{
		Cards:              cards,
		TopLanguages:       topLanguages,
		PopularityOverTime: popularityOverTime,
		FastestGrowing:     fastestGrowing,
		HighestJobDemand:   highestJobDemand,
	}, nil
}

func (s *AnalyticsService) LanguageDetail(ctx context.Context, slug, source string, startYear, endYear int) (model.LanguageDetail, error) {
	language, err := s.repo.GetLanguageBySlug(ctx, slug)
	if err != nil {
		if err == pgx.ErrNoRows {
			return model.LanguageDetail{}, err
		}
		return model.LanguageDetail{}, err
	}

	trendSeries, err := s.repo.TrendSeries(ctx, []string{slug}, source, startYear, endYear)
	if err != nil {
		return model.LanguageDetail{}, err
	}

	latestPopularity, latestPopularityYear, err := s.repo.LatestPopularityValue(ctx, slug, source)
	if err != nil {
		return model.LanguageDetail{}, err
	}

	recentRankings, err := s.repo.RecentRankingsForLanguage(ctx, slug)
	if err != nil {
		return model.LanguageDetail{}, err
	}

	latestJobDemand, err := s.repo.LatestJobDemandForLanguage(ctx, slug)
	if err != nil {
		return model.LanguageDetail{}, err
	}

	return model.LanguageDetail{
		Language:             language,
		LatestPopularity:     latestPopularity,
		LatestPopularityYear: latestPopularityYear,
		PopularitySource:     source,
		TrendSeries:          trendSeries,
		RecentRankings:       recentRankings,
		LatestJobDemand:      latestJobDemand,
	}, nil
}

func (s *AnalyticsService) Compare(ctx context.Context, firstSlug, secondSlug, source string, startYear, endYear int) (model.ComparisonResult, error) {
	first, err := s.repo.GetLanguageBySlug(ctx, firstSlug)
	if err != nil {
		return model.ComparisonResult{}, err
	}

	second, err := s.repo.GetLanguageBySlug(ctx, secondSlug)
	if err != nil {
		return model.ComparisonResult{}, err
	}

	trendSeries, err := s.repo.TrendSeries(ctx, []string{firstSlug, secondSlug}, source, startYear, endYear)
	if err != nil {
		return model.ComparisonResult{}, err
	}

	firstTrend := filterSeries(trendSeries, firstSlug)
	secondTrend := filterSeries(trendSeries, secondSlug)

	firstAverage, firstGrowth := averageAndGrowth(firstTrend)
	secondAverage, secondGrowth := averageAndGrowth(secondTrend)

	firstTiobe, _, err := s.repo.LatestRankingBySource(ctx, firstSlug, "TIOBE", endYear)
	if err != nil {
		return model.ComparisonResult{}, err
	}
	secondTiobe, _, err := s.repo.LatestRankingBySource(ctx, secondSlug, "TIOBE", endYear)
	if err != nil {
		return model.ComparisonResult{}, err
	}

	firstRedMonk, _, err := s.repo.LatestRankingBySource(ctx, firstSlug, "RedMonk", endYear)
	if err != nil {
		return model.ComparisonResult{}, err
	}
	secondRedMonk, _, err := s.repo.LatestRankingBySource(ctx, secondSlug, "RedMonk", endYear)
	if err != nil {
		return model.ComparisonResult{}, err
	}

	firstGitHub, _, err := s.repo.LatestRankingBySource(ctx, firstSlug, "GitHub", endYear)
	if err != nil {
		return model.ComparisonResult{}, err
	}
	secondGitHub, _, err := s.repo.LatestRankingBySource(ctx, secondSlug, "GitHub", endYear)
	if err != nil {
		return model.ComparisonResult{}, err
	}

	_, firstUsage, err := s.repo.LatestRankingBySource(ctx, firstSlug, "Stack Overflow", endYear)
	if err != nil {
		return model.ComparisonResult{}, err
	}
	_, secondUsage, err := s.repo.LatestRankingBySource(ctx, secondSlug, "Stack Overflow", endYear)
	if err != nil {
		return model.ComparisonResult{}, err
	}

	firstJobs, err := s.repo.LatestJobDemandMetric(ctx, firstSlug, endYear)
	if err != nil {
		return model.ComparisonResult{}, err
	}
	secondJobs, err := s.repo.LatestJobDemandMetric(ctx, secondSlug, endYear)
	if err != nil {
		return model.ComparisonResult{}, err
	}

	metrics := buildComparisonMetrics(
		firstAverage,
		secondAverage,
		firstGrowth,
		secondGrowth,
		intToFloat(firstTiobe),
		intToFloat(secondTiobe),
		intToFloat(firstRedMonk),
		intToFloat(secondRedMonk),
		intToFloat(firstGitHub),
		intToFloat(secondGitHub),
		firstUsage,
		secondUsage,
		intToFloat(firstJobs),
		intToFloat(secondJobs),
	)

	summary := BuildComparisonSummary(first.Name, second.Name, metrics)

	return model.ComparisonResult{
		First:       first,
		Second:      second,
		Metrics:     metrics,
		TrendSeries: trendSeries,
		Summary:     summary,
	}, nil
}

func summarizeGrowth(points []model.TrendPoint, limit int) []model.GrowthMetric {
	grouped := make(map[string][]model.TrendPoint)
	for _, point := range points {
		grouped[point.Slug] = append(grouped[point.Slug], point)
	}

	results := make([]model.GrowthMetric, 0, len(grouped))
	for _, series := range grouped {
		sort.Slice(series, func(i, j int) bool {
			return series[i].Year < series[j].Year
		})
		if len(series) < 2 || series[0].Value == nil || series[len(series)-1].Value == nil {
			continue
		}

		growth := GrowthRate(*series[0].Value, *series[len(series)-1].Value)
		results = append(results, model.GrowthMetric{
			Language:   series[0].Language,
			Slug:       series[0].Slug,
			Source:     series[0].Source,
			FirstYear:  series[0].Year,
			LastYear:   series[len(series)-1].Year,
			FirstValue: series[0].Value,
			LastValue:  series[len(series)-1].Value,
			GrowthRate: growth,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		left := float64(-1e9)
		right := float64(-1e9)
		if results[i].GrowthRate != nil {
			left = *results[i].GrowthRate
		}
		if results[j].GrowthRate != nil {
			right = *results[j].GrowthRate
		}
		if left == right {
			return results[i].Language < results[j].Language
		}
		return left > right
	})

	if len(results) > limit {
		return results[:limit]
	}
	return results
}

func buildDashboardCards(topLanguages []model.TrendPoint, fastestGrowing []model.GrowthMetric, highestJobDemand []model.JobDemandBar, languageCount, sourceCount, minYear, maxYear int, source string) []model.SummaryCard {
	cards := []model.SummaryCard{
		{
			Label:   "Most Popular Language",
			Value:   "No data",
			Context: "No popularity records are available yet.",
			Source:  source,
		},
		{
			Label:   "Fastest Growing",
			Value:   "No data",
			Context: "Growth needs at least two records in the selected period.",
			Source:  source,
		},
		{
			Label:   "Highest Job Demand",
			Value:   "No data",
			Context: "No job-demand data has been imported yet.",
			Source:  "Job Postings",
		},
		{
			Label:   "Languages Analysed",
			Value:   strconv.Itoa(languageCount),
			Context: "Count of languages currently stored in the local dataset.",
		},
		{
			Label:   "Data Sources",
			Value:   strconv.Itoa(sourceCount),
			Context: "Unique sources represented in the imported data.",
		},
		{
			Label:   "Years Covered",
			Value:   fmt.Sprintf("%d-%d", minYear, maxYear),
			Context: "Observed year range across imported records.",
		},
	}

	if len(topLanguages) > 0 && topLanguages[0].Value != nil {
		cards[0] = model.SummaryCard{
			Label:   "Most Popular Language",
			Value:   topLanguages[0].Language,
			Context: fmt.Sprintf("Latest stored popularity score: %.2f.", *topLanguages[0].Value),
			Source:  source,
		}
	}

	if len(fastestGrowing) > 0 && fastestGrowing[0].GrowthRate != nil {
		cards[1] = model.SummaryCard{
			Label:   "Fastest Growing",
			Value:   fastestGrowing[0].Language,
			Context: fmt.Sprintf("Growth rate over the stored period: %.1f%%.", *fastestGrowing[0].GrowthRate),
			Source:  fastestGrowing[0].Source,
		}
	}

	if len(highestJobDemand) > 0 {
		cards[2] = model.SummaryCard{
			Label:   "Highest Job Demand",
			Value:   highestJobDemand[0].Language,
			Context: fmt.Sprintf("Latest stored job postings: %d.", highestJobDemand[0].JobPostings),
			Source:  "Job Postings",
		}
	}

	return cards
}

func filterSeries(points []model.TrendPoint, slug string) []model.TrendPoint {
	filtered := make([]model.TrendPoint, 0, len(points))
	for _, point := range points {
		if point.Slug == slug {
			filtered = append(filtered, point)
		}
	}
	return filtered
}

func averageAndGrowth(points []model.TrendPoint) (*float64, *float64) {
	values := make([]float64, 0, len(points))
	for _, point := range points {
		if point.Value != nil {
			values = append(values, *point.Value)
		}
	}

	average := Average(values)
	if len(values) < 2 {
		return average, nil
	}

	return average, GrowthRate(values[0], values[len(values)-1])
}

func buildMetric(label string, first, second *float64, lowerIsBetter bool) model.ComparisonMetric {
	return model.ComparisonMetric{
		Label:         label,
		FirstValue:    first,
		SecondValue:   second,
		FirstDisplay:  formatMetricValue(label, first),
		SecondDisplay: formatMetricValue(label, second),
		LowerIsBetter: lowerIsBetter,
	}
}

func buildComparisonMetrics(
	firstAverage, secondAverage,
	firstGrowth, secondGrowth,
	firstTiobe, secondTiobe,
	firstRedMonk, secondRedMonk,
	firstGitHub, secondGitHub,
	firstUsage, secondUsage,
	firstJobs, secondJobs *float64,
) []model.ComparisonMetric {
	return []model.ComparisonMetric{
		buildMetric("Popularity score", firstAverage, secondAverage, false),
		buildMetric("Growth rate", firstGrowth, secondGrowth, false),
		buildMetric("TIOBE rank", firstTiobe, secondTiobe, true),
		buildMetric("RedMonk rank", firstRedMonk, secondRedMonk, true),
		buildMetric("GitHub rank", firstGitHub, secondGitHub, true),
		buildMetric("Stack Overflow usage", firstUsage, secondUsage, false),
		buildMetric("Job postings", firstJobs, secondJobs, false),
	}
}

func formatMetricValue(label string, value *float64) string {
	if value == nil {
		return "N/A"
	}

	switch label {
	case "Popularity score", "Stack Overflow usage":
		return fmt.Sprintf("%.2f", *value)
	case "Growth rate":
		return fmt.Sprintf("%.1f%%", *value)
	case "Job postings", "TIOBE rank", "RedMonk rank", "GitHub rank":
		return strconv.Itoa(int(*value))
	default:
		return fmt.Sprintf("%.2f", *value)
	}
}

func intToFloat(value *int) *float64 {
	if value == nil {
		return nil
	}

	converted := float64(*value)
	return &converted
}
