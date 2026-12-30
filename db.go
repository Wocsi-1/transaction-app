package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func initAllDB() {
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

	dbAccount, err := sql.Open("sqlite", "account.db")
	if err != nil {
		panic("Ошибка подключения к БД: " + err.Error())
	}
	createAccountSQl := `CREATE TABLE IF NOT EXISTS account (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	name TEXT,
	balance REAL,
	currency TEXT,
	type TEXT
	);`

	_, err = dbAccount.Exec(createAccountSQl)
	if err != nil {
		panic("Ошибка создания таблицы: " + err.Error())
	}

	_, err = dbAccount.Exec(`CREATE INDEX IF NOT EXISTS idx_name ON account(name)`)
	if err != nil {
		panic("Ошибка создания индекса name: " + err.Error())
	}

	_, err = dbAccount.Exec(`CREATE INDEX IF NOT EXISTS idx_currency ON account(currency)`)
	if err != nil {
		panic("Ошибка создания индекса currency: " + err.Error())
	}

	_, err = dbAccount.Exec(`CREATE INDEX IF NOT EXISTS idx_type ON account(type)`)
	if err != nil {
		panic("Ошибка создания индекса type: " + err.Error())
	}

	fmt.Println("✅ Базы данных подключены и готовы к работе!")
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

func AddAccountToDB(account Account) {
	insertSQL := `INSERT INTO expenses(user_id, name, balance, currency, type) VALUES (?, ?, ?, ?, ?)`

	_, err := db.Exec(insertSQL, account.UserID, account.Name, account.Balance, account.Currency, account.Type)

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

func getAccountFromDB(name, search string) []Account {

	query := `SELECT id, user_id, name, balance, currency, type FROM expenses WHERE 1=1`
	var args []interface{}

	if name != "" {
		query += ` AND name = ?`
		args = append(args, name)
	}

	if search != "" {
		query += ` AND balance LIKE ?`
		args = append(args, "%"+search+"%")
	}

	query += ` ORDER BY id DESC`

	row, err := db.Query(query, args...)
	if err != nil {
		fmt.Println("⚠️ Ошибка при чтении БД:", err)
		return nil
	}
	defer row.Close()

	var account []Account
	for row.Next() {
		var oneAccount Account

		err := row.Scan(&oneAccount.ID, &oneAccount.UserID, &oneAccount.Name, &oneAccount.Balance, &oneAccount.Currency, &oneAccount.Type)
		if err != nil {
			fmt.Println("⚠️ Ошибка разбора строки:", err)
			continue
		}

		account = append(account, oneAccount)
	}

	return account

}

func GetBalanceFromAccountDB(UserID int64, Name string) map[string]int64 {
	/*первое мы достаём всё из базы данных
	2. создаём карту AccountBalance := make(map[string]int)
	3. ищем по UserID и Name счет
	4. дальше кладём имя и баланс в карту
	5. выводим */

	account := getAccountFromDB("", "")
	AccountBalance := make(map[string]int64)
	for _, acc := range account {
		if acc.Name == Name && acc.UserID == UserID {
			AccountBalance[acc.Name] = acc.Balance
		}
	}
	return AccountBalance
}
