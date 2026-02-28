# Plex for Photos

A self-hosted photo indexer that treats your files as the source of truth. Like Plex, but for photos.

**Philosophy:** Your photos stay where they are. We just index them.

## Features

- 📁 Scans existing photo folders (read-only)
- 🖼️ Generates thumbnails automatically
- 📅 Timeline view grouped by date
- 🔍 Extracts EXIF metadata (date taken, GPS, camera)
- 💾 SQLite database (single file, easy backup)
- 🌐 Simple web UI embedded in binary
- ⚡ Incremental scanning (skips unchanged files)

## Quick Start

### Prerequisites

- Go 1.22+ installed
- CGO enabled (for SQLite - the mattn driver requires it)

On macOS: `brew install go`
On Ubuntu: `sudo apt install golang-go build-essential`

### Build & Run

```bash
cd projects/plex-for-photos

# Download dependencies
go mod tidy

# Scan your photos folder
go run . scan ~/Pictures

# Start the web server
go run . serve

# Open http://localhost:8080 in your browser
```

### Build a Binary

```bash
go build -o plex-for-photos .

# Now you have a single binary
./plex-for-photos scan ~/Pictures
./plex-for-photos serve -port 3000
```

## Usage

### Scanning Photos

```bash
# Basic scan
plex-for-photos scan /path/to/photos

# Custom database and thumbnail location
plex-for-photos scan -db mylib.db -thumbs ./cache /path/to/photos

# Scan multiple folders (run multiple times)
plex-for-photos scan ~/Pictures
plex-for-photos scan /mnt/nas/photos
```

### Serving the Web UI

```bash
# Default (port 8080)
plex-for-photos serve

# Custom port
plex-for-photos serve -port 3000

# Custom database
plex-for-photos serve -db mylib.db
```

## Supported Formats

- **JPEG** (.jpg, .jpeg)
- **PNG** (.png)
- **GIF** (.gif)
- **HEIC/HEIF** (.heic, .heif) - indexing only, thumbnails may not work

## Data Storage

- **Database:** `photos.db` (SQLite, in current directory)
- **Thumbnails:** `thumbnails/` directory

Both can be customized with flags.

## Architecture

```
┌─────────────────────────────────────────┐
│            Web Browser                   │
│  ┌─────────────────────────────────────┐ │
│  │  Embedded HTML/CSS/JS               │ │
│  │  - Photo grid with lazy loading     │ │
│  │  - Timeline grouped by date         │ │
│  │  - Lightbox viewer                  │ │
│  └─────────────────────────────────────┘ │
└─────────────────────────────────────────┘
                     │
                REST API
                     │
┌─────────────────────────────────────────┐
│             Go Binary                    │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐  │
│  │ Server  │  │ Scanner │  │ Thumbs  │  │
│  └─────────┘  └─────────┘  └─────────┘  │
│              │                           │
│        ┌─────┴─────┐                    │
│        │  SQLite   │                    │
│        └───────────┘                    │
└─────────────────────────────────────────┘
         │                │
         ▼                ▼
   ┌──────────┐    ┌──────────┐
   │  Photos  │    │  Thumbs  │
   │ (source) │    │ (cache)  │
   └──────────┘    └──────────┘
```

## Development

```bash
# Run with hot reload (install air first: go install github.com/cosmtrek/air@latest)
air

# Or just use go run
go run . scan ~/Pictures && go run . serve
```

## Roadmap

- [ ] Video support
- [ ] Better HEIC handling
- [ ] Maps view
- [ ] Search by date/location
- [ ] Face detection (optional)
- [ ] Multi-user support

## License

MIT
