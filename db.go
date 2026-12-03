package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite", "transactions.db")
	if err != nil {
		panic("Ошибка подключения к БД: " + err.Error())
	}
	createTableSQl := `CREATE TABLE IF NOT EXISTS expenses (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	amount REAL,
	category TEXT,
	description TEXT,
	date TEXT
	);`
	_, err = db.Exec(createTableSQl)
	if err != nil {
		panic("Ошибка создания таблицы: " + err.Error())
	}

	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_category ON expenses(category)`)
	if err != nil {
		panic("Ошибка создания индекса category: " + err.Error())
	}

	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_description ON expenses(description)`)
	if err != nil {
		panic("Ошибка создания индекса description: " + err.Error())
	}
	fmt.Println("✅ База данных подключена и готова к работе!")
}

func addTransactionToDB(amount float64, category string, description string) {
	insertSQL := `INSERT INTO expenses(amount, category, description, date) VALUES (?, ?, ?, ?)`

	_, err := db.Exec(insertSQL, amount, category, description, time.Now().Format("2006-01-02 15:04:05"))

	if err != nil {
		fmt.Println("⚠️ Ошибка при сохранении:", err)
	} else {
		fmt.Println("✅ Транзакция сохранена в базу данных!")
	}
}

func getTransactionFromDB(category, search string) []Transaction {

	query := `SELECT id, amount, category, description, date FROM expenses WHERE 1=1`
	var args []interface{}

	if category != "" {
		query += ` AND category = ?`
		args = append(args, category)
	}

	if search != "" {
		query += ` AND description LIKE ?`
		args = append(args, "%"+search+"%")
	}

	query += ` ORDER BY id DESC`

	row, err := db.Query(query, args...)
	if err != nil {
		fmt.Println("⚠️ Ошибка при чтении БД:", err)
		return nil
	}
	defer row.Close()

	var transactions []Transaction
	for row.Next() {
		var t Transaction
		var dateStr string

		err := row.Scan(&t.ID, &t.Amount, &t.Category, &t.Description, &dateStr)
		if err != nil {
			fmt.Println("⚠️ Ошибка разбора строки:", err)
			continue
		}

		t.Date, _ = time.Parse("2006-01-02 15:04:05", dateStr)

		transactions = append(transactions, t)
	}

	return transactions

}
