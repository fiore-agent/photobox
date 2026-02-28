# Plex for Photos - Planning Document

*A self-hosted photo management app following the Plex philosophy: files are the immutable source of truth, the app just indexes them.*

---

## 1. Existing Solutions Analysis

### PhotoPrism (Go + TensorFlow)
**Stars:** 35k+ | **License:** AGPL-3.0

**What it does well:**
- Excellent AI-powered labeling and face recognition
- Strong EXIF/XMP/JSON metadata extraction
- Powerful search filters (color, location, resolution, quality)
- Good RAW file support via Darktable/RawTherapee
- WebDAV support for syncing
- Privacy-focused, self-hosted geocoding available
- Mature, stable codebase

**What it does poorly:**
- **Moves/copies files** - violates the "immutable source of truth" philosophy
- UI feels dated compared to Google Photos
- Some features paywalled (maps, certain AI features)
- Heavy Docker deployment (not single binary)
- No timeline scrubbing like mobile Google Photos
- TensorFlow dependency is heavyweight

**Architecture:** Go backend, SPA frontend, MariaDB/SQLite, TensorFlow for ML

---

### Immich (Node.js/TypeScript)
**Stars:** 93k+ | **License:** AGPL-3.0

**What it does well:**
- Best Google Photos replacement UX
- Excellent mobile app with background backup
- Face recognition and CLIP-based semantic search
- Multi-user with sharing
- Fast development pace
- Virtual scroll/timeline scrubbing
- "Memories" feature (X years ago)
- Folder view (recent addition)

**What it does poorly:**
- **Uploads files to its own storage** - doesn't index existing folders
- Complex multi-container deployment (Postgres, Redis, ML container)
- "Not production ready" warning (though widely used)
- Heavy resource requirements (ML container)
- TypeScript/Node.js performance concerns at scale

**Architecture:** NestJS backend, Svelte frontend, PostgreSQL, Redis, Python ML microservice

---

### LibrePhotos (Django/Python)
**Stars:** 7.9k | **License:** MIT

**What it does well:**
- Good ML features (face recognition, scene classification, semantic search)
- Scans files on filesystem (closer to Plex model!)
- Timeline view, auto-generated event albums
- Well-documented tech stack

**What it does poorly:**
- Slower development pace
- UI not as polished as Immich
- Heavy Python stack (Django + ML libraries)
- Complex Docker deployment (multiple containers)
- Performance concerns with large libraries

**Architecture:** Django REST backend, React frontend, PostgreSQL, Python ML

---

### Photoview (Go)
**Stars:** 5.5k | **License:** AGPL-3.0

**What it does well:**
- **Closest to Plex philosophy** - scans filesystem, doesn't move files
- Written in Go (fast, single binary potential)
- Lightweight, simple architecture
- Good RAW support, EXIF parsing
- Face recognition (optional feature)
- Multi-user with path-based access
- SQLite/MariaDB/PostgreSQL support

**What it does poorly:**
- Face recognition requires external setup
- No semantic/ML-based content search
- Smaller community than top alternatives
- UI is functional but not Google Photos-tier
- No mobile app (PWA only)

**Architecture:** Go backend (GraphQL), React frontend, SQLite/Postgres/MariaDB

---

## 2. Core Technical Challenges

### Challenge 1: Thumbnail Generation
**Problem:** Need multiple thumbnail sizes for responsive browsing. Original images can be RAW (50MB+).

**Solutions:**
- **libvips** - Fastest image library, used by PhotoPrism. 10x faster than ImageMagick.
- **Go bindings:** `bimg` wraps libvips with CGO (complicates single binary)
- **Pure Go:** `disintegration/imaging` - slower but no CGO
- **Hybrid:** Shell out to vips/ImageMagick CLI (PhotoView approach)

**Recommended:** libvips via `bimg` for speed. Accept CGO tradeoff or provide both modes.

**Sizes needed:**
- Thumbnail: 224x224 (ML input, grid view)
- Small: 720p (mobile/previews)
- Large: 1920p (full-screen viewing)

### Challenge 2: Metadata Extraction
**Problem:** Extract EXIF, XMP, IPTC, GPS coordinates from images.

**Solutions:**
- **ExifTool (Perl)** - Gold standard, handles everything. Shell out to CLI.
- **go-exif** - Pure Go, covers common EXIF tags
- **goexif2** - Another pure Go option
- **For video:** FFprobe for duration, codec, dimensions

**Recommended:** ExifTool for completeness (PhotoPrism's approach). Fall back to pure Go for simple cases.

### Challenge 3: Face Detection/Recognition
**Problem:** Detect faces, cluster by identity, allow manual labeling.

**Approaches:**
1. **Local ML model** (PhotoView uses go-face with dlib)
   - Pros: Offline, privacy
   - Cons: CGO dependency, compute-heavy
   
2. **Sidecar Python service** (Immich/LibrePhotos approach)
   - Pros: Access to best models (InsightFace, etc.)
   - Cons: Deployment complexity
   
3. **Optional/deferred feature**
   - Ship MVP without faces, add later
   - Many users don't need it

**Recommended:** Make it optional. Use go-face if included. Consider sidecar service for "pro" mode.

### Challenge 4: Content-Based Search (ML)
**Problem:** Search by "beach sunset" or "dog playing" without manual tags.

**Solutions:**
1. **CLIP embeddings** - Embed images into vector space, search by text
   - Requires Python/ONNX runtime
   - Immich/PhotoPrism use this
   
2. **Image classification** - Pre-trained labels (ImageNet, Places365)
   - Simpler, can use TFLite or ONNX
   - Limited vocabulary
   
3. **No ML search** (Photoview)
   - Search by date, location, filename, manual tags only
   - Much simpler to implement

**Recommended for MVP:** Skip ML search. Add CLIP as optional sidecar service later.

### Challenge 5: Incremental Scanning
**Problem:** 100k+ photos. Don't rescan everything each time.

**Solution:**
- Store file path, mtime, size, hash in index
- On scan: compare mtime/size first (fast)
- Only re-extract metadata if changed
- Use filesystem watchers (fsnotify) for real-time updates

### Challenge 6: Large Library Performance
**Problem:** Timeline with 100k+ photos needs virtual scrolling.

**Solutions:**
- Backend: Cursor-based pagination, not offset
- Frontend: Virtual scroll (TanStack Virtual, react-window)
- Group by date for efficient queries
- Pre-aggregate counts by day/month/year

---

## 3. Recommended Tech Stack

Given Mike knows **Rails, Elixir/Phoenix, Go** and wants **easy packaging**:

### Primary Recommendation: **Go**

**Why Go:**
- Single binary compilation
- Excellent concurrency for scanning/thumbnail generation
- Good image libraries (bimg/libvips)
- Low memory footprint
- Photoview proves the concept works
- Cross-compilation is trivial

**Backend:**
```
Language: Go 1.22+
Web Framework: Chi or Echo (lightweight, fast)
Database: SQLite (embedded) + optional Postgres
ORM: sqlc (type-safe SQL) or GORM
Image Processing: libvips via bimg (CGO) or imaging (pure Go)
EXIF: ExifTool (CLI) + go-exif fallback
API: REST (simpler than GraphQL for this use case)
```

**Frontend:**
```
Framework: SvelteKit or Solid.js (lighter than React)
Bundler: Vite
UI: TailwindCSS + shadcn/ui components
Virtual Scroll: TanStack Virtual
Maps: Leaflet + OpenStreetMap
```

**Why not Rails/Phoenix:**
- Can't produce single binary easily
- Deployment more complex
- Rails could work but Go is better fit for this workload

### Database Choice: SQLite First

**Why SQLite:**
- Embedded, no separate service
- Surprisingly fast for read-heavy workloads
- Single file = easy backup
- Can handle millions of rows with proper indexes
- Photoview uses it successfully

**Schema sketch:**
```sql
-- Core tables
photos (id, path, filename, hash, size, mtime, width, height, 
        taken_at, lat, lng, camera, lens, indexed_at)
thumbnails (photo_id, size, path, generated_at)
albums (id, name, path, parent_id)  -- mirrors folder structure
photo_albums (photo_id, album_id)

-- Optional ML tables
faces (id, photo_id, x, y, w, h, embedding, person_id)
persons (id, name)
tags (id, name, source)  -- source: exif, ml, manual
photo_tags (photo_id, tag_id, confidence)
```

---

## 4. MVP Architecture

### What's in MVP (Phase 1):

```
┌─────────────────────────────────────────────────────┐
│                    Web Browser                       │
│  ┌─────────────────────────────────────────────────┐ │
│  │  SvelteKit SPA                                  │ │
│  │  - Photo grid with virtual scroll               │ │
│  │  - Timeline grouped by date                     │ │
│  │  - Album/folder browser                         │ │
│  │  - Search by date, filename, location           │ │
│  │  - Lightbox viewer                              │ │
│  └─────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────┘
                           │
                           │ REST API
                           │
┌─────────────────────────────────────────────────────┐
│                   Go Binary                          │
│  ┌──────────┐  ┌──────────┐  ┌──────────────────┐   │
│  │ HTTP     │  │ Scanner  │  │ Thumbnail        │   │
│  │ Server   │  │ Worker   │  │ Generator        │   │
│  └──────────┘  └──────────┘  └──────────────────┘   │
│        │             │               │              │
│        └─────────────┴───────────────┘              │
│                      │                               │
│               ┌──────┴──────┐                       │
│               │   SQLite    │                       │
│               └─────────────┘                       │
└─────────────────────────────────────────────────────┘
           │                    │
           ▼                    ▼
    ┌─────────────┐      ┌─────────────┐
    │ Photo       │      │ Thumbnail   │
    │ Folders     │      │ Cache       │
    │ (readonly)  │      │ (writable)  │
    └─────────────┘      └─────────────┘
```

### MVP Feature Set:

1. **Folder Scanning**
   - Configure watch folders (read-only mount)
   - Incremental scan (mtime/size check)
   - Support JPEG, PNG, HEIC, common RAW formats

2. **Metadata Extraction**
   - EXIF: date taken, camera, lens, GPS
   - File: size, dimensions, format
   - Reverse geocoding (optional, can use free Nominatim)

3. **Thumbnail Generation**
   - 3 sizes: thumb (224px), small (720p), large (1920p)
   - Store in configurable cache directory
   - Lazy generation on first view (with queue)

4. **Web UI**
   - Timeline view grouped by date
   - Folder/album view mirroring filesystem
   - Basic search (date range, location, filename)
   - Lightbox with zoom/pan
   - Mobile-responsive

5. **Deployment**
   - Single Go binary
   - Docker image (for libvips dependency)
   - Config via YAML or env vars

### What's NOT in MVP:

- Face recognition
- ML-based content search
- Video support
- Multi-user
- Sharing/public links
- Mobile app
- RAW editing

---

## 5. Phased Roadmap

### Phase 1: MVP (8-12 weeks)
*Goal: Usable photo browser that indexes existing folders*

**Week 1-2: Foundation**
- [ ] Project scaffolding (Go modules, SvelteKit)
- [ ] SQLite schema design
- [ ] Basic folder scanner (walk directories)
- [ ] Photo model with EXIF extraction

**Week 3-4: Thumbnails**
- [ ] libvips integration for thumbnail generation
- [ ] Background job queue for thumbnail processing
- [ ] Thumbnail serving API

**Week 5-6: API & Core UI**
- [ ] REST API (list photos, get photo, search)
- [ ] Photo grid with virtual scroll
- [ ] Lightbox viewer
- [ ] Date-based grouping

**Week 7-8: Polish**
- [ ] Timeline navigation (jump to date)
- [ ] Folder browser
- [ ] Basic search (date, location)
- [ ] Mobile responsive design

**Week 9-10: Deployment**
- [ ] Docker build
- [ ] Configuration system
- [ ] Installation docs
- [ ] Initial testing with real library

**Week 11-12: Buffer/Beta**
- [ ] Bug fixes from testing
- [ ] Performance optimization
- [ ] v0.1 release

---

### Phase 2: Essential Features (4-6 weeks)
*Goal: Competitive with Photoview*

- [ ] Video support (thumbnails, playback)
- [ ] HEIC/HEIF support
- [ ] RAW preview (via Darktable/dcraw)
- [ ] Filesystem watcher (auto-detect new files)
- [ ] Maps view with clustering
- [ ] Keyboard navigation
- [ ] Settings page
- [ ] Better search (AND/OR, filters)

---

### Phase 3: Multi-User & Sharing (4-6 weeks)
*Goal: Family/team deployment*

- [ ] User accounts (simple auth)
- [ ] Per-user folder permissions
- [ ] Shared albums
- [ ] Public links with optional password
- [ ] API authentication (for future mobile app)

---

### Phase 4: ML Features (6-8 weeks)
*Goal: "Smart" search like Google Photos*

- [ ] Face detection (go-face or sidecar)
- [ ] Face clustering
- [ ] Person tagging
- [ ] CLIP embeddings (optional sidecar service)
- [ ] Text-based image search
- [ ] Auto-tagging (objects, scenes)

---

### Phase 5: Mobile & Polish (ongoing)
- [ ] PWA improvements
- [ ] Native mobile app (Flutter/React Native)
- [ ] Memories/flashbacks feature
- [ ] Performance at 500k+ photos
- [ ] Deduplication detection
- [ ] External editing integration

---

## 6. Key Differentiators vs. Competition

| Feature | PhotoPrism | Immich | Photoview | **Plex for Photos** |
|---------|------------|--------|-----------|---------------------|
| Files immutable | ❌ | ❌ | ✅ | ✅ |
| Single binary | ❌ | ❌ | ⚠️ | ✅ |
| Simple install | ⚠️ Docker | ⚠️ Docker | ✅ | ✅ |
| Scan existing folders | ✅ | ❌ | ✅ | ✅ |
| Google Photos UX | ⚠️ | ✅ | ⚠️ | 🎯 Goal |
| Face recognition | ✅ | ✅ | ✅ | Phase 4 |
| ML search | ✅ | ✅ | ❌ | Phase 4 |
| Resource usage | Medium | High | Low | Low |

**The pitch:** "PhotoPrism's indexing philosophy + Immich's UX + Plex's simplicity"

---

## 7. Open Questions

1. **Name?** Ideas: PhotoIndex, PixelVault, Shoebox, Reframe, Aperture (taken?), Expose

2. **Pure Go vs CGO?** 
   - Pure Go = easier cross-compile, harder thumbnails
   - CGO = better perf, harder build

3. **ML strategy?**
   - Bundle TFLite models?
   - Optional Python sidecar?
   - Cloud API option (privacy tradeoff)?

4. **License?** AGPL (like competitors) or MIT?

5. **Funding model?** 
   - Fully open source?
   - Open core with premium features?
   - Support/hosting business?

---

## 8. Next Steps

1. **Validate the concept:** Set up Photoview, understand its limitations firsthand
2. **Prototype scanner:** Quick Go script to walk folders, extract EXIF, benchmark
3. **Evaluate bimg vs pure Go:** Test thumbnail generation speed on real photos
4. **Design the API:** OpenAPI spec before building
5. **UI wireframes:** What does "Google Photos UX" mean specifically?

---

*Document created: 2026-02-27*
*Author: Planning subagent for Mike*
