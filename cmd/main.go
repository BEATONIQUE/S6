package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	lgr := log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)

	srv := server.InitServer(lgr)

	err := srv.Server.ListenAndServe()
	if err != nil {
		srv.Logger.Fatal(err)
	}
}
