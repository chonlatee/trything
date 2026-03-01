-- name: Customer_GetCustomerByID :one
select id, first_name, last_name, address, email, phone, updated_datetime, created_datetime from customer where id = $1;


-- name: Customer_GetAll :many
select id, first_name, last_name, address, email, phone, updated_datetime, created_datetime from customer offset $1 limit $2; 


-- name: Customer_CreateCustomer :exec
insert into customer (id, first_name, last_name, address, email, phone, updated_datetime, created_datetime) values ($1, $2, $3, $4, $5, $6, $7, now(), now())

-- name: Customer_UpdateCustomer :exec
update customer set first_name = $1, last_name = $2, address = $3, email = $4, phone = $5, updated_datetime = now()