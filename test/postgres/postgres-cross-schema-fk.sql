-- Minimal test case for cross-schema FK bug
-- Bug: GetConstraints() fails when multiple schemas have identically-named constraints
-- Reproducer: Two schemas both have "users_pkey", cross-schema FK between them

create schema tenant_1;
create table tenant_1.users
(
    id int constraint users_pkey primary key
);

create schema tenant_2;
create table tenant_2.users
(
    id int constraint users_pkey primary key
);


create table tenant_2.posts
(
    id         int primary key,
    author_id  int references tenant_1.users(id)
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
