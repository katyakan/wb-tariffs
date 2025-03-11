-- Initial schema for GophKeeper
-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(255) UNIQUE NOT NULL,
    password_hash BYTEA NOT NULL,
    salt BYTEA NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create index on username for faster lookups
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);

-- Create data_entries table
CREATE TABLE IF NOT EXISTS data_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN ('login_password', 'text', 'binary', 'bank_card')),
    data BYTEA NOT NULL, -- Encrypted data
    metadata TEXT, -- Encrypted metadata
    version BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE NULL
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_data_entries_user_id ON data_entries(user_id);
CREATE INDEX IF NOT EXISTS idx_data_entries_user_id_name ON data_entries(user_id, name);
CREATE INDEX IF NOT EXISTS idx_data_entries_user_id_type ON data_entries(user_id, type);
CREATE INDEX IF NOT EXISTS idx_data_entries_updated_at ON data_entries(updated_at);
CREATE INDEX IF NOT EXISTS idx_data_entries_deleted_at ON data_entries(deleted_at);

-- Create unique constraint on user_id + name for active entries
CREATE UNIQUE INDEX IF NOT EXISTS idx_data_entries_user_name_unique 
ON data_entries(user_id, name) 
WHERE deleted_at IS NULL;

-- Create sync_versions table to track global sync version
CREATE TABLE IF NOT EXISTS sync_versions (
    id SERIAL PRIMARY KEY,
    version BIGINT NOT NULL DEFAULT 1,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Insert initial sync version
INSERT INTO sync_versions (version) VALUES (1) ON CONFLICT DO NOTHING;

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers to automatically update updated_at
CREATE TRIGGER update_users_updated_at 
    BEFORE UPDATE ON users 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_data_entries_updated_at 
    BEFORE UPDATE ON data_entries 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create function to increment sync version
CREATE OR REPLACE FUNCTION increment_sync_version()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE sync_versions SET version = version + 1, updated_at = NOW();
    RETURN COALESCE(NEW, OLD);
END;
$$ language 'plpgsql';

-- Create triggers to increment sync version on data changes
CREATE TRIGGER increment_sync_version_on_insert
    AFTER INSERT ON data_entries
    FOR EACH ROW EXECUTE FUNCTION increment_sync_version();

CREATE TRIGGER increment_sync_version_on_update
    AFTER UPDATE ON data_entries
    FOR EACH ROW EXECUTE FUNCTION increment_sync_version();

CREATE TRIGGER increment_sync_version_on_delete
    AFTER DELETE ON data_entries
    FOR EACH ROW EXECUTE FUNCTION increment_sync_version();
