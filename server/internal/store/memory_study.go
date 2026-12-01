package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// Soma Study in the memory store: not implemented. Study is a
// durable-backend feature — attempts and scores must live in Postgres,
// so the memory store refuses instead of silently losing them.
var errStudyMemory = fmt.Errorf("study requires the postgres store")

func (m *Memory) CreateQuizSet(context.Context, uuid.UUID, string, string, string) (QuizSet, error) {
	return QuizSet{}, errStudyMemory
}

func (m *Memory) ListQuizSets(context.Context, string, string) ([]QuizSet, error) {
	return nil, errStudyMemory
}

func (m *Memory) GetQuizSet(context.Context, uuid.UUID) (QuizSet, error) {
	return QuizSet{}, errStudyMemory
}

func (m *Memory) CreateAttempt(context.Context, uuid.UUID, uuid.UUID, string, int) (Attempt, []Question, error) {
	return Attempt{}, nil, errStudyMemory
}

func (m *Memory) SubmitAnswers(context.Context, uuid.UUID, uuid.UUID, []AnswerInput, bool) (Attempt, []AnswerResult, error) {
	return Attempt{}, nil, errStudyMemory
}

func (m *Memory) GetAttempt(context.Context, uuid.UUID, uuid.UUID) (AttemptDetail, error) {
	return AttemptDetail{}, errStudyMemory
}

func (m *Memory) ListMyAttempts(context.Context, uuid.UUID) ([]Attempt, error) {
	return nil, errStudyMemory
}
