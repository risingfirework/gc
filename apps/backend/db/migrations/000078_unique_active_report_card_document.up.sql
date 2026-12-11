CREATE UNIQUE INDEX IF NOT EXISTS idx_issued_documents_active_report_card
    ON issued_documents (report_card_id)
    WHERE report_card_id IS NOT NULL AND revoked_at IS NULL;
