package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/LucaGelmini/free-booklet-creator/booklet"
)

func main() {
	input := flag.String("input", "", "Path to input PDF file (required)")
	output := flag.String("output", "", "Path to output PDF file (default: input_booklet.pdf)")
	sheets := flag.Int("sheets", 0, "Number of sheets per booklet (required)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Booklet Creator - Convert PDFs to booklet format for printing\n\n")
		fmt.Fprintf(os.Stderr, "Usage: %s -input <file.pdf> -sheets <n> [-output <file.pdf>]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExample:\n")
		fmt.Fprintf(os.Stderr, "  %s -input libro.pdf -sheets 5 -output libro_booklet.pdf\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nThis creates booklets of 5 sheets each (20 pages per booklet).\n")
		fmt.Fprintf(os.Stderr, "Print the output double-sided with short-edge binding.\n")
	}

	flag.Parse()

	// Validate required flags
	if *input == "" {
		fmt.Fprintln(os.Stderr, "Error: -input is required")
		flag.Usage()
		os.Exit(1)
	}

	if *sheets <= 0 {
		fmt.Fprintln(os.Stderr, "Error: -sheets must be a positive number")
		flag.Usage()
		os.Exit(1)
	}

	// Check input file exists
	if _, err := os.Stat(*input); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Error: input file does not exist: %s\n", *input)
		os.Exit(1)
	}

	// Generate default output path if not specified
	outputPath := *output
	if outputPath == "" {
		ext := filepath.Ext(*input)
		base := strings.TrimSuffix(*input, ext)
		outputPath = base + "_booklet" + ext
	}

	// Create booklet
	opts := booklet.Options{
		InputPath:        *input,
		OutputPath:       outputPath,
		SheetsPerBooklet: *sheets,
	}

	result, err := booklet.Create(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nSuccess!\n")
	fmt.Printf("Output: %s\n", outputPath)
	fmt.Printf("Total output sheets: %d\n", result.SheetsPerOutput)
	fmt.Printf("\nPrinting instructions:\n")
	fmt.Printf("1. Print double-sided with 'Flip on short edge' setting\n")
	fmt.Printf("2. Fold in half each booklet's sheet\n")
	fmt.Printf("3. Stack folded sheets in order to form booklets\n")
}
