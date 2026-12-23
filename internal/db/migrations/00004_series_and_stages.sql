-- +goose Up
-- The flag "the next instance was created" was also set when a series ended with the closed one, and then the series
-- did not go on after its end was moved. It is taken back where the series ends with the instance: by its count, by its
-- last date, or because no next instance is there before that date.
UPDATE actions AS closed SET is_next_created = 0
WHERE is_next_created = 1 AND recurrence IS NOT NULL AND (
    coalesce(recurrence ->> 'ends' = 'count' AND recurrence ->> 'occurrence' >= recurrence ->> 'count', 0)
    OR coalesce(recurrence ->> 'ends' = 'until' AND recurrence ->> 'until' <= date, 0)
    OR recurrence ->> 'ends' = 'until' AND NOT EXISTS (
        SELECT 1 FROM actions AS later
        WHERE later.user_id = closed.user_id AND later.id > closed.id
            AND later.recurrence ->> 'frequency' = closed.recurrence ->> 'frequency'
            AND later.recurrence ->> 'until' >= closed.recurrence ->> 'until'
            AND later.recurrence ->> 'occurrence' = closed.recurrence ->> 'occurrence' + 1
    )
);

-- The positions and the number of applications of a stage are read by the stage alone
CREATE INDEX applications_stage ON applications (status_id, position);

-- +goose Down
DROP INDEX applications_stage;
