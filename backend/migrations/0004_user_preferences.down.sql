-- Rollback: drops every saved preference. Readers fall back to their cookie / defaults.
DROP TABLE IF EXISTS user_preferences;
