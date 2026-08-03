package service

import "testing"

func TestBuildComparisonMetricsUsesUniqueLabels(t *testing.T) {
	value := func(input float64) *float64 {
		return &input
	}

	metrics := buildComparisonMetrics(
		value(9.95), value(1.45),
		value(323.68), value(137.5),
		value(1), value(11),
		value(1), value(13),
		value(1), value(9),
		value(51), value(13.2),
		value(19200), value(5400),
	)

	expectedLabels := []string{
		"Popularity score",
		"Growth rate",
		"TIOBE rank",
		"RedMonk rank",
		"GitHub rank",
		"Stack Overflow usage",
		"Job postings",
	}

	if len(metrics) != len(expectedLabels) {
		t.Fatalf("expected %d metrics, got %d", len(expectedLabels), len(metrics))
	}

	for index, label := range expectedLabels {
		if metrics[index].Label != label {
			t.Fatalf("expected metric %d label %q, got %q", index, label, metrics[index].Label)
		}
	}
}
