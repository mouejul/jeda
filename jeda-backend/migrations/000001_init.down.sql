DROP TRIGGER IF EXISTS trigger_update_place_rating ON contributions;
DROP FUNCTION IF EXISTS update_place_rating();

DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS user_locations;
DROP TABLE IF EXISTS lost_report_media;
DROP TABLE IF EXISTS lost_reports;
DROP TABLE IF EXISTS journey_places;
DROP TABLE IF EXISTS journeys;
DROP TABLE IF EXISTS contribution_media;
DROP TABLE IF EXISTS contributions;
DROP TABLE IF EXISTS place_atmosphere_tags;
DROP TABLE IF EXISTS places;
DROP TABLE IF EXISTS atmosphere_tags;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS follows;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS lost_report_status;
DROP TYPE IF EXISTS journey_status;
DROP TYPE IF EXISTS contribution_status;
DROP TYPE IF EXISTS place_status;

-- DROP EXTENSION IF EXISTS postgis;
-- DROP EXTENSION IF EXISTS "pgcrypto";
