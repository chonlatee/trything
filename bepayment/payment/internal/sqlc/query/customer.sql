-- name: Customer_GetCustomerByID :one
select id, first_name, last_name, address, email, phone, updated_datetime, created_datetime from customer where id = $1;


-- name: Customer_GetAll :many
select id, first_name, last_name, address, email, phone, updated_datetime, created_datetime from customer offset $1 limit $2; 
