CREATE TYPE analisys_status AS ENUM ('PENDING', 'COMPLETED', 'FAILED');

CREATE TABLE analisys (
    id UUID PRIMARY KEY,
    file_id UUID NOT NULL,
    status analisys_status NOT NULL DEFAULT 'PENDING',
    is_plagiarism BOOLEAN,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX idx_analisys_file_id ON analisys(file_id);
