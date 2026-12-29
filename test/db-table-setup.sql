create table article
(
    id    int          not null primary key,
    title varchar(255) not null,
    subtitle varchar(255)
);

create table article_detail
(
    id         int       not null primary key,
    created_at timestamp not null,
    foreign key (id) references article (id)
);

create table article_comment
(
    id         int          not null primary key,
    article_id int          not null,
    comment    varchar(255) not null,
    foreign key (article_id) references article (id)
);

create table label
(
    id    int          not null primary key,
    label varchar(255) not null unique
);

create table article_label
(
    article_id int not null,
    label_id   int not null,
    foreign key (article_id) references article (id),
    foreign key (label_id) references label (id),
    primary key (article_id, label_id)
);

-- Test case for https://github.com/KarnerTh/mermerd/issues/8
create table test_1_a
(
    id  int not null,
    xid int not null,
    primary key (id, xid)
);

create table test_1_b
(
    aid int not null,
    bid int not null,
    primary key (aid, bid),
    foreign key (aid, bid) references test_1_a (id, xid)
);


-- Test cases for nullable foreign keys
create table test_nullable_fk
(
    id         int not null primary key,
    article_id int not null,
    label_id   int,
    foreign key (article_id) references article (id),
    foreign key (label_id) references label (id)
);

create table test_nullable_composite_fk
(
    id         int not null,
    xid        int not null,
    parent_xid int,
    primary key (id, xid),
    foreign key (id, parent_xid) references test_1_a (id, xid)
);


-- Test case for unique foreign keys
create table test_4_unique_fk
(
    id            int not null primary key,
    constraint_id int unique,
    index_id      int not null,
    first_id      int not null,
    second_id     int not null,
    plain_id      int not null,
    partial_id    int,
    not_null_id   int,
    include_id    int not null,
    unique (first_id, second_id),
    foreign key (constraint_id) references article (id),
    foreign key (index_id) references article (id),
    foreign key (first_id) references article (id),
    foreign key (second_id) references article (id),
    foreign key (plain_id) references article (id),
    foreign key (partial_id) references article (id),
    foreign key (not_null_id) references article (id),
    foreign key (include_id) references article (id)
);

create unique index test_4_unique_index on test_4_unique_fk (index_id);
create index test_4_plain_index on test_4_unique_fk (plain_id);
