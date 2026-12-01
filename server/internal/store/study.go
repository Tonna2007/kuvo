package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Soma Study V1 — MCQ only. See soma-study-backend-design.md.
// The client must never see correct_index / explanation before an attempt
// is finished: the store returns full Questions internally, and the
// handlers strip them into QuestionPublic for every pre-finish response.

type QuizSet struct {
	ID             string     `json:"id"`
	OwnerID        string     `json:"owner_id,omitempty"`
	CampusID       string     `json:"campus_id,omitempty"`
	CourseCode     string     `json:"course_code"`
	Title          string     `json:"title"`
	SourceType     string     `json:"source_type"`
	SourceMediaKey string     `json:"source_media_key,omitempty"`
	Status         string     `json:"status"`
	QuestionCount  int        `json:"question_count"`
	CreatedAt      time.Time  `json:"created_at"`
	Questions      []Question `json:"questions,omitempty"`
}

type Question struct {
	ID           string   `json:"id"`
	QuizSetID    string   `json:"quiz_set_id"`
	Position     int      `json:"position"`
	Stem         string   `json:"stem"`
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correct_index"`
	Explanation  string   `json:"explanation"`
	SourceSlide  string   `json:"source_slide"`
}

// Public returns the question as a client may see it before finishing:
// no answer key, no explanation.
func (q Question) Public() QuestionPublic {
	return QuestionPublic{
		ID: q.ID, QuizSetID: q.QuizSetID, Position: q.Position,
		Stem: q.Stem, Options: q.Options, SourceSlide: q.SourceSlide,
	}
}

type QuestionPublic struct {
	ID          string   `json:"id"`
	QuizSetID   string   `json:"quiz_set_id"`
	Position    int      `json:"position"`
	Stem        string   `json:"stem"`
	Options     []string `json:"options"`
	SourceSlide string   `json:"source_slide,omitempty"`
}

type Attempt struct {
	ID              string     `json:"id"`
	UserID          string     `json:"user_id"`
	QuizSetID       string     `json:"quiz_set_id"`
	SetTitle        string     `json:"set_title,omitempty"`
	Mode            string     `json:"mode"`
	Length          int        `json:"length"`
	Score           int        `json:"score"`
	Total           int        `json:"total"`
	DurationSeconds *int       `json:"duration_seconds,omitempty"`
	FinishedAt      *time.Time `json:"finished_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type AnswerInput struct {
	QuestionID  uuid.UUID `json:"question_id"`
	ChosenIndex int       `json:"chosen_index"`
}

type AnswerResult struct {
	QuestionID  string `json:"question_id"`
	ChosenIndex int    `json:"chosen_index"`
	Correct     bool   `json:"correct"`
}

type ReviewItem struct {
	QuestionID   string   `json:"question_id"`
	Position     int      `json:"position"`
	Stem         string   `json:"stem"`
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correct_index"`
	Explanation  string   `json:"explanation"`
	ChosenIndex  *int     `json:"chosen_index,omitempty"`
	Correct      *bool    `json:"correct,omitempty"`
}

type AttemptDetail struct {
	Attempt
	Questions []QuestionPublic `json:"questions"`
	Review    []ReviewItem     `json:"review,omitempty"`
}

func scanQuizSet(row pgx.Row) (QuizSet, error) {
	var s QuizSet
	var ownerID, campusID, mediaKey *string
	err := row.Scan(&s.ID, &ownerID, &campusID, &s.CourseCode, &s.Title,
		&s.SourceType, &mediaKey, &s.Status, &s.QuestionCount, &s.CreatedAt)
	if err != nil {
		return QuizSet{}, err
	}
	if ownerID != nil {
		s.OwnerID = *ownerID
	}
	if campusID != nil {
		s.CampusID = *campusID
	}
	if mediaKey != nil {
		s.SourceMediaKey = *mediaKey
	}
	return s, nil
}

func (db *DB) CreateQuizSet(ctx context.Context, userID uuid.UUID, courseCode, title, sourceMediaKey string) (QuizSet, error) {
	var campusID *string
	_ = db.Pool.QueryRow(ctx, `SELECT campus_id FROM profiles WHERE user_id=$1`, userID).Scan(&campusID)
	var id uuid.UUID
	err := db.Pool.QueryRow(ctx, `
		INSERT INTO quiz_sets (owner_id, campus_id, course_code, title, source_type, source_media_key, status, question_count)
		VALUES ($1,$2,$3,$4,'slides',$5,'generating',0)
		RETURNING id
	`, userID, campusID, courseCode, title, sourceMediaKey).Scan(&id)
	if err != nil {
		return QuizSet{}, err
	}
	return db.GetQuizSet(ctx, id)
}

func (db *DB) ListQuizSets(ctx context.Context, campusID, courseCode string) ([]QuizSet, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, owner_id, campus_id, course_code, title, source_type, source_media_key, status, question_count, created_at
		FROM quiz_sets
		WHERE ($1 = '' OR campus_id = $1) AND ($2 = '' OR course_code = $2)
		ORDER BY created_at DESC
	`, campusID, courseCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]QuizSet, 0)
	for rows.Next() {
		s, err := scanQuizSet(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (db *DB) GetQuizSet(ctx context.Context, setID uuid.UUID) (QuizSet, error) {
	s, err := scanQuizSet(db.Pool.QueryRow(ctx, `
		SELECT id, owner_id, campus_id, course_code, title, source_type, source_media_key, status, question_count, created_at
		FROM quiz_sets WHERE id=$1
	`, setID))
	if err != nil {
		return QuizSet{}, fmt.Errorf("quiz set not found")
	}
	qs, err := db.setQuestions(ctx, setID)
	if err != nil {
		return QuizSet{}, err
	}
	s.Questions = qs
	return s, nil
}

func (db *DB) setQuestions(ctx context.Context, setID uuid.UUID) ([]Question, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, quiz_set_id, position, stem, options, correct_index, explanation, source_slide
		FROM questions WHERE quiz_set_id=$1 ORDER BY position ASC
	`, setID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Question, 0)
	for rows.Next() {
		var q Question
		var opts []byte
		if err := rows.Scan(&q.ID, &q.QuizSetID, &q.Position, &q.Stem, &opts, &q.CorrectIndex, &q.Explanation, &q.SourceSlide); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(opts, &q.Options); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

// attemptQuestions returns the first `length` questions of the set, in
// position order. V1 is deterministic (no shuffle); shuffling is a later
// client/server decision, not a correctness issue.
func (db *DB) attemptQuestions(ctx context.Context, setID uuid.UUID, length int) ([]Question, error) {
	qs, err := db.setQuestions(ctx, setID)
	if err != nil {
		return nil, err
	}
	if length <= 0 || length > len(qs) {
		length = len(qs)
	}
	return qs[:length], nil
}

func (db *DB) CreateAttempt(ctx context.Context, userID, setID uuid.UUID, mode string, length int) (Attempt, []Question, error) {
	set, err := db.GetQuizSet(ctx, setID)
	if err != nil {
		return Attempt{}, nil, err
	}
	if set.Status != "live" {
		return Attempt{}, nil, fmt.Errorf("quiz set is not live yet")
	}
	if len(set.Questions) == 0 {
		return Attempt{}, nil, fmt.Errorf("quiz set has no questions yet")
	}
	if mode != "timed" {
		mode = "practice"
	}
	qs, err := db.attemptQuestions(ctx, setID, length)
	if err != nil {
		return Attempt{}, nil, err
	}
	var a Attempt
	err = db.Pool.QueryRow(ctx, `
		INSERT INTO attempts (user_id, quiz_set_id, mode, length, score, total)
		VALUES ($1,$2,$3,$4,0,$4)
		RETURNING id, user_id, quiz_set_id, mode, length, score, total, duration_seconds, finished_at, created_at
	`, userID, setID, mode, len(qs)).Scan(
		&a.ID, &a.UserID, &a.QuizSetID, &a.Mode, &a.Length, &a.Score,
		&a.Total, &a.DurationSeconds, &a.FinishedAt, &a.CreatedAt)
	if err != nil {
		return Attempt{}, nil, err
	}
	a.SetTitle = set.Title
	return a, qs, nil
}

func (db *DB) loadAttempt(ctx context.Context, userID, attemptID uuid.UUID) (Attempt, error) {
	var a Attempt
	err := db.Pool.QueryRow(ctx, `
		SELECT a.id, a.user_id, a.quiz_set_id, COALESCE(s.title,''), a.mode, a.length, a.score, a.total,
			a.duration_seconds, a.finished_at, a.created_at
		FROM attempts a LEFT JOIN quiz_sets s ON s.id = a.quiz_set_id
		WHERE a.id=$1 AND a.user_id=$2
	`, attemptID, userID).Scan(
		&a.ID, &a.UserID, &a.QuizSetID, &a.SetTitle, &a.Mode, &a.Length, &a.Score,
		&a.Total, &a.DurationSeconds, &a.FinishedAt, &a.CreatedAt)
	if err != nil {
		return Attempt{}, fmt.Errorf("attempt not found")
	}
	return a, nil
}

func (db *DB) SubmitAnswers(ctx context.Context, userID, attemptID uuid.UUID, answers []AnswerInput, finish bool) (Attempt, []AnswerResult, error) {
	a, err := db.loadAttempt(ctx, userID, attemptID)
	if err != nil {
		return Attempt{}, nil, err
	}
	if a.FinishedAt != nil {
		return Attempt{}, nil, fmt.Errorf("attempt is already finished")
	}
	setID, _ := uuid.Parse(a.QuizSetID)
	qs, err := db.attemptQuestions(ctx, setID, a.Length)
	if err != nil {
		return Attempt{}, nil, err
	}
	byID := make(map[string]Question, len(qs))
	for _, q := range qs {
		byID[q.ID] = q
	}
	results := make([]AnswerResult, 0, len(answers))
	for _, ans := range answers {
		q, ok := byID[ans.QuestionID.String()]
		if !ok {
			return Attempt{}, nil, fmt.Errorf("question %s is not part of this attempt", ans.QuestionID)
		}
		if ans.ChosenIndex < 0 || ans.ChosenIndex > 3 {
			return Attempt{}, nil, fmt.Errorf("chosen_index must be 0-3")
		}
		correct := ans.ChosenIndex == q.CorrectIndex
		if _, err := db.Pool.Exec(ctx, `
			INSERT INTO attempt_answers (attempt_id, question_id, chosen_index, correct)
			VALUES ($1,$2,$3,$4)
			ON CONFLICT (attempt_id, question_id)
			DO UPDATE SET chosen_index=EXCLUDED.chosen_index, correct=EXCLUDED.correct
		`, attemptID, ans.QuestionID, ans.ChosenIndex, correct); err != nil {
			return Attempt{}, nil, err
		}
		results = append(results, AnswerResult{QuestionID: ans.QuestionID.String(), ChosenIndex: ans.ChosenIndex, Correct: correct})
	}
	// Finish when the client says so, or when every question in the
	// attempt has an answer recorded.
	var answered int
	_ = db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM attempt_answers WHERE attempt_id=$1`, attemptID).Scan(&answered)
	if finish || answered >= a.Total {
		var score int
		_ = db.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM attempt_answers WHERE attempt_id=$1 AND correct`, attemptID).Scan(&score)
		dur := int(time.Since(a.CreatedAt).Seconds())
		if _, err := db.Pool.Exec(ctx, `
			UPDATE attempts SET score=$2, duration_seconds=$3, finished_at=now() WHERE id=$1
		`, attemptID, score, dur); err != nil {
			return Attempt{}, nil, err
		}
	}
	a, err = db.loadAttempt(ctx, userID, attemptID)
	if err != nil {
		return Attempt{}, nil, err
	}
	return a, results, nil
}

func (db *DB) GetAttempt(ctx context.Context, userID, attemptID uuid.UUID) (AttemptDetail, error) {
	a, err := db.loadAttempt(ctx, userID, attemptID)
	if err != nil {
		return AttemptDetail{}, err
	}
	setID, _ := uuid.Parse(a.QuizSetID)
	qs, err := db.attemptQuestions(ctx, setID, a.Length)
	if err != nil {
		return AttemptDetail{}, err
	}
	d := AttemptDetail{Attempt: a, Questions: make([]QuestionPublic, 0, len(qs))}
	for _, q := range qs {
		d.Questions = append(d.Questions, q.Public())
	}
	if a.FinishedAt == nil {
		return d, nil
	}
	// Finished: review may show the key + explanation + what was chosen.
	rows, err := db.Pool.Query(ctx, `
		SELECT question_id, chosen_index, correct FROM attempt_answers WHERE attempt_id=$1
	`, attemptID)
	if err != nil {
		return AttemptDetail{}, err
	}
	chosen := map[string]int{}
	correct := map[string]bool{}
	for rows.Next() {
		var qid string
		var ci int
		var c bool
		if err := rows.Scan(&qid, &ci, &c); err != nil {
			rows.Close()
			return AttemptDetail{}, err
		}
		chosen[qid] = ci
		correct[qid] = c
	}
	rows.Close()
	d.Review = make([]ReviewItem, 0, len(qs))
	for _, q := range qs {
		item := ReviewItem{
			QuestionID: q.ID, Position: q.Position, Stem: q.Stem,
			Options: q.Options, CorrectIndex: q.CorrectIndex, Explanation: q.Explanation,
		}
		if ci, ok := chosen[q.ID]; ok {
			c := ci
			item.ChosenIndex = &c
			b := correct[q.ID]
			item.Correct = &b
		}
		d.Review = append(d.Review, item)
	}
	return d, nil
}

func (db *DB) ListMyAttempts(ctx context.Context, userID uuid.UUID) ([]Attempt, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT a.id, a.user_id, a.quiz_set_id, COALESCE(s.title,''), a.mode, a.length, a.score, a.total,
			a.duration_seconds, a.finished_at, a.created_at
		FROM attempts a LEFT JOIN quiz_sets s ON s.id = a.quiz_set_id
		WHERE a.user_id=$1 ORDER BY a.created_at DESC LIMIT 50
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Attempt, 0)
	for rows.Next() {
		var a Attempt
		if err := rows.Scan(&a.ID, &a.UserID, &a.QuizSetID, &a.SetTitle, &a.Mode, &a.Length, &a.Score,
			&a.Total, &a.DurationSeconds, &a.FinishedAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
