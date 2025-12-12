ALTER TABLE files ALTER COLUMN uploaded_by TYPE UUID USING uploaded_by::UUID;

