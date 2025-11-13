package main

func main() {
	todos := Todos{}

	storage := NewStorage[Todos]("todos.json")
	storage.Load(&todos)

	// todos.add("Buy groceries")
	// todos.add("Walk the dog")
	// todos.add("Read a book")
	// todos.print()
	// todos.toggle(1)
	// todos.print()

	cmdFlags := NewCmdFlags()
	cmdFlags.Execute(&todos)

	storage.Save(todos)
}