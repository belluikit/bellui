package main

import "syscall/js"

// ready tells run.mjs that the app runs.
func ready() { js.Global().Set("ready", true) }
