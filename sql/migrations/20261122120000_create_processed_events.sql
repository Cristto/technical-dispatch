-- migrate:up

CREATE TABLE processed_events (
    topic VARCHAR(150) NOT NULL,
    event_id VARCHAR(255) NOT NULL,
    job_id UUID NOT NULL UNIQUE,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT pk_processed_events PRIMARY KEY (topic, event_id),
    CONSTRAINT fk_processed_events_job
        FOREIGN KEY (job_id) REFERENCES jobs (id)
);

-- migrate:down

DROP TABLE processed_events;
