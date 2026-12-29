-- Same constraint name in multiple databases, but one foreign key is nullable and the other one is unique
create database tenant_1;
create database tenant_2;

create table tenant_1.users
(
    id int not null primary key
);

create table tenant_2.users
(
    id int not null primary key
);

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

-- Unique key and foreign key with the same name
create table tenant_1.profiles
(
    id      int not null primary key,
    user_id int,
    unique key profiles_user (user_id),
    constraint profiles_user foreign key (user_id) references tenant_1.users (id)
);
