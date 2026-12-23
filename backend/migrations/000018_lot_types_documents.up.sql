ALTER TABLE coinvest_resales
    ADD COLUMN IF NOT EXISTS lot_type TEXT NOT NULL DEFAULT 'apartment';

ALTER TABLE coinvest_resales
    DROP CONSTRAINT IF EXISTS coinvest_resales_lot_type_check;

ALTER TABLE coinvest_resales
    ADD CONSTRAINT coinvest_resales_lot_type_check
    CHECK (lot_type IN ('apartment', 'car', 'premises', 'garage'));

CREATE TABLE IF NOT EXISTS required_document_types (
    id UUID PRIMARY KEY,
    lot_type TEXT NOT NULL CHECK (lot_type IN ('apartment', 'car', 'premises', 'garage')),
    code TEXT NOT NULL,
    title TEXT NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (lot_type, code)
);

CREATE INDEX IF NOT EXISTS idx_required_docs_lot_type
    ON required_document_types (lot_type, active, sort_order);

CREATE TABLE IF NOT EXISTS coinvest_documents (
    id UUID PRIMARY KEY,
    coinvest_id UUID NOT NULL REFERENCES coinvest_resales(id) ON DELETE CASCADE,
    required_document_type_id UUID NOT NULL REFERENCES required_document_types(id),
    original_filename TEXT NOT NULL,
    content_type TEXT NOT NULL DEFAULT '',
    size_bytes BIGINT NOT NULL DEFAULT 0,
    storage_key TEXT NOT NULL,
    uploaded_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (coinvest_id, required_document_type_id)
);

CREATE INDEX IF NOT EXISTS idx_coinvest_documents_coinvest
    ON coinvest_documents (coinvest_id);

-- Базовые требования (админ может менять)
INSERT INTO required_document_types (id, lot_type, code, title, sort_order, active, created_at, updated_at)
VALUES
    ('a1000001-0001-4000-8000-000000000001', 'apartment', 'egrn', 'Выписка ЕГРН', 10, TRUE, NOW(), NOW()),
    ('a1000001-0001-4000-8000-000000000002', 'apartment', 'auction_protocol', 'Протокол торгов', 20, TRUE, NOW(), NOW()),
    ('a1000001-0001-4000-8000-000000000011', 'car', 'pts', 'ПТС', 10, TRUE, NOW(), NOW()),
    ('a1000001-0001-4000-8000-000000000012', 'car', 'sts', 'СТС', 20, TRUE, NOW(), NOW()),
    ('a1000001-0001-4000-8000-000000000013', 'car', 'auction_protocol', 'Протокол торгов', 30, TRUE, NOW(), NOW()),
    ('a1000001-0001-4000-8000-000000000021', 'premises', 'egrn', 'Выписка ЕГРН', 10, TRUE, NOW(), NOW()),
    ('a1000001-0001-4000-8000-000000000022', 'premises', 'auction_protocol', 'Протокол торгов', 20, TRUE, NOW(), NOW()),
    ('a1000001-0001-4000-8000-000000000031', 'garage', 'egrn', 'Выписка ЕГРН', 10, TRUE, NOW(), NOW()),
    ('a1000001-0001-4000-8000-000000000032', 'garage', 'auction_protocol', 'Протокол торгов', 20, TRUE, NOW(), NOW())
ON CONFLICT (lot_type, code) DO NOTHING;
