-- The agent's rating of a stored activity, and the feedback it wrote for the
-- runner. Separate from perceived_feel and perceived_rpe, which are the
-- runner's own answers from the FIT file and are never written here.
CREATE TABLE activity_ratings (
    activity_id INTEGER PRIMARY KEY,
    score       REAL NOT NULL,
    label       TEXT NOT NULL,
    feedback    TEXT NOT NULL,
    created_by  TEXT NOT NULL,
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);
