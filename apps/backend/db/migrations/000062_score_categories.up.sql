BEGIN;

CREATE TABLE score_categories (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  nama TEXT NOT NULL UNIQUE,
  min_score NUMERIC(5,2) NOT NULL CHECK (min_score >= 0 AND min_score <= 100),
  tone VARCHAR(8) NOT NULL CHECK (tone IN ('passed', 'warn', 'failed')),
  is_passing BOOLEAN NOT NULL DEFAULT FALSE,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX score_categories_single_passing_idx
  ON score_categories ((is_passing)) WHERE is_passing;

INSERT INTO score_categories (nama, min_score, tone, is_passing, sort_order) VALUES
  ('Istimewa', 95, 'passed', FALSE, 4),
  ('Baik', 76.67, 'passed', TRUE, 3),
  ('Memadai', 50, 'warn', FALSE, 2),
  ('Kurang', 0, 'failed', FALSE, 1)
ON CONFLICT (nama) DO NOTHING;

ALTER TABLE exams
  ADD COLUMN passing_mode VARCHAR(16) NOT NULL DEFAULT 'manual'
  CONSTRAINT exams_passing_mode_check CHECK (passing_mode IN ('manual', 'category'));

UPDATE exams SET passing_mode = 'category' WHERE passing_score = 76.67;

CREATE INDEX exams_passing_mode_idx ON exams (passing_mode);

COMMIT;
