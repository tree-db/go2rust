package main

import "syscall"

func main() {
	const name = "GO2RUST_CLEAR_TEST"
	if syscall.Setenv(name, "before") != nil {
		panic("Setenv")
	}
	if value, ok := syscall.Getenv(name); !ok || value != "before" {
		panic("Getenv")
	}
	syscall.Clearenv()
	if _, ok := syscall.Getenv(name); ok || len(syscall.Environ()) != 0 {
		panic("Clearenv")
	}
	if syscall.Setenv(name, "after") != nil {
		panic("Setenv after Clearenv")
	}
	if value, ok := syscall.Getenv(name); !ok || value != "after" {
		panic("Getenv after Clearenv")
	}
	println("ok")
}
