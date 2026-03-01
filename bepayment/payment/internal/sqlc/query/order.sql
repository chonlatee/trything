-- name: Order_GetOrderByID :one
select id, customer_id, payment_id, ship_address, product_id, updated_datetime, created_datetime from "order" where id = $1;


-- name: Order_GetOrderByCustomerID :many
select id, customer_id, payment_id, ship_address, product_id, updated_datetime, created_datetime from "order" where customer_id = $1;


-- name: Order_GetAll :many
select id, customer_id, payment_id, ship_address, product_id, updated_datetime, created_datetime from "order" offset $1 limit $2;