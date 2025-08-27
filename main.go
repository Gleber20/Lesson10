package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	data, err := os.ReadFile("users.json")
	if err != nil {
		panic(err)
	}

	var users []User
	err = json.Unmarshal(data, &users)
	if err != nil {
		panic(err)
	}

	fmt.Println("Начальные данные:")
	for _, user := range users {
		fmt.Printf("%s\t%d\n", user.Name, user.Age)
	}

	fmt.Println("Измененные данные:")
	for i := range users {
		users[i].Age++
		fmt.Printf("%s\t%d\n", users[i].Name, users[i].Age)
	}

	updatedData, err := json.MarshalIndent(users, "", "\t")
	if err != nil {
		panic(err)
	}
	if err = os.WriteFile("users_updated.json", updatedData, 0644); err != nil {
		panic(err)
	}
	fmt.Printf("\nДанные успешно сохранены в файл %s\n", "users_updated.json")
}
