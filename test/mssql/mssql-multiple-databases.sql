-- Test case for https://github.com/KarnerTh/mermerd/issues/23
create table dbo.test_3_a
(
    id    int          not null primary key,
    title varchar(255) not null
);

GO

create schema other_db;

GO

create table other_db.test_3_b
(
    id    int          not null primary key,
    aid int,
    foreign key (aid) references dbo.test_3_a (id)
);

create table other_db.test_3_c
(
    id    int          not null primary key,
    title varchar(255) not null
);

GO

create schema tenant_1;

GO

create table tenant_1.users
(
    id int not null primary key
);

GO

create schema tenant_2;

GO

create table tenant_2.users
(
    id int not null primary key
);

-- Same constraint name in multiple schemas, but one foreign key is nullable and the other one is unique
create table tenant_1.comments
(
    id      int not null primary key,
    user_id int,
    constraint comments_user_fk foreign key (user_id) references tenant_1.users (id)
);

create table tenant_2.comments
(
    id      int not null primary key,
    user_id int not null unique,
    constraint comments_user_fk foreign key (user_id) references tenant_2.users (id)
);
