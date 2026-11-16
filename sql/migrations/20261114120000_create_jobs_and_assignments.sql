-- migrate:up

CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    required_technicians INTEGER NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,

    CONSTRAINT chk_job_latitude
        CHECK (latitude BETWEEN -90 AND 90),

    CONSTRAINT chk_job_longitude
        CHECK (longitude BETWEEN -180 AND 180),

    CONSTRAINT chk_job_required_technicians
        CHECK (required_technicians >= 1),

    CONSTRAINT chk_job_status
        CHECK (status IN ('PENDING', 'ASSIGNED', 'IN_PROGRESS', 'REASSIGNMENT_REQUIRED', 'COMPLETED', 'CANCELLED'))
);

CREATE TABLE assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL,
    technician_id UUID NOT NULL,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    released_at TIMESTAMPTZ,
    release_reason VARCHAR(30),

    CONSTRAINT fk_assignment_job
        FOREIGN KEY (job_id) REFERENCES jobs (id),

    CONSTRAINT fk_assignment_technician
        FOREIGN KEY (technician_id) REFERENCES technicians (id),

    CONSTRAINT chk_assignment_release_details
        CHECK ((released_at IS NULL AND release_reason IS NULL) OR (released_at IS NOT NULL AND release_reason IS NOT NULL)),

    CONSTRAINT chk_assignment_release_time
        CHECK (released_at IS NULL OR released_at >= assigned_at),

    CONSTRAINT chk_assignment_release_reason
        CHECK (release_reason IS NULL OR release_reason IN ('COMPLETED', 'CANCELLED', 'INTERRUPTED', 'REASSIGNED'))
);

CREATE UNIQUE INDEX uq_assignments_active_technician
    ON assignments (technician_id)
    WHERE released_at IS NULL;

CREATE INDEX idx_assignments_job_active
    ON assignments (job_id)
    WHERE released_at IS NULL;

CREATE INDEX idx_assignments_job_history
    ON assignments (job_id, assigned_at DESC);

CREATE INDEX idx_jobs_status_created
    ON jobs (status, created_at, id);

-- migrate:down

DROP TABLE assignments;
DROP TABLE jobs;
