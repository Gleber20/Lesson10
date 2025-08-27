package main

import (
	"encoding/xml"
	"fmt"
	"os"
)

type Book struct {
	Title string `xml:"title"`
	Year  int    `xml:"year"`
}
type Library struct {
	Books []Book `xml:"book"`
}

func main() {
	data, err := os.ReadFile("books.xml")
	if err != nil {
		panic(err)
	}
	var library Library
	err = xml.Unmarshal(data, &library)
	if err != nil {
		panic(err)
	}
	fmt.Println("Начальные данные:")
	for _, book := range library.Books {
		fmt.Println(book.Title)
		fmt.Println(book.Year)
	}
	for i := range library.Books {
		library.Books[i].Year++
	}
	fmt.Println("Измененные данные:")
	for _, book := range library.Books {
		fmt.Println(book.Title)
		fmt.Println(book.Year)
	}
	updatedData, err := xml.MarshalIndent(library, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile("books_updated.xml", updatedData, 0644); err != nil {
		panic(err)
	}
	fmt.Printf("\nДанные успешно сохранены в файл %s\n", "books_updated.xml")
}
