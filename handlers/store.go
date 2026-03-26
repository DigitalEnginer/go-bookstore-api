package handlers

import "bookstore/models"

var (
	books      = []models.Book{}
	authors    = []models.Author{}
	categories = []models.Category{}
)

var (
	nextBookID     = 1
	nextAuthorID   = 1
	nextCategoryID = 1
)
