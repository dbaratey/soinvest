-- Несколько файлов на тип + произвольные вложения с описанием
ALTER TABLE coinvest_documents
    DROP CONSTRAINT IF EXISTS coinvest_documents_coinvest_id_required_document_type_id_key;

ALTER TABLE coinvest_documents
    ALTER COLUMN required_document_type_id DROP NOT NULL;

ALTER TABLE coinvest_documents
    ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_coinvest_documents_type
    ON coinvest_documents (coinvest_id, required_document_type_id);
