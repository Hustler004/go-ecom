-- name: ListProducts :many
SELECT * FROM PRODUCTS;

-- name: GetProductById :one
SELECT * FROM PRODUCTS WHERE id=$1;