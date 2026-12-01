# Go + PostgreSQL: Beginner Order Management Project

This project teaches the basics of connecting a Go program to PostgreSQL and performing CRUD operations on orders.

It is intentionally small. The aim is to understand the database concepts before adding APIs, authentication, frameworks, or complicated application structure.

## 1. What are we building?

We are building a small program that can:

1. Create an order.
2. Find an order using its ID.
3. Get all orders.
4. Update an order.
5. Mark an order as paid.
6. Delete an order.

The program stores orders in PostgreSQL. That means the orders remain saved even after the Go program stops.

## 2. What is a database?

Imagine that you run a shop. Every day, customers place orders.

You need to remember information such as:

- What was ordered?
- What was its price?
- Has the customer paid?
- When was the order created?

You could write this information in a notebook or spreadsheet. But as your shop grows, that becomes difficult to manage.

A **database** is an organized place where an application can store, find, change, and delete information.

In this project, PostgreSQL is our database system.

A database is useful because it:
- Stores information after the application closes.
- Allows us to search for specific information.
- Can manage large amounts of data.
- Helps multiple application users work with shared information.
- Provides tools for controlling access and protecting data.

## 3. What is PostgreSQL?

PostgreSQL (often called Postgres) is a database management system.

A database management system is software that manages databases.

Our Go program asks PostgreSQL to save or retrieve information. PostgreSQL performs that work and sends the result back.

Think of it this way:

- Go is the person asking for information.
- PostgreSQL is the system managing the information.
- The database is where the information is organized and stored.

PostgreSQL must be installed and running before this program can connect to it.

## 4. What is a database versus a table?

These two words are not the same.

### Database

A database is a container that holds related information and database objects.

For this project, our database is named:

```text
orderdb
```

### Table

A table is an object inside a database that stores information in rows and columns.

Our table is named:

```text
orders
```

Think about a spreadsheet:

| id | description | price | is_paid |
|---:|---|---:|---|
| 1 | Keyboard | 1200.00 | true |
| 2 | Mouse | 500.00 | false |
| 3 | Monitor | 8500.00 | false |

This is a simplified view of our `orders` table.

- A **column** describes one kind of information, such as `price`.
- A **row** represents one complete order.
- A **cell** contains one value, such as `1200.00`.

The database is `orderdb`; the table inside it is `orders`.

## 5. What is SQL?

SQL stands for Structured Query Language.

It is the language we use to communicate with relational databases such as PostgreSQL.

Examples:

```sql
-- Add a new row.
INSERT INTO orders (description, price)
VALUES ('Keyboard', 1200.00);

-- Read rows.
SELECT * FROM orders;

-- Change an existing row.
UPDATE orders
SET price = 1300.00
WHERE id = 1;

-- Delete a row.
DELETE FROM orders
WHERE id = 1;
```

SQL is not Go. It is a separate language, and our Go program sends SQL commands to PostgreSQL.

## 6. What is CRUD?

CRUD describes the four basic operations that most applications perform on stored data.

| Letter | Operation | Meaning | SQL command |
|---|---|---|---|
| C | Create | Add new information | INSERT |
| R | Read | Get existing information | SELECT |
| U | Update | Change existing information | UPDATE |
| D | Delete | Remove information | DELETE |

Our project implements all four.

It also includes a specific business operation: marking an order as paid.

## 7. Understanding our Order struct

In Go, a `struct` groups related fields together.

```go
type Order struct {
    ID          int       `json:"id"`
    Description string    `json:"description"`
    Price       float64   `json:"price"`
    IsPaid      bool      `json:"is_paid"`
    CreatedAt   time.Time `json:"created_at"`
}
```

Imagine that one order needs five pieces of information.

| Go field | Go type | What it means |
|---|---|---|
| ID | int | Unique order number |
| Description | string | Name or description of the order |
| Price | float64 | Order price |
| IsPaid | bool | Whether payment has been received |
| CreatedAt | time.Time | Date and time the order was created |

### What is a Go type?

A type tells Go what kind of value a variable can hold.

- `int`: whole numbers, such as `10`.
- `string`: text, such as `"Keyboard"`.
- `float64`: numbers with decimal values, such as `499.50`.
- `bool`: either `true` or `false`.
- `time.Time`: a date and time.

### What are the json tags?

For example:

```go
Description string `json:"description"`
```

The text `json:"description"` is a struct tag.

It tells Go JSON-related tools that this field should be represented using the JSON key `description`.

We are not building a JSON API in this project yet. The tags are included because Go applications commonly expose data through APIs later.

### How does the struct relate to the table?

The Go struct represents an order inside our Go program.

The PostgreSQL table stores that order permanently.

The fields are deliberately similar, which makes it easier to transfer values between Go and PostgreSQL.

They are related, but they are not the same thing: one is a Go data structure, and the other is a database table.

## 8. Understanding the table creation SQL

Our program runs this SQL:

```sql
CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    description TEXT NOT NULL,
    price DOUBLE PRECISION NOT NULL,
    is_paid BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

Let's understand every part.

### `CREATE TABLE`

Tells PostgreSQL to create a new table.

### `IF NOT EXISTS`

If the table already exists, PostgreSQL does not create another one.

This lets us run our program repeatedly without getting an error just because the table was created earlier.

### `id SERIAL PRIMARY KEY`

- `id` is the column name.
- `SERIAL` automatically generates an increasing number when a new row is inserted.
- `PRIMARY KEY` means this column uniquely identifies each row.

For example, one order might have ID 1 and another might have ID 2.

We use the ID to find, update, or delete a particular order.

### `description TEXT NOT NULL`

- `TEXT` stores text.
- `NOT NULL` means the column cannot be left as SQL `NULL`.

### `price DOUBLE PRECISION NOT NULL`

Stores a floating-point number.

For a beginner project, this is easy to understand. However, floating-point types are not ideal for financial calculations because some decimal values cannot be represented exactly in binary.

In a production payment system, prefer an integer number of the smallest currency unit (for example, paise) or a suitable decimal/numeric approach.

### `is_paid BOOLEAN NOT NULL DEFAULT FALSE`

- `BOOLEAN` stores `TRUE` or `FALSE`.
- `DEFAULT FALSE` means a new order starts as unpaid unless we explicitly change it.

### `created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP`

Stores the date and time when the order was created.

PostgreSQL automatically fills this value because of `DEFAULT CURRENT_TIMESTAMP`.

## 9. What is a database driver?

Go's standard library provides a package called `database/sql`.

It gives us a common way to work with databases, but it does not itself know how to speak PostgreSQL's network protocol.

A **database driver** provides that database-specific communication.

We use:

```go
"github.com/lib/pq"
```

This is the PostgreSQL driver.

We also import:

```go
"database/sql"
```

The relationship is:

- `database/sql` provides the common Go interface.
- `lib/pq` provides PostgreSQL-specific driver functionality.
- PostgreSQL receives and executes the SQL commands.

## 10. What is a connection string?

A connection string tells Go how to find and log in to a database.

For example:

```text
host=localhost port=5432 user=postgres password=postgres dbname=orderdb sslmode=disable
```

Meaning:

| Setting | Meaning |
|---|---|
| host | The computer running PostgreSQL |
| port | The network port PostgreSQL listens on |
| user | PostgreSQL username |
| password | Password for that user |
| dbname | Database we want to use |
| sslmode | SSL connection setting |

`localhost` means PostgreSQL is running on the same computer as the Go program.

`5432` is PostgreSQL's common default port.

The values in `main.go` are examples. Change them to match your local PostgreSQL installation.

**Security note:** `sslmode=disable` is suitable only for a simple local learning setup. Use appropriate TLS settings in production. Never commit real passwords to source control.

## 11. Why does the program connect to `postgres` first?

Our target database is named `orderdb`.

But what if `orderdb` does not exist yet?

We cannot connect to a database before it has been created.

So the program follows this order:

1. Connect to PostgreSQL's existing `postgres` database.
2. Run `CREATE DATABASE orderdb`.
3. If the database already exists, continue.
4. Connect to `orderdb`.
5. Create the `orders` table if it does not exist.

This is why `ConnectDB()` has two connection strings.

A PostgreSQL database user needs permission to create databases for the automatic database-creation step to work.

## 12. What are `sql.DB`, `sql.Open`, and `Ping`?

### `sql.DB`

```go
var DB *sql.DB
```

This variable represents a database connection pool.

It is not necessarily one single permanent network connection. It manages connections and reuses them when needed.

### `sql.Open`

```go
DB, err = sql.Open("postgres", connectionString)
```

Creates the Go database handle using the registered PostgreSQL driver.

An important detail: `sql.Open` does not necessarily establish a network connection immediately.

### `Ping`

```go
err := DB.Ping()
```

Checks whether the database can actually be reached.

That is why we use both `sql.Open` and `Ping`.

### Connection pool settings

```go
DB.SetMaxOpenConns(25)
DB.SetMaxIdleConns(5)
DB.SetConnMaxLifetime(5 * time.Minute)
```

- Maximum open connections: at most 25.
- Maximum idle connections: keep up to 5 unused connections available.
- Maximum connection lifetime: recycle connections after 5 minutes.

These are example settings, not universal best values.

### `defer DB.Close()`

`defer` schedules a function call to run when the surrounding function finishes.

We close the pool when the application is shutting down so resources can be released.

## 13. What are `Exec`, `Query`, `QueryRow`, and `Scan`?

These are some of the most important functions in this project.

### `Exec`

```go
_, err := DB.Exec(query)
```

Use `Exec` for statements that do not need to return rows.

Examples:
- CREATE TABLE
- DELETE
- Some UPDATE operations
- INSERT when you do not need returned values

`Exec` returns a result object and an error.

### `QueryRow`

```go
err := DB.QueryRow(query, id).Scan(&order.ID)
```

Use `QueryRow` when you expect one row.

Examples:
- Find one order using its ID.
- Insert one order and return the saved record.
- Update one order and return the updated record.

### `Query`

```go
rows, err := DB.Query(query)
```

Use `Query` when a query may return multiple rows.

For example, getting all orders.

### `Scan`

`Scan` copies values returned from PostgreSQL into Go variables.

Example:

```go
var order Order

err := DB.QueryRow(query, id).Scan(
    &order.ID,
    &order.Description,
    &order.Price,
    &order.IsPaid,
    &order.CreatedAt,
)
```

The `&` means we are passing a pointer to the variable.

That allows `Scan` to put the database value into the variable.

The order of columns in `SELECT` and the order of variables in `Scan` must match.

## 14. Why do we use `$1`, `$2`, and `$3`?

Look at this query:

```sql
INSERT INTO orders (description, price)
VALUES ($1, $2);
```

And the Go code:

```go
DB.Exec(query, order.Description, order.Price)
```

`$1` is replaced by the first supplied value.

`$2` is replaced by the second supplied value.

These are called parameter placeholders.

They are important because they keep data separate from SQL instructions.

Do not build SQL by joining untrusted user input into the query string. Parameterized queries help prevent SQL injection.

PostgreSQL uses `$1`, `$2`, and similar placeholders with the `lib/pq` driver.

## 15. Understanding each CRUD function

### A. Create an order

Function:

```go
Create(order Order)
```

SQL:

```sql
INSERT INTO orders (description, price)
VALUES ($1, $2)
RETURNING id, description, price, is_paid, created_at;
```

`INSERT` adds a new row.

`RETURNING` asks PostgreSQL to send the newly saved values back.

Why do we use `RETURNING`?

Because PostgreSQL generates the ID and creation time. We want those values in our Go `Order` object.

### B. Get an order by ID

Function:

```go
GetOrderByID(id int)
```

SQL:

```sql
SELECT id, description, price, is_paid, created_at
FROM orders
WHERE id = $1;
```

- `SELECT` reads data.
- `FROM orders` says which table to read.
- `WHERE id = $1` selects only the matching order.

Without `WHERE`, we could get every row in the table.

### C. Get all orders

Function:

```go
GetAllOrders()
```

SQL:

```sql
SELECT id, description, price, is_paid, created_at
FROM orders
ORDER BY id;
```

This returns multiple rows.

That is why we use `DB.Query()` and loop through `rows.Next()`.

Each time `rows.Next()` returns true, another row is available to read.

We use `rows.Scan()` to copy that row into an `Order` value.

We also use `defer rows.Close()` to close the result set when finished.

### D. Update an order

Function:

```go
UpdateOrder(order Order)
```

SQL:

```sql
UPDATE orders
SET description = $1, price = $2
WHERE id = $3
RETURNING id, description, price, is_paid, created_at;
```

- `UPDATE orders` identifies the table.
- `SET` identifies the columns to change.
- `WHERE` identifies the row to change.
- `RETURNING` gives us the updated row.

Be careful: an UPDATE without a suitable WHERE condition can change every row in the table.

### E. Mark an order as paid

Function:

```go
MarkOrderPaid(id int)
```

SQL:

```sql
UPDATE orders
SET is_paid = TRUE
WHERE id = $1
RETURNING id, description, price, is_paid, created_at;
```

This is a specific business operation.

It changes the payment status of one order without requiring the caller to update the whole order object.

### F. Delete an order

Function:

```go
DeleteOrder(id int)
```

SQL:

```sql
DELETE FROM orders
WHERE id = $1;
```

This permanently removes the matching row.

The function also calls `RowsAffected()` to check whether a row was actually deleted.

For real business systems, consider whether you should permanently delete records or instead add a status such as `cancelled`.

## 16. What are errors in Go?

Go functions commonly return an error as one of their return values.

Example:

```go
order, err := Create(newOrder)

if err != nil {
    log.Fatal(err)
}
```

This means:

1. Try to create the order.
2. If an error occurred, handle it.
3. Otherwise, use the returned order.

Go does not usually handle errors by throwing exceptions like some other languages.

Instead, functions return errors and the caller decides what to do.

### What is `sql.ErrNoRows`?

Suppose we search for order ID 1000, but that order does not exist.

The query itself may be valid. There is simply no matching row.

`QueryRow().Scan()` returns `sql.ErrNoRows` in that situation.

We check for it so the caller gets a useful message rather than an unclear database error.

### What does `%w` mean?

Example:

```go
return fmt.Errorf("get order: %w", err)
```

This adds context to an error while preserving the original error for inspection with tools such as `errors.Is`.

## 17. Why is the global `DB` variable used?

We create the database pool once in `ConnectDB()`.

Then functions such as `Create`, `GetOrderByID`, and `DeleteOrder` can reuse it.

For this small learning project, a global variable keeps the code easy to follow.

In larger applications, it is generally better to pass the database handle into a repository or store structure. That makes the code easier to test and reduces hidden dependencies.

## 18. Project setup

### Requirements

Install:

1. Go.
2. PostgreSQL.
3. A PostgreSQL user that can connect and create databases.

Check your Go installation:

```bash
go version
```

Check that PostgreSQL is running and that you know the connection details.

### Create the project folder

```bash
mkdir go-postgres-orders
cd go-postgres-orders
```

Place `main.go` in this folder.

### Initialize the Go module

```bash
go mod init go-postgres-orders
```

A Go module identifies your project and manages its dependencies.

### Install the PostgreSQL driver

```bash
go get github.com/lib/pq
```

This downloads the driver and records the dependency in your Go module files.

### Run the program

```bash
go run .
```

The first run will:

1. Connect to the PostgreSQL `postgres` database.
2. Create `orderdb` if it does not exist.
3. Connect to `orderdb`.
4. Create the `orders` table if it does not exist.
5. Create an example order.
6. Read the order.
7. Update the order.
8. Mark it as paid.
9. Read all orders.
10. Delete the example order.

The example deletes the order at the end to demonstrate the DELETE operation. Remove that final section in `main()` if you want the example record to remain saved.

## 19. How can I check the data directly in PostgreSQL?

You can use `psql` or a graphical tool such as pgAdmin.

Connect to the database:

```bash
psql -U postgres -d orderdb
```

See the tables:

```sql
\dt
```

See the columns:

```sql
\d orders
```

Read all orders:

```sql
SELECT * FROM orders;
```

Find one order:

```sql
SELECT * FROM orders WHERE id = 1;
```

Mark an order as paid:

```sql
UPDATE orders SET is_paid = TRUE WHERE id = 1;
```

Delete an order:

```sql
DELETE FROM orders WHERE id = 1;
```

## 20. Important things to remember

1. Go and PostgreSQL are two separate systems.
2. Go uses a driver to communicate with PostgreSQL.
3. A database contains tables.
4. A table contains rows and columns.
5. A Go struct represents data in the Go application.
6. SQL is the language used to work with PostgreSQL.
7. CRUD means Create, Read, Update, and Delete.
8. `Exec` is for statements where you do not need returned rows.
9. `QueryRow` is for one expected row.
10. `Query` is for multiple rows.
11. `Scan` copies database values into Go variables.
12. Parameterized queries help protect against SQL injection.
13. Always handle errors.
14. Close database result rows and the connection pool when finished.

## 21. Suggested learning exercises

Try these one at a time:

- [ ] Change the example order description.
- [ ] Create two or three orders.
- [ ] Find an order that does not exist and observe the error.
- [ ] Change only the price of an order.
- [ ] Mark two different orders as paid.
- [ ] Remove the delete operation from `main()` and check that orders remain in PostgreSQL after the program exits.
- [ ] Add a `customer_name` field to the Go struct and the SQL table.
- [ ] Write a `GetUnpaidOrders()` function using `WHERE is_paid = FALSE`.

Do not rush into frameworks or APIs. First understand how Go communicates with the database and how each SQL operation works.

---

## Final mental picture

```text
                GO APPLICATION
                      |
                      |
                database/sql
                      |
                      |
               PostgreSQL Driver
                   (lib/pq)
                      |
                      |
                 POSTGRESQL
                      |
                      |
                  DATABASE
                   orderdb
                      |
                      |
                    TABLE
                    orders
                      |
             -------------------
             |        |        |
            Row 1    Row 2    Row 3
             |        |        |
           Order    Order    Order
```

When you call `Create()`, Go sends an INSERT query to PostgreSQL.

When you call `GetOrderByID()`, Go sends a SELECT query.

When you call `UpdateOrder()`, Go sends an UPDATE query.

When you call `DeleteOrder()`, Go sends a DELETE query.

That is the basic foundation of database programming in Go.
#   l e a r n i n g _ p o s t g r e s  
 