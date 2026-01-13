package golang_database

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"testing"
)

func TestExecSql(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	query := "INSERT INTO customer (name) VALUES ('Mannanta')"
	_, err := db.ExecContext(ctx, query)
	if err != nil {
		panic(err)
	}

	fmt.Println("Berhasil Insert Data ")
}

func TestQueryContext(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()
	query := "SELECT id,name FROM customer"
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		panic(err)
	}
	for rows.Next() {
		var id, name string
		err := rows.Scan(&id, &name)
		if err != nil {
			panic(err)
		}
		fmt.Println(id, name)
	}
	defer rows.Close()
}

func TestQuerySqlComplex(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	ctx := context.Background()
	query := "SELECT id,name,email,balance,rating,birthdate,marriage FROM customer"
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		panic(err)
	}
	for rows.Next() {
		var id sql.NullInt32
		var name, email sql.NullString
		var balance sql.NullInt32
		var rating sql.NullFloat64
		var birthdate sql.NullTime
		var marriage bool

		err := rows.Scan(&id, &name, &email, &balance, &rating, &birthdate, &marriage)
		if err != nil {
			panic(err)
		}
		fmt.Println("======================")
		fmt.Println("Id: ", id)
		fmt.Println("Name: ", name)
		fmt.Println("Email:", email)
		fmt.Println("Balance:", balance)
		fmt.Println("Rating:", rating)
		fmt.Println("Birthdate:", birthdate)
		fmt.Println("Marriage:", marriage)

	}
}

func TestSqlParameter(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	username := "admin"
	password := "admin"

	query := "SELECT username FROM user WHERE username = ? AND password = ?"
	rows, err := db.QueryContext(ctx, query, username, password)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	if rows.Next() {
		var username string
		rows.Scan(&username)
		fmt.Println("Berhasil Login", username)
	} else {
		fmt.Println("Username Not Found")
	}

}

func TestSqlExecParam(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	ctx := context.Background()
	username := "mananta"
	password := "123"
	query := "INSERT INTO user (username, password) VALUES (?, ?)"
	_, err := db.ExecContext(ctx, query, username, password)
	if err != nil {
		panic(err)
	}
	fmt.Println("Berhasil Insert Data ")
}

func TestLastInsertId(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	ctx := context.Background()

	comment := "Test Comment 2"

	query := "INSERT INTO comments (comment) VALUES (?)"
	result, err := db.ExecContext(ctx, query, comment)
	if err != nil {
		panic(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		panic(err)
	}
	fmt.Println("Berhasil Insert Data ", id)
}

func TestPrepareStatement(t *testing.T) {
	db := GetConnection()
	defer db.Close()
	ctx := context.Background()
	//comment := "Test Comment Prepare Statement"
	query := "INSERT INTO comments (comment) VALUES (?)"
	stmt, err := db.PrepareContext(ctx, query)
	if err != nil {
		panic(err)
	}
	defer stmt.Close()

	for i := 0; i < 10; i++ {
		comment := "Komentar ke - " + strconv.Itoa(i)

		result, err := stmt.ExecContext(ctx, comment)
		if err != nil {
			panic(err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			panic(err)
		}
		fmt.Println("Berhasil Insert Data ", id)
	}
}

func TestTransaction(t *testing.T) {
	db := GetConnection()
	defer db.Close()

	ctx := context.Background()

	tx, err := db.Begin()
	if err != nil {
		panic(err)
	}
	for i := 0; i < 10; i++ {
		comment := "Komentar ke - " + strconv.Itoa(i)
		query := "INSERT INTO comments (comment) VALUES (?)"

		result, err := tx.ExecContext(ctx, query, comment)
		if err != nil {
			panic(err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			panic(err)
		}
		fmt.Println("Berhasil Insert Data ", id)
	}
	err = tx.Rollback()
	if err != nil {
		panic(err)
	}
}
