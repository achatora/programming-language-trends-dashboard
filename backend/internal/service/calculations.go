package service

import (
	"fmt"
	"slices"
	"strings"

	"programming-language-trends/backend/internal/model"
)

func GrowthRate(first, last float64) *float64 {
	if first == 0 {
		return nil
	}

	value := ((last - first) / first) * 100
	return &value
}

func Average(values []float64) *float64 {
	if len(values) == 0 {
		return nil
	}

	var total float64
	for _, value := range values {
		total += value
	}

	avg := total / float64(len(values))
	return &avg
}

func DemandToUsageRatio(jobPostings int, usage float64) *float64 {
	if usage == 0 {
		return nil
	}

	value := float64(jobPostings) / usage
	return &value
}

func BuildComparisonSummary(first, second string, metrics []model.ComparisonMetric) string {
	advantagesFirst := make([]string, 0, len(metrics))
	advantagesSecond := make([]string, 0, len(metrics))

	for _, metric := range metrics {
		if metric.FirstValue == nil || metric.SecondValue == nil {
			continue
		}

		firstWins := *metric.FirstValue > *metric.SecondValue
		if metric.LowerIsBetter {
			firstWins = *metric.FirstValue < *metric.SecondValue
		}

		switch {
		case *metric.FirstValue == *metric.SecondValue:
			continue
		case firstWins:
			advantagesFirst = append(advantagesFirst, strings.ToLower(metric.Label))
		default:
			advantagesSecond = append(advantagesSecond, strings.ToLower(metric.Label))
		}
	}

	if len(advantagesFirst) == 0 && len(advantagesSecond) == 0 {
		return fmt.Sprintf("%s and %s show similar performance across the selected stored metrics.", first, second)
	}

	switch {
	case len(advantagesFirst) > 0 && len(advantagesSecond) == 0:
		return fmt.Sprintf("%s leads %s across the available stored metrics, especially in %s.", first, second, joinHumanList(advantagesFirst))
	case len(advantagesSecond) > 0 && len(advantagesFirst) == 0:
		return fmt.Sprintf("%s leads %s across the available stored metrics, especially in %s.", second, first, joinHumanList(advantagesSecond))
	default:
		slices.Sort(advantagesFirst)
		slices.Sort(advantagesSecond)
		return fmt.Sprintf("%s is stronger in %s, while %s performs better in %s.", first, joinHumanList(advantagesFirst), second, joinHumanList(advantagesSecond))
	}
}

func joinHumanList(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		return items[0] + " and " + items[1]
	default:
		return strings.Join(items[:len(items)-1], ", ") + ", and " + items[len(items)-1]
	}
}
