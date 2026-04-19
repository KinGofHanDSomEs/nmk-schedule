CREATE TABLE IF NOT EXISTS schedule (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    "date" DATE NOT NULL,
    group_id INT NOT NULL,
    number SMALLINT NOT NULL,
    subgroup SMALLINT NOT NULL DEFAULT 1,
    subject VARCHAR(100) NOT NULL,
    cabinet VARCHAR(20),
    teacher VARCHAR(50),
    updated_at TIMESTAMP NOT NULL,
    CONSTRAINT fk_schedule_group_id FOREIGN KEY (group_id) REFERENCES "groups"(id)
);