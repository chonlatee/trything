create table product (
    id uuid primary key not null,
    name text not null,
    description text not null,
    amount int not null,
    status varchar(10) not null,
    updated_datetime timestamptz not null default now(),
    created_datetime timestamptz not null
);