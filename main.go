package main

import (
	"library/library"
	"library/models"
)

var book []models.Book = []models.Book{
	{Title: "Yashamoq", Author: "Alisher", Page: 40, Piece: 5},
	{Title: "Men", Author: "Qo'ybek", Page: 432,Piece: 12},
	{Title: "Sen", Author: "İtbek", Page: 234, Piece: 32},
	{Title: "Sen uchun", Author: "İtbaliq", Page: 123, Piece: 4},
	{Title: "O'lmas", Author: "Kuchuk", Page: 220, Piece: 12},
	{Title: "Always", Author: "Mr.Ali", Page: 1234, Piece: 123},
	{Title: "O'lim", Author: "Bekorchi", Page: 456, Piece: 8},
	{Title: "Forever", Author: "Mr.John", Page: 908, Piece: 13},
	{Title: "İntizom", Author: "Alisherbek", Page: 500, Piece: 1},
}

func main() {
	library.Choose(&book)
}




