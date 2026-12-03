-- Per-user tutorial preferences (node names, IPs, ports, ...), keyed by the
-- variable key declared in tutorial.yml. Anonymous readers keep theirs in a cookie.
CREATE TABLE user_preferences (
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    key        text        NOT NULL,
    value      text        NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, key),
    CONSTRAINT user_preferences_key_format CHECK (key ~ '^[a-z][a-z0-9_]{0,63}$'),
    CONSTRAINT user_preferences_value_length CHECK (char_length(value) BETWEEN 1 AND 64)
);
