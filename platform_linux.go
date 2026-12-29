package main

import (
	"fmt"
	"os/exec"
)

func once() (func(), bool) { return func() {}, true }
func alert(s string)       { fmt.Println(s) }
func admin(string) bool    { return true }
func show(s string)        { fmt.Println(s) }
func running() bool        { return false }
func hide(*exec.Cmd)       {}
func startDriver() error   { return nil }
func login(bool) error     { return fmt.Errorf("Windows erforderlich") }
