// tbase is a local-first Markdown knowledge base for the desktop.
//
// The storage layer is a plain directory: folders are folders, notes are .md
// files, links and documents are tiny descriptor files, so the knowledge base
// stays readable by any other tool. The interface is drawn by Viva straight
// through Direct3D, with no browser and no JavaScript.
package main

import (
	"fmt"
	"os"

	"tbase/internal/store"
	"tbase/internal/vapp"
)

func main() {
	cfg := store.LoadConfig()
	if err := vapp.Run(&cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
