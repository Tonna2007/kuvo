-- Soma Study V1: MCQ quiz sets, attempts and shares.
-- Design: workspace/goals/kuvo-campus-messenger/files/soma-study-backend-design.md
-- V1 is MCQ only. No flashcard tables. A set is 'generating' while its
-- questions are being produced (rule-based / LLM later) and 'live' once
-- its questions are in place; the curated KSP 203 seed sets ship 'live'.

CREATE TABLE IF NOT EXISTS quiz_sets (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_id UUID REFERENCES users (id) ON DELETE SET NULL,
  campus_id TEXT REFERENCES campuses (id),
  course_code TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL,
  source_type TEXT NOT NULL DEFAULT 'slides' CHECK (source_type IN ('slides', 'manual')),
  source_media_key TEXT,
  status TEXT NOT NULL DEFAULT 'generating' CHECK (status IN ('generating', 'review', 'live')),
  question_count INT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS questions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  quiz_set_id UUID NOT NULL REFERENCES quiz_sets (id) ON DELETE CASCADE,
  position INT NOT NULL,
  stem TEXT NOT NULL,
  options JSONB NOT NULL,
  correct_index INT NOT NULL CHECK (correct_index >= 0 AND correct_index < 4),
  explanation TEXT NOT NULL DEFAULT '',
  source_slide TEXT NOT NULL DEFAULT '',
  UNIQUE (quiz_set_id, position)
);

CREATE TABLE IF NOT EXISTS attempts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  quiz_set_id UUID NOT NULL REFERENCES quiz_sets (id) ON DELETE CASCADE,
  mode TEXT NOT NULL DEFAULT 'practice' CHECK (mode IN ('practice', 'timed')),
  length INT NOT NULL,
  score INT NOT NULL DEFAULT 0,
  total INT NOT NULL,
  duration_seconds INT,
  finished_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS attempt_answers (
  attempt_id UUID NOT NULL REFERENCES attempts (id) ON DELETE CASCADE,
  question_id UUID NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
  chosen_index INT NOT NULL CHECK (chosen_index >= 0 AND chosen_index < 4),
  correct BOOLEAN NOT NULL DEFAULT FALSE,
  PRIMARY KEY (attempt_id, question_id)
);

CREATE TABLE IF NOT EXISTS study_shares (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  attempt_id UUID NOT NULL REFERENCES attempts (id) ON DELETE CASCADE,
  channel TEXT NOT NULL CHECK (channel IN ('gist', 'group', 'link')),
  target_id TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS quiz_sets_course_idx ON quiz_sets (course_code);
CREATE INDEX IF NOT EXISTS quiz_sets_campus_idx ON quiz_sets (campus_id);
CREATE INDEX IF NOT EXISTS questions_set_idx ON questions (quiz_set_id, position);
CREATE INDEX IF NOT EXISTS attempts_user_idx ON attempts (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS attempts_set_idx ON attempts (quiz_set_id);
CREATE INDEX IF NOT EXISTS attempt_answers_attempt_idx ON attempt_answers (attempt_id);
