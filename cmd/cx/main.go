// Command cx is cx of skycoin-cx with the tcell library, sys/tcell.
package main

import (
	cxtcell "github.com/skycoin/skycoin-cx-tcell"
	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
)

func main() { cx.MainWithLibraries(cxtcell.Library()) }
