package blueprint

import (
	"fmt"
	"testing"
)

func TestQuestionnaire_ValidateCount(t *testing.T) {
	for _, count := range []int{5, 6, 10, 11} {
		q := Questionnaire{Questions: make([]QuestionItem, count)}
		for i := range q.Questions {
			q.Questions[i] = QuestionItem{Question: fmt.Sprintf("Clarification %d?", i+1)}
		}
		if err := q.Validate(); (err == nil) != (count >= 6 && count <= 10) {
			t.Errorf("unexpected validation result for %d questions: %v", count, err)
		}
	}
}

func TestQuestionnaire_Validate(t *testing.T) {
	q := Questionnaire{
		ChatID:  7,
		Summary: "Refine UI and color preferences",
		Questions: []QuestionItem{
			{
				Category:    "features",
				Question:    "Which core modules do you need?",
				Type:        "multi_choice",
				Options:     []string{"Dashboard", "Reports", "Settings"},
				AllowCustom: true,
			},
			{
				ID:       "q-palette",
				Category: "palette",
				Question: "Which visual tone fits best?",
				Type:     "single_choice",
				Options:  []string{"Warm Amber"}, // 少于 2 个选项应退化为 text 或拒绝
			},
			{Question: "Which pages should be generated?"},
			{Question: "Which notification settings are needed?"},
			{Question: "What information should the dashboard show?"},
			{Question: "Who will use the app?"},
		},
	}

	if err := q.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if q.Questions[0].ID == "" {
		t.Fatal("expected auto-assigned question ID")
	}
	if q.Questions[1].Type != "text" {
		t.Fatalf("expected single-option choice to degrade to text, got %q", q.Questions[1].Type)
	}

	empty := Questionnaire{}
	if err := empty.Validate(); err == nil {
		t.Fatal("expected error for empty questionnaire")
	}
}
