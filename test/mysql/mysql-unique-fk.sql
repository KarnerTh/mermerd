-- Test case for unique foreign keys (database specific indexes)
-- mysql supports neither partial indexes nor included columns
create unique index test_4_not_null_index on test_4_unique_fk (not_null_id);
create unique index test_4_include_index on test_4_unique_fk (include_id);
