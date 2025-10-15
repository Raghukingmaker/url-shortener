-- Drop tables and indexes
DROP INDEX IF EXISTS idx_urls_short_code;
DROP INDEX IF EXISTS idx_urls_original_url;
DROP TABLE IF EXISTS urls;
DROP TABLE IF EXISTS rate_limits;