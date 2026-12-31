package main

import "github.com/obstaclejameson/snippetbox/internal/models"

type tempplateData struct {
	Snippet  models.Snippet
	Snippets []models.Snippet
}
