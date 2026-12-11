package domain

import "testing"

func TestCalculateGrade(t *testing.T) {
	score := 85.0
	result := CalculateGrade(GradeCalculationInput{Score: &score})
	if result.Predicate != "B" || result.FinalScore == nil || *result.FinalScore != 85 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestCalculateGradeKeepsMissingScoreUnpublished(t *testing.T) {
	result := CalculateGrade(GradeCalculationInput{})
	if result.FinalScore != nil || result.Predicate != "" {
		t.Fatalf("unexpected result: %+v", result)
	}
}
