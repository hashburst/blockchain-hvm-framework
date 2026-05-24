package main

import (
	"fmt"
	"log"
	"os"

	"hashburst-hvm/hvm"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	port := 8181
	if p := os.Getenv("HVM_PORT"); p != "" {
		fmt.Sscanf(p, "%d", &port)
	}

	log.Printf("HashBurst HVM Framework starting on port %d", port)
	hvm.New(port).Start()
}
