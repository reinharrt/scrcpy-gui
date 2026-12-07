//go:build !windows

package main

import (
	"flag"
	"fmt"
	"github.com/reinharrt/scrcpy-gui/ui"
	"os"
)

func main() {
	export := flag.String("export-ui", "", "Write the embedded UI for browser verification")
	flag.Parse()
	if *export == "" {
		fmt.Fprintln(os.Stderr, "Layar desktop targets Windows. Use -export-ui PATH for UI checks.")
		return
	}
	if err := os.WriteFile(*export, []byte(ui.HTML()), 0600); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
