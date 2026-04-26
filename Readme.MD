## About this Project Book Management Application
It is a small go backend project where the user can Add a book ,delete the book and also update,and read all the books and also read a single book by specifying the Id,This is just for learning purpose

## Tools Used
for orm I used gorm , for encoding and decoding of json I used the package encoding/json ,then I used gorilla/mux in order to get params from the request and for also creating the router ,I used sql for my database connection

## small change and How to run 
clone the repo in your systems and go to pkg/config/app.go ,In app.go gorm.Open("mysql", "root:root@tcp(localhost:3306)/bookstore?charset=utf8&parseTime=True&loc=Local") change the user and password of yours and move to cmd/main/ run go build ,then run "go run main.go" this will start the server.

## using this postman collection for testing 
https://vendhanrajendran15-8773360.postman.co/workspace/vendhan-r15's-Workspace~e9d0db3d-d0ad-4228-8b84-bcdf88d58056/collection/51281711-c64c0293-a14b-46eb-b8c9-0fe268e725ae?action=share&source=copy-link&creator=51281711