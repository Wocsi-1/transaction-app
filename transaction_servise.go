package main

import (
	"database/sql"
	"errors"
)

func Transfer(db *sql.DB, userID int64, fromID *int64, toID *int64, amount int64) error {
	//1. Нам нужно обьявить изменения через tx, err := db.Begin, defer tx.Rollback
	// 2. в переменную мы заключаем функцию tx.Exec, и обьявляем ошибку
	// 3. проверяем количество изменённых строк через функцию db.RowsAffected
	// 4. Делаем return tx.Commit
	if amount <= 0 {
		return errors.New("\nОшибка ввода данных")
	}

	if fromID == nil || toID == nil {
		return errors.New("Счета не указаны")
	}

	if *fromID == *toID {
		return errors.New("Нельзя переводить на один и тот жже счёт")
	}

	tx, err := db.Begin()

	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec(`UPDATE accounts SET balance = balance - ? WHERE id = ? AND balance >= ? AND user_id = ?`, amount, *fromID, amount, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows != 1 {
		return errors.New("Ошибка, изменений не проведено")
	}

	result, err = tx.Exec(`UPDATE accounts SET balance = balance + ? WHERE id = ? AND user_id = ?`, amount, *toID, userID)
	if err != nil {
		return err
	}

	rows, err = result.RowsAffected()
	if err != nil {
		return err
	}

	if rows != 1 {
		return errors.New("Ошибка, изменений не проведено")
	}

	return tx.Commit()
}
