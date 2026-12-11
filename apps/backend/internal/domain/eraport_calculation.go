package domain

type GradeCalculationInput struct {
	Score       *float64
	Description string
}

type GradeCalculationResult struct {
	FinalScore  *float64
	Predicate   string
	Description string
}

func CalculateGrade(input GradeCalculationInput) GradeCalculationResult {
	if input.Score == nil {
		return GradeCalculationResult{Description: input.Description}
	}
	score := *input.Score
	predicate := "D"
	switch {
	case score >= 90:
		predicate = "A"
	case score >= 80:
		predicate = "B"
	case score >= 70:
		predicate = "C"
	}
	return GradeCalculationResult{
		FinalScore:  &score,
		Predicate:   predicate,
		Description: input.Description,
	}
}
