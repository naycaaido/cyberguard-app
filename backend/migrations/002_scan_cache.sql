-- Additive upgrade for installations created by the original 001 migration.
-- Old rows retain NULL public_id/expires_at and are not reusable cache entries.
-- New scans must supply a random public_id and expiry in the application.
SET @ddl = IF((SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'scans' AND column_name = 'public_id') = 0,
  'ALTER TABLE scans ADD COLUMN public_id CHAR(43) CHARACTER SET ascii COLLATE ascii_bin NULL', 'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;
SET @ddl = IF((SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'scans' AND column_name = 'expires_at') = 0,
  'ALTER TABLE scans ADD COLUMN expires_at TIMESTAMP NULL DEFAULT NULL', 'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;
SET @ddl = IF((SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'scans' AND column_name = 'external_analyzed_at') = 0,
  'ALTER TABLE scans ADD COLUMN external_analyzed_at TIMESTAMP NULL DEFAULT NULL', 'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;
SET @ddl = IF((SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'scans' AND index_name = 'scans_public_id_uidx') = 0,
  'CREATE UNIQUE INDEX scans_public_id_uidx ON scans (public_id)', 'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;
SET @ddl = IF((SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'scans' AND index_name = 'scans_website_expiry_idx') = 0,
  'CREATE INDEX scans_website_expiry_idx ON scans (website_id, expires_at)', 'SELECT 1');
PREPARE stmt FROM @ddl; EXECUTE stmt; DEALLOCATE PREPARE stmt;
