package booklet

import (
	"fmt"
)

// Options contains the configuration for booklet creation.
type Options struct {
	InputPath        string
	OutputPath       string
	SheetsPerBooklet int
}

// Result contains information about the created booklet.
type Result struct {
	TotalPages      int
	TotalBooklets   int
	SheetsPerOutput int
	BlankPagesAdded int
}

// Create generates a booklet PDF from the input PDF.
func Create(opts Options) (*Result, error) {
	// Get page count from input PDF
	totalPages, err := GetPageCount(opts.InputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read input PDF: %w", err)
	}

	if totalPages == 0 {
		return nil, fmt.Errorf("input PDF has no pages")
	}

	// Calculate distribution
	pagesPerBooklet := opts.SheetsPerBooklet * 4
	distribution := CalculateBookletDistribution(totalPages, opts.SheetsPerBooklet)
	numBooklets := len(distribution)

	// Calculate blank pages needed
	totalSlotsNeeded := numBooklets * pagesPerBooklet
	blankPages := totalSlotsNeeded - totalPages

	fmt.Printf("Input PDF: %d pages\n", totalPages)
	fmt.Printf("Booklets: %d (of %d sheets each, %d pages per booklet)\n",
		numBooklets, opts.SheetsPerBooklet, pagesPerBooklet)
	if blankPages > 0 {
		fmt.Printf("Blank pages to add: %d\n", blankPages)
	}

	// Calculate imposition for all booklets
	var allSheets []Sheet
	for i, booklet := range distribution {
		fmt.Printf("Booklet %d: pages %d-%d\n", i+1, booklet.Start, booklet.End)
		sheets := CalculateImposition(opts.SheetsPerBooklet, booklet.Start, totalPages)
		allSheets = append(allSheets, sheets...)
	}

	// Create the booklet PDF
	fmt.Printf("Creating booklet PDF...\n")
	if err := CreateBookletPDF(opts.InputPath, allSheets, opts.OutputPath); err != nil {
		return nil, fmt.Errorf("failed to create booklet PDF: %w", err)
	}

	return &Result{
		TotalPages:      totalPages,
		TotalBooklets:   numBooklets,
		SheetsPerOutput: numBooklets * opts.SheetsPerBooklet,
		BlankPagesAdded: blankPages,
	}, nil
}
