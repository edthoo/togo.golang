package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type CmdFlags struct {
	Add    string
	Del    int
	Edit   string
	Toggle int
	List   bool
}

func NewCmdFlags() *CmdFlags {
	cf := CmdFlags{}

	flag.StringVar(&cf.Add, "add", "", "Add a new task")
	flag.IntVar(&cf.Del, "del", -1, "Delete a task by ID")
	flag.StringVar(&cf.Edit, "edit", "", "Edit a task by ID")
	flag.IntVar(&cf.Toggle, "toggle", -1, "Toggle a task by ID")
	flag.BoolVar(&cf.List, "list", false, "List all tasks")

	flag.Parse()

	return &cf
}

func (cf *CmdFlags) Execute(todos *Todos) {
	switch {
	case cf.Add != "":
		todos.Add(cf.Add)
	case cf.Del != -1:
		todos.Delete(cf.Del)
	case cf.Edit != "":
		parts := strings.SplitN(cf.Edit, " ", 2)

		if len(parts) != 2 {
			fmt.Println("Invalid edit format, please use <id>:<new_text>")
			os.Exit(1)
		}

		id, err := strconv.Atoi(parts[0])

		if err != nil {
			fmt.Println("Invalid ID")
			os.Exit(1)
		}

		todos.Edit(id, parts[1])
	case cf.Toggle != -1:
		todos.Toggle(cf.Toggle)
	case cf.List:
		todos.Print()
	default:
		fmt.Println("Invalid command")
	}

}
