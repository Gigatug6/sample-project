-- Variables a tutorial lets the reader customise (node names, IPs, ...).
-- Only the definitions live here; the reader's values stay in a browser cookie.
ALTER TABLE tutorials ADD COLUMN variables jsonb NOT NULL DEFAULT '[]'::jsonb;
