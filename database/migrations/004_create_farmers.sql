-- Migration: Create farmers table
-- Description: Stores farmer information and contact details

CREATE TABLE IF NOT EXISTS farmers (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    email TEXT,
    phone TEXT,
    address TEXT,
    village TEXT NOT NULL,
    district TEXT NOT NULL,
    state TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

-- Create index on village and district for efficient filtering and search
CREATE INDEX IF NOT EXISTS idx_farmers_village_district ON farmers(village, district);
CREATE INDEX IF NOT EXISTS idx_farmers_user_id
ON farmers(user_id);
-- Create index on email if provided for uniqueness validation
CREATE INDEX IF NOT EXISTS idx_farmers_email ON farmers(email) WHERE email IS NOT NULL;

-- Create trigger to automatically update updated_at timestamp
CREATE TRIGGER IF NOT EXISTS update_farmers_timestamp 
AFTER UPDATE ON farmers
FOR EACH ROW
BEGIN
    UPDATE farmers SET updated_at = CURRENT_TIMESTAMP WHERE id = OLD.id;
END;
