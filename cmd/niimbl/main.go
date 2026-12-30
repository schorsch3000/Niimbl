// Command niimbl prints labels on NIIMBOT printers.
package main

import (
	"os"

	"github.com/schorsch3000/Niimbl/internal/cli"
)

func main() {
	os.Exit(cli.Main())
}
