package main

import "errors"

func main() {
	println(errors.New("reached main").Error())
}
