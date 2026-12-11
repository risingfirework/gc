BEGIN;

DROP TABLE IF EXISTS issued_documents;
DROP TABLE IF EXISTS report_card_approvals;
DROP TRIGGER IF EXISTS report_card_grades_set_updated_at ON report_card_grades;
DROP TABLE IF EXISTS report_card_grades;
DROP TRIGGER IF EXISTS report_cards_set_updated_at ON report_cards;
DROP TABLE IF EXISTS report_cards;
DROP TRIGGER IF EXISTS report_periods_set_updated_at ON report_periods;
DROP TABLE IF EXISTS report_periods;

COMMIT;
