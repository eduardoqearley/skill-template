package main

import (
	"fmt"
	"os"

	"github.com/OWNER/SKL/internal/config"
	"github.com/OWNER/SKL/internal/db"
	"github.com/OWNER/SKL/internal/log"
)

var Version = "dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println(Version)
		os.Exit(0)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	logger, err := log.New(cfg.LogPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "log: %v\n", err)
		os.Exit(1)
	}
	defer logger.Close()

	store, err := db.Open(cfg.DBPath)
	if err != nil {
		logger.Errorf("db open: %v", err)
		os.Exit(1)
	}
	defer store.Close()

	if err := run(cfg, logger, store); err != nil {
		logger.Errorf("%v", err)
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(cfg *config.Config, logger *log.Logger, store *db.Store) error {
	// TODO: implement subcommands
	fmt.Println("SKL v" + Version)
	return nil
}
