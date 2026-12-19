package main

import "fmt"

func main() {
	const courseName = "Бэкенд-разработка на языке Go"
	var name string = "Сеничкина Мария"
	var group string = "ЭФБО-05-26"
	completedWorks := 1
	var backendInterest bool = true

	fmt.Println("Участник:", name)
	fmt.Println("Группа:", group)
	fmt.Println("Курс:", courseName)
	fmt.Println("Завершено работ:", completedWorks)
	fmt.Printf("Интерес к бэкенду: %t\n", backendInterest)
}
