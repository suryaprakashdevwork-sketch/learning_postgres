package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	// Importing pq registers the PostgreSQL driver with database/sql.
	// We use the pq package name below to recognize a "database already exists" error.
	"github.com/lib/pq"
)

// These constants contain the information Go needs to connect to PostgreSQL.
//
// In a real application, do not keep passwords in source code.
// Read them from environment variables or a secret manager instead.
const (
	DBHost     = "localhost"
	DBPort     = "5432"
	DBUser     = "postgres"
	DBPassword = "postgres"
	DBName     = "orderdb"
)

// DB is the connection pool used by the rest of this program.
//
// A connection pool manages database connections for us. We usually create
// one pool when the application starts and reuse it for all database work.
var DB *sql.DB

// Order represents one order in our application.
//
// The fields in this Go struct correspond to columns in the PostgreSQL table.
// We keep this model small so it is easy to understand.
type Order struct {
	ID          int       `json:"id"`          // Unique number for this order.
	Description string    `json:"description"` // What the customer ordered.
	Price       float64   `json:"price"`       // Price of the order.
	IsPaid      bool      `json:"is_paid"`     // Has the customer paid?
	CreatedAt   time.Time `json:"created_at"`  // When the row was created.
}

// main is where a Go program starts running.
func main() {
	// Step 1: Connect to PostgreSQL and prepare the database/table.
	if err := ConnectDB(); err != nil {
		log.Fatal(err)
	}
	// Close the connection pool when main finishes.
	defer DB.Close()

	// The following operations are examples. Run the program to see each
	// operation work. The data is stored in PostgreSQL, so it remains there
	// after the program exits.

	// Step 2: Add a new order.
	newOrder := Order{
		Description: "A beginner's first order",
		Price:       499.50,
	}

	createdOrder, err := Create(newOrder)
	if err != nil {
		log.Fatal("Could not create order:", err)
	}
	fmt.Printf("Created order: %+v\n\n", createdOrder)

	// Step 3: Find one order using its ID.
	foundOrder, err := GetOrderByID(createdOrder.ID)
	if err != nil {
		log.Fatal("Could not get order:", err)
	}
	fmt.Printf("Found order: %+v\n\n", foundOrder)

	// Step 4: Change the description and price of the order.
	createdOrder.Description = "Updated beginner order"
	createdOrder.Price = 599.00

	updatedOrder, err := UpdateOrder(createdOrder)
	if err != nil {
		log.Fatal("Could not update order:", err)
	}
	fmt.Printf("Updated order: %+v\n\n", updatedOrder)

	// Step 5: Mark the order as paid.
	paidOrder, err := MarkOrderPaid(createdOrder.ID)
	if err != nil {
		log.Fatal("Could not mark order as paid:", err)
	}
	fmt.Printf("Paid order: %+v\n\n", paidOrder)

	// Step 6: Display every order in the table.
	allOrders, err := GetAllOrders()
	if err != nil {
		log.Fatal("Could not get all orders:", err)
	}
	fmt.Println("All orders:")
	for _, order := range allOrders {
		fmt.Printf("%+v\n", order)
	}

	// Step 7: Delete the example order.
	// This is included to demonstrate DELETE. Remove this block if you want
	// the example order to remain in your database after the program runs.
	if err := DeleteOrder(createdOrder.ID); err != nil {
		log.Fatal("Could not delete order:", err)
	}
	fmt.Printf("\nOrder %d deleted successfully.\n", createdOrder.ID)
}

// ConnectDB creates the database if it does not exist, connects to it,
// and creates the orders table if that table does not exist.
func ConnectDB() error {
	// PostgreSQL cannot create a database while connected to that same
	// database. So first connect to PostgreSQL's built-in "postgres" database.
	adminConnectionString := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=postgres sslmode=disable",
		DBHost, DBPort, DBUser, DBPassword,
	)

	adminDB, err := sql.Open("postgres", adminConnectionString)
	if err != nil {
		return fmt.Errorf("open PostgreSQL admin connection: %w", err)
	}
	defer adminDB.Close()

	// Ping checks whether PostgreSQL can actually be reached.
	if err := adminDB.Ping(); err != nil {
		return fmt.Errorf("PostgreSQL is not reachable: %w", err)
	}

	// Create the application database.
	// CREATE DATABASE cannot be run inside a transaction.
	_, err = adminDB.Exec("CREATE DATABASE " + DBName)
	if err != nil {
		// PostgreSQL error code 42P04 means "duplicate_database".
		// That is okay: it means the database was already created earlier.
		if pqErr, ok := err.(*pq.Error); !ok || pqErr.Code != "42P04" {
			return fmt.Errorf("create database: %w", err)
		}
	}

	// Now connect to our own application database: orderdb.
	appConnectionString := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		DBHost, DBPort, DBUser, DBPassword, DBName,
	)

	DB, err = sql.Open("postgres", appConnectionString)
	if err != nil {
		return fmt.Errorf("open application database: %w", err)
	}

	// Configure the connection pool.
	DB.SetMaxOpenConns(25)                 // At most 25 open connections.
	DB.SetMaxIdleConns(5)                  // Keep up to 5 unused connections ready.
	DB.SetConnMaxLifetime(5 * time.Minute) // Recycle connections after 5 minutes.

	// sql.Open does not necessarily connect immediately. Ping verifies
	// that the application database is reachable.
	if err := DB.Ping(); err != nil {
		DB.Close()
		return fmt.Errorf("application database is not reachable: %w", err)
	}

	// Create the table that stores orders.
	if err := CreateOrdersTable(); err != nil {
		DB.Close()
		return err
	}

	log.Println("PostgreSQL connected successfully!")
	return nil
}

// CreateOrdersTable creates a table named "orders" if it does not already exist.
//
// A table is like a spreadsheet: it has columns, and each saved record is a row.
// The table's columns match the fields in our Order struct.
func CreateOrdersTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS orders (
			id SERIAL PRIMARY KEY,
			description TEXT NOT NULL,
			price DOUBLE PRECISION NOT NULL,
			is_paid BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`

	// Exec is used for SQL statements that do not need to return rows.
	_, err := DB.Exec(query)
	if err != nil {
		return fmt.Errorf("create orders table: %w", err)
	}

	log.Println("Orders table is ready!")
	return nil
}

// Create inserts a new order into the database and returns the saved order.
func Create(order Order) (Order, error) {
	if order.Description == "" {
		return Order{}, errors.New("order description cannot be empty")
	}

	// $1 and $2 are placeholders. The actual values are supplied separately.
	// This is safer than joining user input directly into the SQL string.
	query := `
		INSERT INTO orders (description, price)
		VALUES ($1, $2)
		RETURNING id, description, price, is_paid, created_at;
	`

	// QueryRow runs a query expected to return one row.
	// Scan copies the returned column values into our Go variables.
	err := DB.QueryRow(query, order.Description, order.Price).Scan(
		&order.ID,
		&order.Description,
		&order.Price,
		&order.IsPaid,
		&order.CreatedAt,
	)
	if err != nil {
		return Order{}, fmt.Errorf("insert order: %w", err)
	}

	return order, nil
}

// GetOrderByID finds one order using its unique ID.
func GetOrderByID(id int) (Order, error) {
	var order Order

	query := `
		SELECT id, description, price, is_paid, created_at
		FROM orders
		WHERE id = $1;
	`

	err := DB.QueryRow(query, id).Scan(
		&order.ID,
		&order.Description,
		&order.Price,
		&order.IsPaid,
		&order.CreatedAt,
	)
	if err != nil {
		// sql.ErrNoRows means the query worked, but no matching order existed.
		if errors.Is(err, sql.ErrNoRows) {
			return Order{}, fmt.Errorf("order with ID %d was not found", id)
		}
		return Order{}, fmt.Errorf("get order: %w", err)
	}

	return order, nil
}

// GetAllOrders reads every order from the table.
func GetAllOrders() ([]Order, error) {
	query := `
		SELECT id, description, price, is_paid, created_at
		FROM orders
		ORDER BY id;
	`

	// Query is used when a SQL statement can return multiple rows.
	rows, err := DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("get all orders: %w", err)
	}
	defer rows.Close() // Always close rows when finished reading them.

	var orders []Order

	for rows.Next() {
		var order Order

		// Read the current row into an Order value.
		if err := rows.Scan(
			&order.ID,
			&order.Description,
			&order.Price,
			&order.IsPaid,
			&order.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("read order row: %w", err)
		}

		orders = append(orders, order)
	}

	// rows.Next() can stop because of an error, so check rows.Err().
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order rows: %w", err)
	}

	return orders, nil
}

// UpdateOrder changes the description and price of an existing order.
// It returns the updated order. The ID tells PostgreSQL which row to change.
func UpdateOrder(order Order) (Order, error) {
	if order.Description == "" {
		return Order{}, errors.New("order description cannot be empty")
	}

	query := `
		UPDATE orders
		SET description = $1, price = $2
		WHERE id = $3
		RETURNING id, description, price, is_paid, created_at;
	`

	err := DB.QueryRow(query, order.Description, order.Price, order.ID).Scan(
		&order.ID,
		&order.Description,
		&order.Price,
		&order.IsPaid,
		&order.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Order{}, fmt.Errorf("cannot update: order with ID %d was not found", order.ID)
		}
		return Order{}, fmt.Errorf("update order: %w", err)
	}

	return order, nil
}

// MarkOrderPaid changes is_paid to TRUE for the order with the given ID.
func MarkOrderPaid(id int) (Order, error) {
	query := `
		UPDATE orders
		SET is_paid = TRUE
		WHERE id = $1
		RETURNING id, description, price, is_paid, created_at;
	`

	var order Order
	err := DB.QueryRow(query, id).Scan(
		&order.ID,
		&order.Description,
		&order.Price,
		&order.IsPaid,
		&order.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Order{}, fmt.Errorf("cannot mark as paid: order with ID %d was not found", id)
		}
		return Order{}, fmt.Errorf("mark order as paid: %w", err)
	}

	return order, nil
}

// DeleteOrder permanently deletes the order with the given ID.
func DeleteOrder(id int) error {
	query := `DELETE FROM orders WHERE id = $1;`

	result, err := DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete order: %w", err)
	}

	// RowsAffected tells us how many rows were deleted.
	rowsDeleted, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted rows: %w", err)
	}

	if rowsDeleted == 0 {
		return fmt.Errorf("cannot delete: order with ID %d was not found", id)
	}

	return nil
}
