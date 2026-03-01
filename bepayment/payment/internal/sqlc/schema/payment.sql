create table payment (
    id uuid primary key not null,
    order_id uuid not null,
    customer_id uuid not null,
    payment_status varchar(20),
    payment_amount decimal(10, 2) not null,
    updated_datetime timestamptz not null default now(),
    created_datetime timestamptz not null
);