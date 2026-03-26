package main

import (
	"todo/todos"
	"todo/todos/scanner"
)

func main() {
	todoList := todos.NewList()
	scanner := scanner.NewScanner(&todoList)
	scanner.Start()
}