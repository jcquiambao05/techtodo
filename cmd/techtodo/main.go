// Command techtodo runs the TechTodo application.
package main

import (
	"fmt"
	"os"
)

// addr uses 127.0.0.1, so only this computer can reach the app.
const addr = "127.0.0.1:7070"

// TODO: start the server.
//  1. Get the built web page with web.Files().
//  2. Create an http.Server with Addr, Handler (from server.New) and
//     ReadHeaderTimeout set to 5 seconds.
//  3. Log the address, then call ListenAndServe and log.Fatal its error.
func main() {
	fmt.Fprintln(os.Stderr, "the server is not written yet")
	os.Exit(1)
}
