-- name: Customer_GetCustomerByID :one
select id, first_name, last_name, address, email, phone, updated_datetime, created_datetime from customer where id = $1;


-- name: Customer_GetAll :many
select id, first_name, last_name, address, email, phone, updated_datetime, created_datetime from customer offset $1 limit $2; 


-- name: Customer_CreateCustomer :exec
insert into customer (id, first_name, last_name, address, email, phone, updated_datetime, created_datetime) values ($1, $2, $3, $4, $5, $6, now(), now());

-- name: Customer_UpdateCustomer :exec
update customer set first_name = $2, last_name = $3, address = $4, email = $5, phone = $6, updated_datetime = now() where id = $1;