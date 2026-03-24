# go-img-meta

A fast CLI tool that scrapes images from web pages and extracts comprehensive metadata — EXIF, PNG chunks, ICC profiles, and more.

Built in Go. Single binary. No dependencies at runtime.

## Install

```bash
go install github.com/candlemak3r/go-img-meta@latest
```

Or build from source:

```bash
git clone https://github.com/candlemak3r/go-img-meta.git
cd go-img-meta
go build -o go-img-meta .
```

## Usage

```bash
# Single URL
go-img-meta https://example.com

# Multiple URLs (each gets its own output folder)
go-img-meta https://site1.com https://site2.com https://site3.com

# Custom output directory
go-img-meta -o ./my-results https://example.com
```

## What It Does

1. Fetches the page and finds all `<img>` tags (including `data-src` for lazy-loaded images)
2. Downloads every image concurrently (10 parallel workers)
3. Extracts detailed metadata from each image
4. Prints a formatted summary in the terminal
5. Saves all images + a `report.json` to disk

## Output Structure

Each URL gets its own subfolder, so multiple runs stay organized:

```
img-meta-output/
├── example.com/
│   ├── logo.png
│   ├── hero.jpg
│   └── report.json
├── en.wikipedia.org_wiki_Cats/
│   ├── 250px-Cat_poster_1.jpg
│   ├── ...
│   └── report.json
```

## Metadata Extracted

### Basic
| Field | Description |
|-------|-------------|
| File Type | PNG, JPEG, GIF, WebP, SVG, etc. |
| Content-Type | MIME type from HTTP response |
| Dimensions | Width x Height in pixels |
| File Size | Human-readable (KB/MB) |

### Image Structure (PNG)
| Field | Description |
|-------|-------------|
| Bit Depth | 8, 16, etc. |
| Color Type | RGB, RGB with Alpha, Grayscale, Indexed |
| Compression | Deflate/Inflate |
| Filter | Adaptive |
| Interlace | Noninterlaced, Adam7 |

### Physical Dimensions (PNG pHYs)
| Field | Description |
|-------|-------------|
| Pixels Per Unit X/Y | Raw density values |
| Pixel Units | Meters or unknown |
| DPI X/Y | Calculated dots per inch |

### EXIF — Camera & Exposure
| Field | Description |
|-------|-------------|
| Camera Make/Model | e.g. Canon EOS R5 |
| Software | Editing software used |
| Date Original | When the photo was taken |
| Exposure Time | e.g. 1/125s |
| F-Number | e.g. f/2.8 |
| ISO | Sensor sensitivity |
| Focal Length | e.g. 50mm |
| Flash | Fired / did not fire |
| Exposure Program | Manual, Aperture priority, etc. |
| Metering Mode | Spot, Center-weighted, Pattern |
| White Balance | Auto / Manual |

### EXIF — GPS
| Field | Description |
|-------|-------------|
| Latitude | Decimal degrees |
| Longitude | Decimal degrees |
| Altitude | Meters above sea level |

### EXIF — Resolution
| Field | Description |
|-------|-------------|
| X/Y Resolution | e.g. 72, 300 |
| Resolution Unit | Inches / Centimeters |

### ICC Profile
| Field | Description |
|-------|-------------|
| Preferred CMM Type | e.g. Apple |
| Profile Version | e.g. 2.1.0 |
| Device Class | Display Device profile, Input Device profile, etc. |
| Color Space | RGB, CMYK, Gray |
| Connection Space | XYZ, Lab |
| Profile Date | When the profile was created |
| ICC Signature | acsp |
| Primary Platform | Apple, Microsoft, etc. |
| Device Manufacturer | e.g. Apple |
| Rendering Intent | Perceptual, Relative colorimetric, etc. |
| Profile Creator | e.g. Apple |
| ICC Description | e.g. Display P3 |
| ICC Copyright | Profile copyright string |

### PNG Text Chunks
Any `tEXt`, `iTXt`, or `zTXt` chunks embedded in the PNG (creation dates, software, comments, etc.)

### Other
| Field | Description |
|-------|-------------|
| User Comment | EXIF UserComment field (e.g. "Screenshot") |
| Image Description | EXIF description |
| Artist | Photographer name |
| Copyright | Copyright notice |
| Orientation | Normal, Rotated 90 CW, etc. |
| Gamma | PNG gamma value |
| sRGB Intent | Perceptual, Saturation, etc. |

## Terminal Output

```
  go-img-meta
──────────────────────────────────────────────────────────────────────
  URL:    https://en.wikipedia.org/wiki/Photograph
  Found:  14 images
──────────────────────────────────────────────────────────────────────

┌─ [1] 500px-View_from_the_Window_at_Le_Gras.png
  │  ── Basic Info ──
  │  File Type:             PNG
  │  Format:                png
  │  Content-Type:          image/png
  │  File Size:             160.4 KB
  │  Image Width:           500 px
  │  Image Height:          205 px
  │  ── Image Structure ──
  │  Bit Depth:             8
  │  Color Type:            RGB
  │  Compression:           Deflate/Inflate
  │  Filter:                Adaptive
  │  Interlace:             Noninterlaced
  │  ── Physical Dimensions ──
  │  Pixels Per Unit X:     2834
  │  Pixels Per Unit Y:     2834
  │  Pixel Units:           meters
  │  DPI X:                 72.0
  │  DPI Y:                 72.0
  │  ── Color & Rendering ──
  │  Gamma:                 0.45455
  │  ── PNG Text Chunks ──
  │  date:create:           2026-02-26T00:12:29+00:00
  │  date:modify:           2026-02-26T00:12:29+00:00
└─────────────────────────────────────────────────────────────────────

  Summary
──────────────────────────────────────────────────────────────────────
  Total images:      14
  Total size:        388.4 KB
  With EXIF data:    5
  With GPS data:     0
  With ICC profile:  0
  Output dir:        img-meta-output/en.wikipedia.org_wiki_Photograph
  JSON report:       img-meta-output/en.wikipedia.org_wiki_Photograph/report.json
──────────────────────────────────────────────────────────────────────
```

## JSON Report

Each site folder contains a `report.json` with full structured data:

```json
{
  "url": "https://example.com",
  "scraped_at": "2026-03-24T09:37:25Z",
  "total_found": 5,
  "total_size_bytes": 245000,
  "images": [
    {
      "url": "https://example.com/photo.jpg",
      "filename": "photo.jpg",
      "file_type": "JPEG",
      "format": "jpeg",
      "content_type": "image/jpeg",
      "file_size_bytes": 125000,
      "width": 1920,
      "height": 1080,
      "camera_make": "Canon",
      "camera_model": "EOS R5",
      "date_original": "2025:06:15 14:30:22",
      "exposure_time": "1/125",
      "f_number": "2.8",
      "iso": 400,
      "focal_length": "50",
      "latitude": 42.361145,
      "longitude": -71.057083,
      "icc_profile": {
        "profile_version": "2.1.0",
        "profile_device_class": "Display Device profile",
        "color_space": "RGB",
        "primary_platform": "Apple",
        "description": "sRGB IEC61966-2.1"
      }
    }
  ]
}
```

## License

MIT
