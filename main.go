package main //здесь мы запускаем ядро GO

import (
	"fmt"
	"log"
	"net/http"
) // Тут мы импортируем нужные библеотека
func main() {
	if _, err := initAllDB(); err != nil {
		fmt.Println("Ошибка подключения: ", error.Error(err))
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/add", handleTransaction) //добовляем одну транзвкцию от клиента в БД

	mux.HandleFunc("/api/stats", handleStats) //выводит клиенту статистику категории и суммы

	mux.HandleFunc("/api/transactions", handleTransactions) //выводит все даные клиенту из БД

	mux.HandleFunc("/api/transactions/", handleDeleteAndUpdateTransaction) //обновлять или удалять транзакции клиенту

	mux.HandleFunc("/api/export-csv", handleExportCSV) //экспортирует в CSV

	mux.HandleFunc("/api/analyze", handleAnalyze) //вывводит аналитику TopSpenderAnalyzer и CategoryAnalyzer

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html") //запускает фронтент в виде файла
	})
	fmt.Println("🚀 Сервер запущен! Открой в браузере: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", authMiddleware(loggingMiddleware(mux))))

}
