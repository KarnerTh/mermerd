-- Test case for contained databases, where the metadata of the catalog and of the database have different collations
-- not supported by azure sql edge
-- filtered indexes require quoted identifiers, which are disabled by default in sqlcmd
set quoted_identifier on;
GO

exec sp_configure 'contained database authentication', 1;
reconfigure;
GO

create database mermerd_contained_test containment = partial;
GO

use mermerd_contained_test;
GO

create table test_contained_a
(
    id int not null primary key
);

create table test_contained_b
(
    id          int not null primary key,
    unique_id   int not null unique,
    not_null_id int,
    partial_id  int,
    foreign key (unique_id) references test_contained_a (id),
    foreign key (not_null_id) references test_contained_a (id),
    foreign key (partial_id) references test_contained_a (id)
);

create unique index test_contained_not_null_index on test_contained_b (not_null_id) where not_null_id is not null;
create unique index test_contained_partial_index on test_contained_b (partial_id) where id > 0;
