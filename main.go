package main //здесь мы запускаем ядро GO

import (
	"fmt"
	"net/http"
) // Тут мы импортируем нужные библеотека
func main() {
	initDB()

	mux := http.NewServeMux()

	mux.HandleFunc("/api/add", handleTransaction)

	mux.HandleFunc("/api/stats", handleStats)

	mux.HandleFunc("/api/transactions", handleTransactions)

	mux.HandleFunc("/api/transactions/", handleDeleteAndUpdateTransaction)

	mux.HandleFunc("/api/export-csv", handleExportCSV)

	mux.HandleFunc("/api/analyze", handleAnalyze)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})
	fmt.Println("🚀 Сервер запущен! Открой в браузере: http://localhost:8080")
	http.ListenAndServe(":8080", authMiddleware(loggingMiddleware(mux)))

}
