-- migrate:up

CREATE TABLE technicians (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'AVAILABLE',
    accepting_jobs BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_technician_name
        CHECK (LENGTH(TRIM(name)) > 0),

    CONSTRAINT chk_technician_latitude
        CHECK (latitude BETWEEN -90 AND 90),

    CONSTRAINT chk_technician_longitude
        CHECK (longitude BETWEEN -180 AND 180),

    CONSTRAINT chk_technician_status
        CHECK (status IN ('AVAILABLE', 'BUSY', 'UNAVAILABLE'))
);

-- migrate:down

DROP TABLE technicians;

