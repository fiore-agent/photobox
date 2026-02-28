package main

import (
	"embed"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"plex-for-photos/internal/db"
	"plex-for-photos/internal/scanner"
	"plex-for-photos/internal/server"
)

//go:embed web/*
var webFS embed.FS

func main() {
	// Commands
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "scan":
		scanCmd := flag.NewFlagSet("scan", flag.ExitOnError)
		dbPath := scanCmd.String("db", "photos.db", "Path to SQLite database")
		thumbDir := scanCmd.String("thumbs", "thumbnails", "Directory to store thumbnails")
		scanCmd.Parse(os.Args[2:])

		if scanCmd.NArg() < 1 {
			fmt.Println("Usage: plex-for-photos scan [options] <folder>")
			os.Exit(1)
		}

		folderPath := scanCmd.Arg(0)
		runScan(folderPath, *dbPath, *thumbDir)

	case "serve":
		serveCmd := flag.NewFlagSet("serve", flag.ExitOnError)
		dbPath := serveCmd.String("db", "photos.db", "Path to SQLite database")
		thumbDir := serveCmd.String("thumbs", "thumbnails", "Directory to store thumbnails")
		port := serveCmd.Int("port", 8080, "Port to listen on")
		serveCmd.Parse(os.Args[2:])

		runServer(*dbPath, *thumbDir, *port)

	case "help":
		printUsage()

	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Plex for Photos - Self-hosted photo indexer

Usage:
  plex-for-photos <command> [options]

Commands:
  scan <folder>   Scan a folder for photos and index them
  serve           Start the web server
  help            Show this help

Scan Options:
  -db string      Path to SQLite database (default "photos.db")
  -thumbs string  Directory to store thumbnails (default "thumbnails")

Serve Options:
  -db string      Path to SQLite database (default "photos.db")
  -thumbs string  Directory to store thumbnails (default "thumbnails")
  -port int       Port to listen on (default 8080)

Examples:
  plex-for-photos scan ~/Pictures
  plex-for-photos scan -db mylib.db -thumbs ./cache /mnt/photos
  plex-for-photos serve -port 3000`)
}

func runScan(folderPath, dbPath, thumbDir string) {
	// Resolve absolute paths
	absFolder, err := filepath.Abs(folderPath)
	if err != nil {
		log.Fatalf("Failed to resolve folder path: %v", err)
	}

	absThumbDir, err := filepath.Abs(thumbDir)
	if err != nil {
		log.Fatalf("Failed to resolve thumb dir: %v", err)
	}

	// Ensure thumbnail directory exists
	if err := os.MkdirAll(absThumbDir, 0755); err != nil {
		log.Fatalf("Failed to create thumbnail directory: %v", err)
	}

	// Initialize database
	database, err := db.New(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	// Run scanner
	s := scanner.New(database, absThumbDir)
	stats, err := s.Scan(absFolder)
	if err != nil {
		log.Fatalf("Scan failed: %v", err)
	}

	fmt.Printf("\nScan complete!\n")
	fmt.Printf("  Photos found:     %d\n", stats.Found)
	fmt.Printf("  New photos:       %d\n", stats.Added)
	fmt.Printf("  Skipped (cached): %d\n", stats.Skipped)
	fmt.Printf("  Errors:           %d\n", stats.Errors)
	fmt.Printf("  Thumbnails:       %d\n", stats.Thumbnails)
}

func runServer(dbPath, thumbDir string, port int) {
	absThumbDir, err := filepath.Abs(thumbDir)
	if err != nil {
		log.Fatalf("Failed to resolve thumb dir: %v", err)
	}

	database, err := db.New(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	srv := server.New(database, absThumbDir, webFS)
	addr := fmt.Sprintf(":%d", port)

	fmt.Printf("🖼️  Plex for Photos starting on http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, srv); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
