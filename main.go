package main

import (
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	// Register decoders for automatic format detection
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

// ImageInfo contains information about an image and its dominant color
type ImageInfo struct {
	Path       string
	Hue        float64
	Saturation float64
	Lightness  float64
	Err        error
}

// WorkerPool manages a pool of goroutines for parallel processing
type WorkerPool struct {
	tasks   chan string
	results chan ImageInfo
	wg      sync.WaitGroup
	workers int
}

// NewWorkerPool creates a new worker pool with specified number of workers
func NewWorkerPool(workers int) *WorkerPool {
	return &WorkerPool{
		tasks:   make(chan string, 100),
		results: make(chan ImageInfo, 100),
		workers: workers,
	}
}

// Start launches all workers
func (p *WorkerPool) Start() {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker()
	}
}

// worker processes tasks from the queue
func (p *WorkerPool) worker() {
	defer p.wg.Done()
	for path := range p.tasks {
		info := ImageInfo{Path: path}

		// Load image
		img, err := loadImage(path)
		if err != nil {
			info.Err = err
			p.results <- info
			continue
		}

		// Get dominant color
		r, g, b := getDominantColor(img)
		h, s, l := rgbToHsl(r, g, b)

		info.Hue = h
		info.Saturation = s
		info.Lightness = l
		info.Err = nil

		p.results <- info
	}
}

// Submit adds a task to the queue
func (p *WorkerPool) Submit(path string) {
	p.tasks <- path
}

// Close closes the task channel and waits for all workers to finish
func (p *WorkerPool) Close() {
	close(p.tasks)
	p.wg.Wait()
	close(p.results)
}

// Results returns the results channel
func (p *WorkerPool) Results() <-chan ImageInfo {
	return p.results
}

// rgbToHsl converts RGB to HSL color space
func rgbToHsl(r, g, b uint8) (h, s, l float64) {
	// Normalize values to 0-1 range
	rr := float64(r) / 255.0
	gg := float64(g) / 255.0
	bb := float64(b) / 255.0

	maxVal := math.Max(rr, math.Max(gg, bb))
	minVal := math.Min(rr, math.Min(gg, bb))
	delta := maxVal - minVal

	// Lightness
	l = (maxVal + minVal) / 2.0

	if delta == 0 {
		// Achromatic color (grayscale)
		h = 0
		s = 0
	} else {
		// Saturation
		if l > 0.5 {
			s = delta / (2.0 - maxVal - minVal)
		} else {
			s = delta / (maxVal + minVal)
		}

		// Hue
		switch maxVal {
		case rr:
			h = (gg - bb) / delta
			if gg < bb {
				h += 6.0
			}
		case gg:
			h = 2.0 + (bb-rr)/delta
		case bb:
			h = 4.0 + (rr-gg)/delta
		}

		h /= 6.0
		if h < 0 {
			h += 1.0
		}
	}

	return h, s, l
}

// getDominantColor calculates the dominant color of an image
// using the average value of all pixels
func getDominantColor(img image.Image) (r, g, b uint8) {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	totalPixels := width * height

	if totalPixels == 0 {
		return 128, 128, 128
	}

	var sumR, sumG, sumB uint64

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.At(x, y)
			rr, gg, bb, _ := c.RGBA()
			// RGBA returns values in 0-65535 range, convert to 0-255
			sumR += uint64(rr >> 8)
			sumG += uint64(gg >> 8)
			sumB += uint64(bb >> 8)
		}
	}

	r = uint8(sumR / uint64(totalPixels))
	g = uint8(sumG / uint64(totalPixels))
	b = uint8(sumB / uint64(totalPixels))

	return r, g, b
}

// isImageFile checks if a file is an image based on its extension
func isImageFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" || ext == ".bmp" || ext == ".webp"
}

// loadImage loads an image from a file
func loadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Decode the image
	img, _, err := image.Decode(file)
	if err != nil {
		// If standard decoder fails, try specific decoders
		file.Seek(0, 0)
		ext := strings.ToLower(filepath.Ext(path))

		switch ext {
		case ".jpg", ".jpeg":
			return jpeg.Decode(file)
		case ".png":
			return png.Decode(file)
		default:
			return nil, err
		}
	}

	return img, nil
}

// copyFile copies a file from source to destination using async I/O
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	// Use buffer for efficient copying
	buf := make([]byte, 32*1024) // 32KB buffer
	_, err = io.CopyBuffer(destFile, sourceFile, buf)
	return err
}

// getExtension returns the file extension (normalizes .jpeg to .jpg)
func getExtension(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == ".jpeg" {
		return ".jpg"
	}
	return ext
}

// printProgress displays a progress bar
func printProgress(current, total int, message string) {
	percent := float64(current) / float64(total) * 100
	barWidth := 30
	filled := int(float64(barWidth) * float64(current) / float64(total))

	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	fmt.Printf("\r%s [%s] %.0f%% (%d/%d)", message, bar, percent, current, total)
}

// copyFilesParallel copies files in parallel using worker pool
func copyFilesParallel(files []struct {
	src  string
	dst  string
	name string
}, workers int,
) []error {
	var errors []error
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Limit concurrent file operations
	sem := make(chan struct{}, workers)

	for _, f := range files {
		wg.Add(1)
		go func(src, dst, name string) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire
			defer func() { <-sem }() // Release

			if err := copyFile(src, dst); err != nil {
				mu.Lock()
				errors = append(errors, fmt.Errorf("error copying %s: %v", name, err))
				mu.Unlock()
			}
		}(f.src, f.dst, f.name)
	}

	wg.Wait()
	return errors
}

func main() {
	// Command-line flags
	workers := flag.Int("workers", 8, "number of concurrent workers for image processing")
	version := flag.Bool("version", false, "show version information")
	flag.Parse()

	if *version {
		fmt.Println("wallpaper-sorter v1.1.0")
		fmt.Println("A CLI tool for sorting images by color gamut (HSL)")
		os.Exit(0)
	}

	// Check arguments
	if len(flag.Args()) < 1 {
		fmt.Println("Usage: wallpaper-sorter [options] <directory_path>")
		fmt.Println("\nOptions:")
		flag.PrintDefaults()
		fmt.Println("\nExample:")
		fmt.Println("  wallpaper-sorter -workers 16 /path/to/wallpapers")
		os.Exit(1)
	}

	dirPath := flag.Arg(0)

	// Check if directory exists
	info, err := os.Stat(dirPath)
	if err != nil {
		fmt.Printf("Error: directory '%s' not found\n", dirPath)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Printf("Error: '%s' is not a directory\n", dirPath)
		os.Exit(1)
	}

	// Read directory contents
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		fmt.Printf("Error reading directory: %v\n", err)
		os.Exit(1)
	}

	// Collect image paths
	var imagePaths []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if isImageFile(entry.Name()) {
			imagePaths = append(imagePaths, filepath.Join(dirPath, entry.Name()))
		}
	}

	if len(imagePaths) == 0 {
		fmt.Println("No images found in the specified directory.")
		os.Exit(0)
	}

	fmt.Printf("Analyzing %d images with %d workers...\n\n", len(imagePaths), *workers)

	// Create and start worker pool
	pool := NewWorkerPool(*workers)
	pool.Start()

	// Submit all tasks
	go func() {
		for _, path := range imagePaths {
			pool.Submit(path)
		}
		pool.Close()
	}()

	// Collect results with progress tracking
	var images []ImageInfo
	var processed int32
	var errors []string

	for result := range pool.Results() {
		count := atomic.AddInt32(&processed, 1)
		printProgress(int(count), len(imagePaths), "Processing")

		if result.Err != nil {
			errors = append(errors, fmt.Sprintf("Failed to load %s: %v", filepath.Base(result.Path), result.Err))
			continue
		}

		images = append(images, result)
	}

	fmt.Println() // New line after progress bar

	// Print errors if any
	if len(errors) > 0 {
		fmt.Printf("\n⚠ %d errors occurred:\n", len(errors))
		for _, err := range errors {
			fmt.Printf("  - %s\n", err)
		}
	}

	if len(images) == 0 {
		fmt.Println("No valid images to process.")
		os.Exit(0)
	}

	// Print analysis results
	fmt.Printf("\nAnalysis results:\n")
	for _, img := range images {
		// Recalculate RGB from HSL for display
		h := img.Hue
		s := img.Saturation
		l := img.Lightness

		var rr, gg, bb float64
		if s == 0 {
			rr, gg, bb = l, l, l
		} else {
			var q float64
			if l < 0.5 {
				q = l * (1 + s)
			} else {
				q = l + s - l*s
			}
			p := 2*l - q

			rr = hueToRgb(p, q, h+1.0/3.0)
			gg = hueToRgb(p, q, h)
			bb = hueToRgb(p, q, h-1.0/3.0)
		}

		fmt.Printf("  ✓ %s - HSL(%.0f°, %.0f%%, %.0f%%) RGB(%d, %d, %d)\n",
			filepath.Base(img.Path), h*360, s*100, l*100,
			uint8(rr*255), uint8(gg*255), uint8(bb*255))
	}

	// Sort by Hue, then by Saturation, then by Lightness
	sort.Slice(images, func(i, j int) bool {
		if math.Abs(images[i].Hue-images[j].Hue) > 0.001 {
			return images[i].Hue < images[j].Hue
		}
		if math.Abs(images[i].Saturation-images[j].Saturation) > 0.001 {
			return images[i].Saturation < images[j].Saturation
		}
		return images[i].Lightness < images[j].Lightness
	})

	fmt.Printf("\nSorting %d images by HSL...\n", len(images))

	// Create temporary directory for renaming
	tempDir := filepath.Join(dirPath, ".temp_sort")
	os.MkdirAll(tempDir, 0o755)

	// Prepare file copy operations
	var copyOps []struct {
		src  string
		dst  string
		name string
	}

	for i, imgInfo := range images {
		ext := getExtension(imgInfo.Path)
		newName := fmt.Sprintf("wallpaper-%04d%s", i+1, ext)
		tempPath := filepath.Join(tempDir, newName)

		copyOps = append(copyOps, struct {
			src  string
			dst  string
			name string
		}{imgInfo.Path, tempPath, filepath.Base(imgInfo.Path)})
	}

	// Copy files in parallel
	fmt.Println("Copying files...")
	copyErrors := copyFilesParallel(copyOps, *workers)
	if len(copyErrors) > 0 {
		for _, err := range copyErrors {
			fmt.Printf("  ⚠ %v\n", err)
		}
	}

	// Delete original files
	fmt.Println("Removing original files...")
	var deleteWg sync.WaitGroup
	deleteSem := make(chan struct{}, *workers)

	for _, imgInfo := range images {
		deleteWg.Add(1)
		go func(path string) {
			defer deleteWg.Done()
			deleteSem <- struct{}{}
			defer func() { <-deleteSem }()
			os.Remove(path)
		}(imgInfo.Path)
	}
	deleteWg.Wait()

	// Move files from temporary directory to main directory
	fmt.Println("Renaming files...")
	for i, imgInfo := range images {
		ext := getExtension(imgInfo.Path)
		newName := fmt.Sprintf("wallpaper-%04d%s", i+1, ext)
		tempPath := filepath.Join(tempDir, newName)
		finalPath := filepath.Join(dirPath, newName)

		if err := os.Rename(tempPath, finalPath); err != nil {
			fmt.Printf("  ⚠ Error moving %s: %v\n", newName, err)
			continue
		}
		fmt.Printf("  → %s\n", newName)
	}

	// Remove temporary directory
	os.Remove(tempDir)

	fmt.Printf("\n✓ Done! Processed %d images.\n", len(images))
}

// hueToRgb helper function for HSL to RGB conversion
func hueToRgb(p, q, t float64) float64 {
	if t < 0 {
		t += 1
	}
	if t > 1 {
		t -= 1
	}
	if t < 1.0/6.0 {
		return p + (q-p)*6*t
	}
	if t < 1.0/2.0 {
		return q
	}
	if t < 2.0/3.0 {
		return p + (q-p)*(2.0/3.0-t)*6
	}
	return p
}
