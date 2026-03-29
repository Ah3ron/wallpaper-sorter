# Wallpaper Sorter

A CLI tool written in Go that sorts images in a directory by their color gamut (HSL format) and renames them sequentially.

## Features

- 🎨 **Color-based sorting** - Analyzes the dominant color of each image using HSL color space
- 📁 **Multiple format support** - Works with JPG, JPEG, PNG, GIF, BMP, and WebP images
- 🔄 **Sequential renaming** - Renames files to `wallpaper-0001.ext`, `wallpaper-0002.ext`, etc.
- ⚡ **Fast processing** - Efficiently processes images using Go's native image decoding

## How It Works

1. **Color Analysis**: The program calculates the average color of all pixels in each image
2. **HSL Conversion**: Converts RGB values to HSL (Hue, Saturation, Lightness) color space
3. **Sorting**: Sorts images primarily by Hue, then by Saturation, and finally by Lightness
4. **Renaming**: Renames all images sequentially while preserving their original extensions

## Installation

### Prerequisites

- Go 1.22 or higher

### Build from Source

```bash
# Clone the repository
git clone https://github.com/yourusername/wallpaper-sorter.git
cd wallpaper-sorter

# Install dependencies
go mod tidy

# Build the binary
go build -o wallpaper-sorter .
```

### Download Pre-built Binary

Download the latest release for your platform from the [Releases](../../releases) page.

## Usage

```bash
./wallpaper-sorter <directory_path>
```

### Example

```bash
./wallpaper-sorter /path/to/wallpapers
```

### Output

```
Analyzing images...
  ✓ photo1.png - HSL(1°, 99%, 60%) RGB(254, 55, 53)
  ✓ photo2.jpg - HSL(19°, 98%, 54%) RGB(253, 97, 24)
  ✓ photo3.png - HSL(44°, 95%, 59%) RGB(250, 198, 50)
  ✓ photo4.jpg - HSL(91°, 50%, 46%) RGB(115, 175, 58)
  ✓ photo5.png - HSL(204°, 65%, 74%) RGB(147, 198, 232)
  ✓ photo6.jpg - HSL(214°, 93%, 46%) RGB(8, 101, 225)
  ✓ photo7.png - HSL(289°, 100%, 42%) RGB(175, 0, 213)

Sorting 7 images by HSL...

Removing original files...
Renaming files...
  → wallpaper-0001.png
  → wallpaper-0002.png
  → wallpaper-0003.png
  → wallpaper-0004.png
  → wallpaper-0005.png
  → wallpaper-0006.png
  → wallpaper-0007.png

✓ Done! Processed 7 images.
```

## How Images Are Sorted

Images are sorted according to the HSL color wheel:

1. **Red tones** (Hue: 0°-30°)
2. **Orange/Yellow tones** (Hue: 30°-60°)
3. **Yellow/Green tones** (Hue: 60°-120°)
4. **Green/Cyan tones** (Hue: 120°-180°)
5. **Cyan/Blue tones** (Hue: 180°-240°)
6. **Blue/Purple tones** (Hue: 240°-300°)
7. **Purple/Red tones** (Hue: 300°-360°)

When images have similar Hue values, they are further sorted by Saturation (intensity) and then by Lightness (brightness).

## Technical Details

### HSL Color Space

- **Hue (H)**: 0°-360° - The color type (red, blue, green, etc.)
- **Saturation (S)**: 0%-100% - The intensity of the color
- **Lightness (L)**: 0%-100% - The brightness of the color

### Color Extraction Algorithm

The program extracts the dominant color by:

1. Reading all pixels from the image
2. Calculating the average RGB values
3. Converting the average RGB to HSL

This approach works well for wallpapers and images with consistent color themes.

## Supported Formats

| Format | Extension | Read Support |
|--------|-----------|--------------|
| JPEG | `.jpg`, `.jpeg` | ✅ |
| PNG | `.png` | ✅ |
| GIF | `.gif` | ✅ |
| BMP | `.bmp` | ✅ |
| WebP | `.webp` | ✅ |

## License

MIT License

## Contributing

Contributions are welcome! Feel free to open issues or submit pull requests.
