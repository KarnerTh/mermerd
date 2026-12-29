-- Test case for unique foreign keys (database specific indexes)
create unique index test_4_partial_index on test_4_unique_fk (partial_id) where plain_id is not null;
create unique index test_4_not_null_index on test_4_unique_fk (not_null_id) where not_null_id is not null;
create unique index test_4_include_index on test_4_unique_fk (include_id) include (plain_id);
