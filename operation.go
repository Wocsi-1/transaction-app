package main

import "fmt"

/*нужно создать функцию создания счёта для этого нам нужно чтобы функция принимала:
UserID - какой пользватель это делает
Name - имя для счёта
Currency - валюту
Type - тип счета
*/
func AccountCreate(UserID int64, Name string, Currency Currence, Type AccountType) {
	/*1. первым мы должны создать переменную типа Account и заполнить айди
	2. мы должны получить UserID и записать его
	3. в строчку имени вводим вводимое данные
	4. Balance = 0
	5. Currency это то чты мы получили
	6.  Type так же
	7. добавить в БД	*/
	newAccount := Account{
		ID:       +1,
		UserID:   UserID,
		Name:     Name,
		Balance:  0,
		Currency: Currency,
		Type:     Type,
	}

	fmt.Println("Счет успешно создан!")
	AddAccountToDB(newAccount)
}
