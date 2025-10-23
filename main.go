/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package main

// import (
// 	"fmt"

// 	"github.com/radiumcoders/cobra-todo-cli/funcs"
// )

import "github.com/radiumcoders/cobra-todo-cli/funcs"

// "fmt"
// "os"

// "github.com/radiumcoders/cobra-todo-cli/cmd"

func main() {
	// cmd.Execute()
	// path := "hello.txt"
	// a, err := os.Lstat(path)
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	// fmt.Println(a)
	funcs.CreateFile("o.txt")
}
