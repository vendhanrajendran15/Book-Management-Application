package controllers

import (
	"bookstore/pkg/models"
	"bookstore/pkg/utils"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func GetBooks(res http.ResponseWriter, req *http.Request) {
	books, err := models.GetAll()

	if err != nil {
		http.Error(res, err.Message, err.Statuscode)
		return
	}
	res.Header().Set("content-type", "application/json")
	err1 := json.NewEncoder(res).Encode(books)
	if err1 != nil {
		http.Error(res, err1.Error(), http.StatusFailedDependency)
		return
	}
	res.WriteHeader(http.StatusOK)

}
func GetBookById(res http.ResponseWriter, req *http.Request) {
	params := mux.Vars(req)
	Id, _ := strconv.ParseInt(params["bookid"], 0, 0)

	book, err := models.GetById(Id)
	if err != nil {
		http.Error(res, err.Message, err.Statuscode)
		return
	}
	res.Header().Set("content-type", "application/json")
	res.WriteHeader(http.StatusOK)
	json.NewEncoder(res).Encode(&book)

}

func CreateBook(res http.ResponseWriter, req *http.Request) {
	var book models.Book
	utils.ParseBody(req, &book)
	newbook, err := models.Create(&book)
	if err != nil {
		http.Error(res, err.Message, err.Statuscode)
		return
	}
	res.Header().Set("content-type", "application/json")
	res.WriteHeader(http.StatusOK)
	json.NewEncoder(res).Encode(newbook)

}

func DeleteBookById(res http.ResponseWriter, req *http.Request) {
	params := mux.Vars(req)

	Id, _ := strconv.ParseInt(params["bookid"], 0, 0)

	err := models.DeleteBook(Id)
	if err != nil {
		http.Error(res, err.Message, err.Statuscode)
		return
	}
	res.WriteHeader(http.StatusOK)
}

func UpdateBookById(res http.ResponseWriter, req *http.Request) {
	params := mux.Vars(req)

	Id, _ := strconv.ParseInt(params["bookid"], 0, 0)
	oldbook, err := models.GetById(Id)
	if err != nil {
		http.Error(res, err.Message, err.Statuscode)
		return
	}
	var newbook = models.Book{}
	utils.ParseBody(req, &newbook)
	bookdetails, err := models.UpdateOldBook(&oldbook, &newbook)
	if err != nil {
		http.Error(res, err.Message, err.Statuscode)
		return
	}
	res.Header().Set("content-type", "application/json")
	json.NewEncoder(res).Encode(bookdetails)
	res.WriteHeader(http.StatusOK)

}
