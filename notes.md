# Set up a new Go project
- $ go mod init omanotes
- create the omanotes.go Go file with:
  - `package main` at the top


// A helper for the debugger log
func mustOpen(path string) *os.File {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		panic(err)
	}
	return f
}

log.SetOutput(mustOpen("debug.log"))
log.SetFlags(log.Lshortfile)
