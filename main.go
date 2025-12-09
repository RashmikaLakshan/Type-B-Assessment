package main

import (
	"git.mytaxi.lk/type-b-assessment/infrastructure/http"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, os.Kill, syscall.SIGTERM)

	go http.StartRouter()

	select {
	case <-c:
		log.Println("program is stopped")
		http.StopRouter()
	}
}
