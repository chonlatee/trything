package main

import (
	"fmt"
	"trylint/cal"
)

type foo struct {
	a string
}

func (f foo) LogInfo() string {
	return f.a
}

func (f foo) check() bool {
	return true
}

func main() {
	_ = foo{}
	_ = foo{}.check()
	fmt.Println(cal.Add(1, 2))
}
