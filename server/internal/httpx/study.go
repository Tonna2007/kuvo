package httpx

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"kuvo/server/internal/store"
)

// Soma Study V1 — MCQ only, all behind requireAuth.
// The answer key (correct_index / explanation) is never sent before an
// attempt is finished: set detail and attempt questions use the public
// question view, and review appears only on a finished attempt.

type createSetBody struct {
	CourseCode     string `json:"course_code"`
	Title          string `json:"title"`
	SourceMediaKey string `json:"source_media_key"`
}

func (s *Server) createQuizSet(c *gin.Context) {
	var body createSetBody
	if err := c.ShouldBindJSON(&body); err != nil || body.Title == "" || body.CourseCode == "" {
		Fail(c, http.StatusBadRequest, "invalid_json", "course_code and title required")
		return
	}
	set, err := s.db.CreateQuizSet(c.Request.Context(), userID(c), body.CourseCode, body.Title, body.SourceMediaKey)
	if err != nil {
		Fail(c, http.StatusInternalServerError, "create_failed", err.Error())
		return
	}
	OK(c, set)
}

func (s *Server) listQuizSets(c *gin.Context) {
	list, err := s.db.ListQuizSets(c.Request.Context(), c.Query("campus_id"), c.Query("course_code"))
	if err != nil {
		Fail(c, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	OK(c, gin.H{"sets": list})
}

func publicSet(set store.QuizSet) gin.H {
	qs := make([]store.QuestionPublic, 0, len(set.Questions))
	for _, q := range set.Questions {
		qs = append(qs, q.Public())
	}
	return gin.H{
		"id": set.ID, "owner_id": set.OwnerID, "campus_id": set.CampusID,
		"course_code": set.CourseCode, "title": set.Title,
		"source_type": set.SourceType, "source_media_key": set.SourceMediaKey,
		"status": set.Status, "question_count": set.QuestionCount,
		"created_at": set.CreatedAt, "questions": qs,
	}
}

func (s *Server) getQuizSet(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		Fail(c, http.StatusBadRequest, "invalid_id", "bad quiz set id")
		return
	}
	set, err := s.db.GetQuizSet(c.Request.Context(), id)
	if err != nil {
		Fail(c, http.StatusNotFound, "not_found", err.Error())
		return
	}
	OK(c, publicSet(set))
}

type createAttemptBody struct {
	Mode   string `json:"mode"`
	Length int    `json:"length"`
}

func (s *Server) createAttempt(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		Fail(c, http.StatusBadRequest, "invalid_id", "bad quiz set id")
		return
	}
	var body createAttemptBody
	if err := c.ShouldBindJSON(&body); err != nil {
		body = createAttemptBody{}
	}
	attempt, qs, err := s.db.CreateAttempt(c.Request.Context(), userID(c), id, body.Mode, body.Length)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			Fail(c, http.StatusNotFound, "not_found", err.Error())
		} else {
			Fail(c, http.StatusConflict, "not_ready", err.Error())
		}
		return
	}
	pub := make([]store.QuestionPublic, 0, len(qs))
	for _, q := range qs {
		pub = append(pub, q.Public())
	}
	OK(c, gin.H{"attempt": attempt, "questions": pub})
}

type submitAnswersBody struct {
	QuestionID  *uuid.UUID          `json:"question_id"`
	ChosenIndex *int                `json:"chosen_index"`
	Answers     []store.AnswerInput `json:"answers"`
	Finish      bool                `json:"finish"`
}

func (s *Server) submitAnswers(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		Fail(c, http.StatusBadRequest, "invalid_id", "bad attempt id")
		return
	}
	var body submitAnswersBody
	if err := c.ShouldBindJSON(&body); err != nil {
		Fail(c, http.StatusBadRequest, "invalid_json", "invalid body")
		return
	}
	answers := body.Answers
	if body.QuestionID != nil && body.ChosenIndex != nil {
		answers = append(answers, store.AnswerInput{QuestionID: *body.QuestionID, ChosenIndex: *body.ChosenIndex})
	}
	if len(answers) == 0 {
		Fail(c, http.StatusBadRequest, "invalid_json", "at least one answer required")
		return
	}
	attempt, results, err := s.db.SubmitAnswers(c.Request.Context(), userID(c), id, answers, body.Finish)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			Fail(c, http.StatusNotFound, "not_found", err.Error())
		} else if strings.Contains(err.Error(), "already finished") || strings.Contains(err.Error(), "not part of this attempt") {
			Fail(c, http.StatusConflict, "submit_failed", err.Error())
		} else {
			Fail(c, http.StatusBadRequest, "submit_failed", err.Error())
		}
		return
	}
	OK(c, gin.H{"attempt": attempt, "results": results})
}

func (s *Server) getAttempt(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		Fail(c, http.StatusBadRequest, "invalid_id", "bad attempt id")
		return
	}
	detail, err := s.db.GetAttempt(c.Request.Context(), userID(c), id)
	if err != nil {
		Fail(c, http.StatusNotFound, "not_found", err.Error())
		return
	}
	OK(c, detail)
}

func (s *Server) listMyAttempts(c *gin.Context) {
	list, err := s.db.ListMyAttempts(c.Request.Context(), userID(c))
	if err != nil {
		Fail(c, http.StatusInternalServerError, "list_failed", err.Error())
		return
	}
	OK(c, gin.H{"attempts": list})
}
