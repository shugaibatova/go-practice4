package main

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type User struct {
	ID      int     `db:"id"`
	Name    string  `db:"name"`
	Email   string  `db:"email"`
	Balance float64 `db:"balance"`
}

func InsertUser(db *sqlx.DB, user User) error {
	_, err := db.NamedExec(`INSERT INTO users (name, email, balance) VALUES (:name, :email, :balance)`, user)
	return err
}
func GetAllUsers(db *sqlx.DB) ([]User, error) {
	var users []User
	err := db.Select(&users, "SELECT * FROM users")
	return users, err
}
func GetUserByID(db *sqlx.DB, id int) (User, error) {
	var user User
	err := db.Get(&user, "SELECT * FROM users WHERE id = $1", id)
	return user, err
}
func TransferBalance(db *sqlx.DB, fromID int, toID int, amount float64) error {
	tx, err := db.Beginx()
	if err != nil {
		return err
	}
	_, err = tx.Exec("UPDATE users SET balance = balance - $1 WHERE id = $2 AND balance >= $1", amount, fromID)
	if err != nil {
		tx.Rollback()
		return err
	}
	var check int
	err = tx.Get(&check, "SELECT COUNT(*) FROM users WHERE id = $1 AND balance >= 0", fromID)
	if err != nil || check == 0 {
		tx.Rollback()
		return fmt.Errorf("insufficient funds")
	}
	_, err = tx.Exec("UPDATE users SET balance = balance + $1 WHERE id = $2", amount, toID)
	if err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}
func main() {
	db, err := sqlx.Open("postgres", "postgres://user:password@localhost:5430/mydatabase?sslmode=disable")
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	fmt.Println("Connected to database!")
	users, _ := GetAllUsers(db)
	fmt.Println("Users before transfer:", users)

	err = TransferBalance(db, 1, 2, 20.0)
	if err != nil {
		fmt.Println("Transfer failed:", err)
	} else {
		fmt.Println("Transfer successful!")
	}

	users, _ = GetAllUsers(db)
	fmt.Println("Users after transfer:", users)
}
