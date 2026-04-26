package models

import (
	"bookstore/pkg/Errors"
	"bookstore/pkg/config"
	"fmt"
	"net/http"

	"github.com/jinzhu/gorm"
)

type Book struct {
	gorm.Model
	Title       string `json:"title"`
	Author      string `json:"author"`
	Publication string `json:"publication"`
}

var db *gorm.DB

func init() {
	config.ConnectDB()
	db = config.GetDB()
	db.AutoMigrate(&Book{})
}

func Create(b *Book) (*Book, *Errors.Error) {
	result := db.Exec("insert into books(title,author,publication) Values(?,?,?)", b.Title, b.Author, b.Publication)

	if result.Error != nil {
		return nil, Errors.Newerror(result.Error.Error(), http.StatusInternalServerError)
	}

	return b, nil
}

func GetAll() ([]Book, *Errors.Error) {
	var books []Book
	result := db.Raw("select * from books").Scan(&books)
	if result.Error != nil {
		return nil, Errors.Newerror(result.Error.Error(), http.StatusInternalServerError)
	}
	return books, nil
}

func GetById(Id int64) (Book, *Errors.Error) {
	var book Book
	result := db.Raw("select * from books where id=?", Id).Scan(&book)
	if result.Error != nil {
		return Book{}, Errors.Newerror(result.Error.Error(), http.StatusInternalServerError)
	}

	if book.ID == 0 {
		return Book{}, Errors.Newerror("Id not found in data base", http.StatusNotFound)
	}
	return book, nil

}

func DeleteBook(Id int64) *Errors.Error {
	result := db.Exec("delete from books where id=?", Id)
	if result.Error != nil {
		return Errors.Newerror(result.Error.Error(), http.StatusInternalServerError)
	}
	if result.RowsAffected == 0 {
		return Errors.Newerror("Id not found in data base", http.StatusNotFound)
	}
	return nil
}

func UpdateOldBook(oldbook *Book, newbook *Book) (*Book, *Errors.Error) {
	if newbook.Title != "" {
		oldbook.Title = newbook.Title
		fmt.Print("hello")
	}
	fmt.Print("hey")
	if newbook.Publication != "" {
		oldbook.Publication = newbook.Publication
	}
	if newbook.Author != "" {
		oldbook.Author = newbook.Author
	}
	result := db.Exec("update books set Title=?, Author=?, Publication=? where Id=?", oldbook.Title, oldbook.Author, oldbook.Publication, oldbook.ID)

	if result.Error != nil {
		return nil, Errors.Newerror(result.Error.Error(), http.StatusInternalServerError)
	}
	return oldbook, nil
}
