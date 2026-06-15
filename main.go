package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage:  todo  add|list|delete|help")
	}

	command := os.Args[1]
	switch command {
	case "add":
		addTodo(os.Args[2:])

	case "list":
		listTodos()
	case "delete":
		deleteTodos(os.Args[2:])
	case "help":
		helpTodos()
	case "complete":
		completeTodos(os.Args[2:])
	case "exit":
		os.Exit(0)
	}
	// reading the data user entered
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("Enter your taks: ")

	text, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal("reading the todo have problem", err)
	}

	//handing creation of file
	file, err := os.OpenFile(
		"todos.txt",
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0644,
	)
	if err != nil {
		log.Fatal("Error with file todos.txt for handling todo ", err)
	}
	defer file.Close()

	//	handle the writing file
	_, err = file.WriteString(text)
	if err != nil {
		log.Fatal("todos writing file have problem ", err)

	}

	fmt.Println("Done! todo added successfully")
}
