CREATE TABLE IF NOT EXISTS staffs (
    id          BIGINT              GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username    VARCHAR(50)         UNIQUE NOT NULL,
    password    TEXT                NOT NULL,
    hospital    VARCHAR(50)         NOT NULL,
    created_at  TIMESTAMP           DEFAULT NOW()
);