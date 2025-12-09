package booklet

import (
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/jung-kurt/gofpdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

var counter uint64

func uniqueID() uint64 {
	return atomic.AddUint64(&counter, 1)
}

// GetPageCount returns the number of pages in a PDF file.
func GetPageCount(inputPath string) (int, error) {
	return api.PageCountFile(inputPath)
}

// CreateBookletPDF creates a booklet PDF from the input PDF.
// sheets contains the imposition order for all sheets.
// outputPath is where the final PDF will be saved.
func CreateBookletPDF(inputPath string, allSheets []Sheet, outputPath string) error {
	tempDir, err := os.MkdirTemp("", "booklet-*")
	if err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// Create individual spread PDFs for each side
	var spreadPaths []string
	spreadIndex := 0

	for _, sheet := range allSheets {
		// Front side
		frontPath := filepath.Join(tempDir, fmt.Sprintf("spread_%04d.pdf", spreadIndex))
		if err := createSpread(inputPath, sheet.Front, frontPath, tempDir); err != nil {
			return fmt.Errorf("failed to create front spread: %w", err)
		}
		spreadPaths = append(spreadPaths, frontPath)
		spreadIndex++

		// Back side
		backPath := filepath.Join(tempDir, fmt.Sprintf("spread_%04d.pdf", spreadIndex))
		if err := createSpread(inputPath, sheet.Back, backPath, tempDir); err != nil {
			return fmt.Errorf("failed to create back spread: %w", err)
		}
		spreadPaths = append(spreadPaths, backPath)
		spreadIndex++
	}

	// Merge all spreads into final PDF
	if err := api.MergeCreateFile(spreadPaths, outputPath, false, nil); err != nil {
		return fmt.Errorf("failed to merge spreads: %w", err)
	}

	return nil
}

// createSpread creates a single A4 landscape page with two A5 pages side by side.
func createSpread(inputPath string, pos PagePosition, outputPath, tempDir string) error {
	// Handle different cases
	switch {
	case pos.Left == 0 && pos.Right == 0:
		// Both blank - create empty A4 landscape
		return createBlankA4Landscape(outputPath)

	case pos.Left == 0:
		// Left is blank, right has content
		return createSpreadWithBlankLeft(inputPath, pos.Right, outputPath, tempDir)

	case pos.Right == 0:
		// Right is blank, left has content
		return createSpreadWithBlankRight(inputPath, pos.Left, outputPath, tempDir)

	default:
		// Both have content - extract both pages and nup them
		return createSpreadBothPages(inputPath, pos.Left, pos.Right, outputPath, tempDir)
	}
}

// createSpreadBothPages creates a spread with both pages having content.
func createSpreadBothPages(inputPath string, leftPage, rightPage int, outputPath, tempDir string) error {
	id := uniqueID()

	// Extract left page
	leftDir := filepath.Join(tempDir, fmt.Sprintf("left_%d", id))
	if err := os.MkdirAll(leftDir, 0755); err != nil {
		return fmt.Errorf("failed to create left dir: %w", err)
	}
	defer os.RemoveAll(leftDir)

	if err := api.ExtractPagesFile(inputPath, leftDir, []string{fmt.Sprintf("%d", leftPage)}, nil); err != nil {
		return fmt.Errorf("failed to extract left page %d: %w", leftPage, err)
	}

	// Extract right page
	rightDir := filepath.Join(tempDir, fmt.Sprintf("right_%d", id))
	if err := os.MkdirAll(rightDir, 0755); err != nil {
		return fmt.Errorf("failed to create right dir: %w", err)
	}
	defer os.RemoveAll(rightDir)

	if err := api.ExtractPagesFile(inputPath, rightDir, []string{fmt.Sprintf("%d", rightPage)}, nil); err != nil {
		return fmt.Errorf("failed to extract right page %d: %w", rightPage, err)
	}

	// Find extracted files
	leftFile := findPDFInDir(leftDir)
	rightFile := findPDFInDir(rightDir)

	if leftFile == "" || rightFile == "" {
		return fmt.Errorf("failed to find extracted pages (left=%s, right=%s)", leftFile, rightFile)
	}

	// Merge left and right into temp file for NUp
	tempMerged := filepath.Join(tempDir, fmt.Sprintf("merged_%d.pdf", id))
	if err := api.MergeCreateFile([]string{leftFile, rightFile}, tempMerged, false, nil); err != nil {
		return fmt.Errorf("failed to merge pages for spread: %w", err)
	}
	defer os.Remove(tempMerged)

	// Apply NUp to create A4 landscape with 2 pages side by side
	nup := model.DefaultNUpConfig()
	nup.PageDim = &types.Dim{Width: 842, Height: 595} // A4 landscape
	nup.UserDim = true
	nup.Grid = &types.Dim{Width: 2, Height: 1}
	nup.Border = false

	if err := api.NUpFile([]string{tempMerged}, outputPath, nil, nup, nil); err != nil {
		return fmt.Errorf("failed to create nup spread: %w", err)
	}

	return nil
}

// createBlankA4Landscape creates an empty A4 landscape PDF.
func createBlankA4Landscape(outputPath string) error {
	// Create a PDF with a single blank A4 landscape page using NUp with empty input
	// We create a blank A5 first, then duplicate and NUp it
	id := uniqueID()
	tempDir, err := os.MkdirTemp("", fmt.Sprintf("blank_%d-*", id))
	if err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	blankA5 := filepath.Join(tempDir, "blank_a5.pdf")
	if err := createBlankA5(blankA5); err != nil {
		return fmt.Errorf("failed to create blank A5: %w", err)
	}

	// Merge two blank A5s
	tempMerged := filepath.Join(tempDir, "merged.pdf")
	if err := api.MergeCreateFile([]string{blankA5, blankA5}, tempMerged, false, nil); err != nil {
		return fmt.Errorf("failed to merge blank pages: %w", err)
	}

	// NUp to A4 landscape
	nup := model.DefaultNUpConfig()
	nup.PageDim = &types.Dim{Width: 842, Height: 595} // A4 landscape
	nup.UserDim = true
	nup.Grid = &types.Dim{Width: 2, Height: 1}
	nup.Border = false

	return api.NUpFile([]string{tempMerged}, outputPath, nil, nup, nil)
}

// createSpreadWithBlankLeft creates a spread where the left side is blank.
func createSpreadWithBlankLeft(inputPath string, rightPage int, outputPath, tempDir string) error {
	id := uniqueID()

	// Extract the right page
	rightDir := filepath.Join(tempDir, fmt.Sprintf("right_%d", id))
	if err := os.MkdirAll(rightDir, 0755); err != nil {
		return fmt.Errorf("failed to create right dir: %w", err)
	}
	defer os.RemoveAll(rightDir)

	if err := api.ExtractPagesFile(inputPath, rightDir, []string{fmt.Sprintf("%d", rightPage)}, nil); err != nil {
		return fmt.Errorf("failed to extract page %d: %w", rightPage, err)
	}

	rightFile := findPDFInDir(rightDir)
	if rightFile == "" {
		return fmt.Errorf("failed to find extracted page")
	}

	// Create blank page for left side
	blankPath := filepath.Join(tempDir, fmt.Sprintf("blank_%d.pdf", id))
	if err := createBlankA5(blankPath); err != nil {
		return fmt.Errorf("failed to create blank page: %w", err)
	}
	defer os.Remove(blankPath)

	// Merge blank + right
	tempMerged := filepath.Join(tempDir, fmt.Sprintf("merged_%d.pdf", id))
	if err := api.MergeCreateFile([]string{blankPath, rightFile}, tempMerged, false, nil); err != nil {
		return fmt.Errorf("failed to merge pages: %w", err)
	}
	defer os.Remove(tempMerged)

	// NUp
	nup := model.DefaultNUpConfig()
	nup.PageDim = &types.Dim{Width: 842, Height: 595} // A4 landscape
	nup.UserDim = true
	nup.Grid = &types.Dim{Width: 2, Height: 1}
	nup.Border = false

	return api.NUpFile([]string{tempMerged}, outputPath, nil, nup, nil)
}

// createSpreadWithBlankRight creates a spread where the right side is blank.
func createSpreadWithBlankRight(inputPath string, leftPage int, outputPath, tempDir string) error {
	id := uniqueID()

	// Extract the left page
	leftDir := filepath.Join(tempDir, fmt.Sprintf("left_%d", id))
	if err := os.MkdirAll(leftDir, 0755); err != nil {
		return fmt.Errorf("failed to create left dir: %w", err)
	}
	defer os.RemoveAll(leftDir)

	if err := api.ExtractPagesFile(inputPath, leftDir, []string{fmt.Sprintf("%d", leftPage)}, nil); err != nil {
		return fmt.Errorf("failed to extract page %d: %w", leftPage, err)
	}

	leftFile := findPDFInDir(leftDir)
	if leftFile == "" {
		return fmt.Errorf("failed to find extracted page")
	}

	// Create blank page for right side
	blankPath := filepath.Join(tempDir, fmt.Sprintf("blank_%d.pdf", id))
	if err := createBlankA5(blankPath); err != nil {
		return fmt.Errorf("failed to create blank page: %w", err)
	}
	defer os.Remove(blankPath)

	// Merge left + blank
	tempMerged := filepath.Join(tempDir, fmt.Sprintf("merged_%d.pdf", id))
	if err := api.MergeCreateFile([]string{leftFile, blankPath}, tempMerged, false, nil); err != nil {
		return fmt.Errorf("failed to merge pages: %w", err)
	}
	defer os.Remove(tempMerged)

	// NUp
	nup := model.DefaultNUpConfig()
	nup.PageDim = &types.Dim{Width: 842, Height: 595} // A4 landscape
	nup.UserDim = true
	nup.Grid = &types.Dim{Width: 2, Height: 1}
	nup.Border = false

	return api.NUpFile([]string{tempMerged}, outputPath, nil, nup, nil)
}

// createBlankA5 creates a blank A5 PDF page using gofpdf for reliability.
func createBlankA5(outputPath string) error {
	pdf := gofpdf.New("P", "pt", "A5", "")
	pdf.AddPage()
	return pdf.OutputFileAndClose(outputPath)
}

// findPDFInDir finds the first PDF file in a directory.
func findPDFInDir(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".pdf" {
			return filepath.Join(dir, entry.Name())
		}
	}
	return ""
}
