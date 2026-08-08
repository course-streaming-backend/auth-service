-- +goose UP
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    email TEXT UNIQUE NOT NULL CHECK (length(trim(email)) > 0),
	username TEXT UNIQUE NOT NULL CHECK (length(trim(email)) > 0),
	phone TEXT UNIQUE DEFAULT NULL,
    is_suspended BOOL NOT NULL DEFAULT false,
    password_hash TEXT NOT NULL CHECK (octet_length(password_hash) > 0),
	two_fa_enabled BOOLEAN DEFAULT false,
	two_fa_secret TEXT DEFAULT NULL,
	two_fa_secret_encryption_version INT DEFAULT NULL,
    verified_at TIMESTAMP WITH TIME ZONE DEFAULT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS users; 
-- +goose StatementEnd
