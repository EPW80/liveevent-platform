-- Drop triggers
DROP TRIGGER IF EXISTS check_venue_section_capacity ON venue_sections;
DROP TRIGGER IF EXISTS update_venue_sections_updated_at ON venue_sections;
DROP TRIGGER IF EXISTS update_venues_updated_at ON venues;

-- Drop function
DROP FUNCTION IF EXISTS validate_venue_capacity();

-- Drop tables in reverse order
DROP TABLE IF EXISTS venue_seats;
DROP TABLE IF EXISTS venue_sections;
DROP TABLE IF EXISTS venues;
