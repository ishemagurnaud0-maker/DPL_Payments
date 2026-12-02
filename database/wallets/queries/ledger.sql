
-- Name : CreateTransaction :one

INSERT INTO transactions(description)
VALUES ($1)
RETURNING *;

-- name : Get a Transaction :one
SELECT * FROM transactions 
WHERE id = $1;

-- name: Create an entry
INSERT INTO entries (transaction_id, account_id, direction,amount, currency)
VALUES ($1, $2, $3, $4)
RETURNING *;


-- name : List Entries 
SELECT * FROM  entries 
WHERE account_id = @account_id
AND id < @before_id
ORDER BY id DESC
LIMIT @page_size;




