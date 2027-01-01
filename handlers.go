package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

func handleTransactions(w http.ResponseWriter, r *http.Request) {

	categories := r.URL.Query().Get("category")
	search := r.URL.Query().Get("search")

	transactions := getTransactionFromDB(categories, search)

	jsonData, err := json.Marshal(transactions)
	if err != nil {
		http.Error(w, "Ошибка при создании JSON", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	w.Write(jsonData)
}

func handleTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", 405)
		return
	}

	var input struct {
		Amount        float64       `json:"amount"`
		FromAccountID *int64        `json:"from_account_id"`
		ToAccountID   *int64        `json:"to_account_id"`
		Type          OperationType `json:"type"`
		Category      string        `json:"category"`
		Description   string        `json:"description"`
	}

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Неверный JSON", 400)
		return
	}

	addTransactionToDB(input.Amount, input.Category, input.Description)

	w.Write([]byte("OK"))
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	search := r.URL.Query().Get("search")

	transactions := getTransactionFromDB(category, search)

	categories := make(map[string]int64)
	for _, t := range transactions {
		categories[t.Category] += t.Amount
	}

	var stats []CategoryStats
	for cat, sum := range categories {
		stats = append(stats, CategoryStats{Category: cat, Amount: sum})
	}

	jsonData, err := json.Marshal(stats)
	if err != nil {
		http.Error(w, "Ошибка", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}

func handleDeleteAndUpdateTransaction(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/transactions/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", 400)
		return
	}

	if r.Method == http.MethodDelete {
		_, err = db.Exec(`DELETE FROM expenses WHERE id = ?`, id)
		if err != nil {
			http.Error(w, "Ошибка удаления", 500)
			return
		}

		w.Write([]byte("Удалено"))
	} else if r.Method == http.MethodPut {
		var input struct {
			Amount      float64 `json:"amount"`
			Category    string  `json:"category"`
			Description string  `json:"description"`
		}

		json.NewDecoder(r.Body).Decode(&input)

		_, err = db.Exec(`UPDATE expenses SET amount = ?, category = ?, description = ? WHERE id = ?`,
			input.Amount, input.Category, input.Description, id)
		if err != nil {
			http.Error(w, "Ошибка обновления", 500)
			return
		}
		w.Write([]byte("Обновлено!"))
	} else {
		http.Error(w, "Метод не поддерживается", 405)
	}
}

func handleExportCSV(w http.ResponseWriter, r *http.Request) {
	transactions := getTransactionFromDB("", "")

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=transactions.csv")

	w.Write([]byte{0xEF, 0xBB, 0xBF})

	csvWriter := csv.NewWriter(w)

	defer csvWriter.Flush()

	csvWriter.Write([]string{"ID", "Описание", "Категория", "Сумма", "Дата"})

	for _, t := range transactions {
		record := []string{
			strconv.Itoa(int(t.ID)),
			t.Description,
			t.Category,
			fmt.Sprintf("%.2f", float64(t.Amount)/100),
			t.Date.Format("2006-01-02 15:04:05"),
		}

		csvWriter.Write(record)
	}
}

func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	transactions := getTransactionFromDB("", "")

	var reports []AnalysisReport
	var mu sync.Mutex
	var wg sync.WaitGroup

	analyzers := []Analyzer{
		TopSpenderAnalyzer{},
		CategoryAnalyzer{},
	}

	for _, a := range analyzers {
		wg.Add(1)
		go func(analyzer Analyzer) {
			defer wg.Done()
			text := analyzer.Analyze(transactions)
			mu.Lock()

			reports = append(reports, AnalysisReport{
				Title: analyzer.Name(),
				Text:  text,
			})

			mu.Unlock()
		}(a)
	}
	wg.Wait()

	reportJSON, err := json.Marshal(reports)
	if err != nil {
		http.Error(w, "Ошибка при создании JSON", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(reportJSON)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		fmt.Println("📥 Получен запрос:", r.Method, r.URL.Path)

		next.ServeHTTP(w, r)

		duration := time.Since(start)

		fmt.Println("✅ Запрос обработан за", duration)
	})
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}

		auth := r.Header.Get("Authorization")

		if !strings.HasPrefix(auth, "Bearer ") {
			http.Error(w, "Неавторизован", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(auth, "Bearer ")

		if token != "my-secret-token-123" {
			http.Error(w, "Неавторизован", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)

	})
}
