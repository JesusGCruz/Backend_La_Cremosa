package main

import (
	"fmt"
	"os"

	"github.com/JesusGCruz/internal/wire"
)

// Punto de arranque del sistema
func main() {
	if err := wire.Run(); err != nil {
		// Replace to FPrintf for log file
		fmt.Printf("run wire: %v\n", err)
		os.Exit(1)
	}
}
