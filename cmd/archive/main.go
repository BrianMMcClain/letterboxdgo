package main

import (
	"flag"
	"fmt"
	"log/slog"

	"github.com/brianmmcclain/letterboxdgo"
)

func main() {
	//slog.SetLogLoggerLevel(slog.LevelDebug)

	path := flag.String("path", "", "Path to archive")
	flag.Parse()

	slog.Debug("Opening archive", "path", *path)
	entries := letterboxdgo.ReadArchive(*path)

	for _, entry := range entries {
		fmt.Printf("%s - %v\n", entry.Title, entry.Rating)
	}
}
