DROP TABLE IF EXISTS coinvest_documents;
DROP TABLE IF EXISTS required_document_types;

ALTER TABLE coinvest_resales
    DROP CONSTRAINT IF EXISTS coinvest_resales_lot_type_check;

ALTER TABLE coinvest_resales
    DROP COLUMN IF EXISTS lot_type;
