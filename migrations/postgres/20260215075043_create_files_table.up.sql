BEGIN;

SET search_path TO file_explorer_service;

CREATE TABLE IF NOT EXISTS files (
    file_id UUID PRIMARY KEY,
    file_name TEXT NOT NULL,
    file_size INT NOT NULL,
    file_type TEXT NOT NULL,
    file_ext TEXT NOT NULL,
    file_owner UUID NOT NULL,
    uploaded_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP
);

COMMIT;
