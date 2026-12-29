-- Test case for unique foreign keys (database specific indexes)
-- sqlite does not support included columns
create unique index test_4_partial_index on test_4_unique_fk (partial_id) where id > 0;
create unique index test_4_not_null_index on test_4_unique_fk (not_null_id) where not_null_id is not null;
create unique index test_4_include_index on test_4_unique_fk (include_id);
