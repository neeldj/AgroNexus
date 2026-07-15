CREATE TABLE claims (
    id TEXT PRIMARY KEY,
    policy_id TEXT NOT NULL,

    loss_type TEXT NOT NULL,
    description TEXT NOT NULL,

    estimated_loss REAL NOT NULL,

    status TEXT NOT NULL DEFAULT 'Submitted'
    CHECK (
        status IN (
            'Submitted',
            'Under Review',
            'Survey Assigned',
            'Field Verification',
            'Approved',
            'Rejected',
            'Paid',
            'Withdrawn'
        )
    ),

    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY(policy_id)
    REFERENCES policies(id)
    ON DELETE CASCADE
);

CREATE INDEX idx_claims_policy_id
ON claims(policy_id);

CREATE INDEX idx_claims_status
ON claims(status);


CREATE TABLE claim_documents (
    id TEXT PRIMARY KEY,

    claim_id TEXT NOT NULL,

    file_name TEXT NOT NULL,
    file_path TEXT NOT NULL,

    uploaded_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY(claim_id)
    REFERENCES claims(id)
    ON DELETE CASCADE
);

CREATE INDEX idx_claim_documents_claim_id
ON claim_documents(claim_id);

CREATE TABLE policy_change_requests (
    id TEXT PRIMARY KEY,

    policy_id TEXT NOT NULL,

    request_type TEXT NOT NULL,

    current_value TEXT,
    requested_value TEXT,

    reason TEXT NOT NULL,

    status TEXT NOT NULL DEFAULT 'Pending'
    CHECK (
        status IN (
            'Pending',
            'Approved',
            'Rejected'
        )
    ),

    reviewed_by TEXT,
    review_comments TEXT,

    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY(policy_id)
    REFERENCES policies(id)
    ON DELETE CASCADE
);


CREATE TABLE policy_cancellation_requests (
    id TEXT PRIMARY KEY,

    policy_id TEXT NOT NULL,

    reason TEXT NOT NULL,

    status TEXT NOT NULL DEFAULT 'Pending'
    CHECK (
        status IN (
            'Pending',
            'Approved',
            'Rejected'
        )
    ),

    reviewed_by TEXT,
    review_comments TEXT,

    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY(policy_id)
    REFERENCES policies(id)
    ON DELETE CASCADE
);


CREATE TABLE profile_update_requests (
    id TEXT PRIMARY KEY,

    farmer_id TEXT NOT NULL,

    field_name TEXT NOT NULL,

    current_value TEXT,
    requested_value TEXT,

    reason TEXT,

    status TEXT NOT NULL DEFAULT 'Pending'
    CHECK (
        status IN (
            'Pending',
            'Approved',
            'Rejected'
        )
    ),

    reviewed_by TEXT,
    review_comments TEXT,

    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY(farmer_id)
    REFERENCES farmers(id)
    ON DELETE CASCADE
);


CREATE TABLE notifications (
    id TEXT PRIMARY KEY,

    farmer_id TEXT NOT NULL,

    title TEXT NOT NULL,
    message TEXT NOT NULL,

    is_read BOOLEAN NOT NULL DEFAULT 0,

    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY(farmer_id)
    REFERENCES farmers(id)
    ON DELETE CASCADE
);

CREATE INDEX idx_notifications_farmer_id
ON notifications(farmer_id);

CREATE INDEX idx_notifications_read
ON notifications(is_read);

CREATE TRIGGER update_claims_timestamp
AFTER UPDATE ON claims
FOR EACH ROW
BEGIN
    UPDATE claims
    SET updated_at = CURRENT_TIMESTAMP
    WHERE id = OLD.id;
END;


CREATE TRIGGER update_policy_change_requests_timestamp
AFTER UPDATE ON policy_change_requests
FOR EACH ROW
BEGIN
    UPDATE policy_change_requests
    SET updated_at = CURRENT_TIMESTAMP
    WHERE id = OLD.id;
END;


CREATE TRIGGER update_policy_cancellation_requests_timestamp
AFTER UPDATE ON policy_cancellation_requests
FOR EACH ROW
BEGIN
    UPDATE policy_cancellation_requests
    SET updated_at = CURRENT_TIMESTAMP
    WHERE id = OLD.id;
END;



CREATE TRIGGER update_profile_update_requests_timestamp
AFTER UPDATE ON profile_update_requests
FOR EACH ROW
BEGIN
    UPDATE profile_update_requests
    SET updated_at = CURRENT_TIMESTAMP
    WHERE id = OLD.id;
END;


