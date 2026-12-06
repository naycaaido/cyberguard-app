-- Opaque base64url tokens are case-sensitive. This also upgrades the original
-- sessions table, whose default database collation could be case-insensitive.
-- Non-ASCII legacy tokens cause an error rather than intentional data removal.
ALTER TABLE sessions MODIFY token CHAR(43) CHARACTER SET ascii COLLATE ascii_bin NOT NULL;
