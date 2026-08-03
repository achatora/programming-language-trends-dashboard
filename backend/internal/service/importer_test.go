package service

import "testing"

func TestDatasetStatusForDir(t *testing.T) {
	label, isSample := datasetStatusForDir("data")
	if label != "Imported public dataset" {
		t.Fatalf("expected public dataset label, got %q", label)
	}
	if isSample {
		t.Fatalf("expected generated data directory not to be marked as sample")
	}

	label, isSample = datasetStatusForDir("/tmp/custom-dataset")
	if label != "Imported dataset" {
		t.Fatalf("expected imported label, got %q", label)
	}
	if isSample {
		t.Fatalf("expected imported dataset flag to be false")
	}
}

func TestNormalizeSource(t *testing.T) {
	if got := normalizeSource("github octoverse"); got != "GitHub" {
		t.Fatalf("expected GitHub, got %q", got)
	}
	if got := normalizeSource("stack overflow"); got != "Stack Overflow" {
		t.Fatalf("expected Stack Overflow, got %q", got)
	}
}
