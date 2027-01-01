package main

import (
	"database/sql"
	"fmt"
	"time"
)

type Analyzer interface {
	Name() string
	Analyze(t []Transaction) string
} // Здесь мы обьявляем интерфейс Analyzer с данными Name названия и самого анализа

type TopSpenderAnalyzer struct{} //Анализ самой дорогой покупки, без данных просто название самой для методов

type CategoryAnalyzer struct { //Анализ расходов по категориям, без данных просто название самой для методов
}

type CategoryStat struct {
	Category string  `json:"category"`
	Sum      float64 `json:"sum"`
}

type AnalysisReport struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

func (t TopSpenderAnalyzer) Name() string {
	return "Самая дорогая покупка"
} // Делаем метод который даёт интерфейсу название операции

func (t TopSpenderAnalyzer) Analyze(transactions []Transaction) string { // обьявляем метод анализа самой большой покупки
	var maxTran Transaction             // переменная maxTran типа структуры Transaction
	for _, tran := range transactions { // запускаем цикл где берём срез transactions и испозьзуем только значения, без ключа структуры Transaction
		if tran.Amount > maxTran.Amount { // обьявляем условие что если сумма в нашем срезе transactions больше чем в срезе maxTran, то мы присваевыем ему функцию
			maxTran = tran
		}
	}
	time.Sleep(1 * time.Second)                                                                                      //делаем задержку в 1 секунду
	return fmt.Sprintf("💸 %s (%s) — %.2f BYN\n", maxTran.Description, maxTran.Category, float64(maxTran.Amount)/100) //Выводим нашу страку через Sprintf, чтобы это было возможно с нужными данными
}

func (c CategoryAnalyzer) Name() string { //выводим имя
	return "Расходы по категориям"
}

func (c CategoryAnalyzer) Analyze(t []Transaction) string { // обявляем метод анализа расхода по категориям
	categories := make(map[string]int64) //обьявляем карту categories

	for _, trans := range t { //обьявляем цикл по срезу t, где берём просто значения
		categories[trans.Category] += trans.Amount //слаживаем суммы категорий
	}

	result := ""                       // резкльтат это строка
	for cat, sum := range categories { //цикл где мы берём из карты categories и категорию и значения
		result += fmt.Sprintf("%s: %.2fBYN\n", cat, float64(sum)/100) //приплючаваяем к результату категории с суммами и их категорями
	}
	time.Sleep(1 * time.Second) // ждём 1 секунду
	return result               // отдаём результат
}

// счёт
type Account struct {
	ID       int64
	UserID   int64
	Name     string
	Balance  int64
	Currency Currence
	Type     AccountType //потом поменять на AccountType
}

type AccountType string

const (
	Cash     AccountType = "cash"
	BankCard AccountType = "bank_card"
	Savings  AccountType = "saving"
	Deposit  AccountType = "deposit"
)

//Старая структура
/*type Transaction struct {
	ID          int
	Amount      float64
	Category    string
	Description string
	Date        time.Time
}*/

// транзакции
type Transaction struct {
	ID            int64
	UserID        int64  //новый
	FromAccountID *int64 //новый
	ToAccountID   *int64 //новый
	Amount        int64
	Type          OperationType //новый
	Category      string
	Description   string
	Date          time.Time
}

type OperationType string

const (
	Expense    OperationType = "expense"
	Income     OperationType = "income"
	TransferOP OperationType = "transfer"
)

type Operation interface {
	Execute() error
}

// структуры операций

type ExpenseOperation struct {
}

type IncomeOperation struct {
}

type TransferOperation struct {
}

// Валюты

type Currence struct {
	Code       string
	Name       string
	Symbol     string
	MinorUnits int
}

type User struct {
	ID           int64
	Name         string
	PasswordHesh string
}

type CategoryTransaction string

const (
// ... CategoryTransaction = "..."
)

//Статистика категории

type CategoryStats struct {
	UserID   int64
	Category string
	Amount   int64
}

type TransactionService struct {
	db *sql.DB
}
