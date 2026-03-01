create table customer (
    id uuid primary key not null,
    first_name varchar(100) not null,
    last_name varchar(100),
    address text not null,
    email varchar(100),
    phone varchar(50),
    updated_datetime timestamptz not null default now(),
    created_datetime timestamptz not null
);