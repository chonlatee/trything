create table "order" (
    id uuid primary key not null,
    customer_id  uuid not null,
    payment_id uuid not null,
    ship_address text not null,
    product_id uuid not null,
    updated_datetime timestamptz not null default now(),
    created_datetime timestamptz not null
);