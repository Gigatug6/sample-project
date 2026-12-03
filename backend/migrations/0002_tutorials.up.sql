CREATE TABLE tutorials (
    id         serial PRIMARY KEY,
    slug       text NOT NULL UNIQUE,
    title      text NOT NULL,
    summary    text NOT NULL DEFAULT '',
    category   text NOT NULL DEFAULT '',
    position   integer NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tutorial_steps (
    id          serial PRIMARY KEY,
    tutorial_id integer NOT NULL REFERENCES tutorials (id) ON DELETE CASCADE,
    position    integer NOT NULL,
    title       text NOT NULL,
    body_md     text NOT NULL,
    UNIQUE (tutorial_id, position)
);
