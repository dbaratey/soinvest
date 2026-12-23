DROP INDEX IF EXISTS idx_coinvest_documents_type;

ALTER TABLE coinvest_documents DROP COLUMN IF EXISTS description;

-- Restore NOT NULL only if no nulls (custom docs must be removed first in real rollback)
DELETE FROM coinvest_documents WHERE required_document_type_id IS NULL;

ALTER TABLE coinvest_documents
    ALTER COLUMN required_document_type_id SET NOT NULL;

ALTER TABLE coinvest_documents
    DROP CONSTRAINT IF EXISTS coinvest_documents_coinvest_id_required_document_type_id_key;

ALTER TABLE coinvest_documents
    ADD CONSTRAINT coinvest_documents_coinvest_id_required_document_type_id_key
    UNIQUE (coinvest_id, required_document_type_id);
