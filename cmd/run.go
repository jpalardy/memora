package cmd

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"

	"github.com/jpalardy/memora/server"
)

func run(config config) error {
	handler := http.FileServer(http.FS(config.staticFiles))
	if config.assetsDir != "" {
		log.Printf("using assets from \"%s\"", config.assetsDir)
		handler = http.FileServer(http.Dir(config.assetsDir))
	}

	s := server.Server{AssetsHandler: handler, Filenames: config.filenames, Styles: config.styles, LogAll: config.logAll}
	mux := s.NewHandler()

	// normal exit on ctrl-c
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	go func() {
		<-c
		os.Exit(0)
	}()

	addr := fmt.Sprintf("127.0.0.1:%d", config.port)
	log.Printf("serving on http://%s", addr)
	return http.ListenAndServe(addr, mux)
}
