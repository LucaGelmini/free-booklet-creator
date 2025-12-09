package booklet

// PagePosition represents a page position on a sheet
type PagePosition struct {
	Left  int // Page number for left side (0 = blank page)
	Right int // Page number for right side (0 = blank page)
}

// Sheet represents a physical sheet with front and back sides
type Sheet struct {
	Front PagePosition
	Back  PagePosition
}

// CalculateImposition calculates the page order for a booklet.
// sheetsCount is the number of physical sheets in the booklet.
// startPage is the first page number in the original PDF (1-indexed).
// totalOriginalPages is used to determine which pages are blank (0).
//
// For a booklet of N sheets (4N pages):
//
//	Sheet i (0 to N-1):
//	  Front: [4N - 2i] [2i + 1]
//	  Back:  [2i + 2]  [4N - 2i - 1]
//
// Returns the sheets in print order.
func CalculateImposition(sheetsCount, startPage, totalOriginalPages int) []Sheet {
	pagesInBooklet := sheetsCount * 4
	sheets := make([]Sheet, sheetsCount)

	for i := 0; i < sheetsCount; i++ {
		// Calculate logical page numbers within this booklet (1-indexed within booklet)
		frontLeft := pagesInBooklet - 2*i
		frontRight := 2*i + 1
		backLeft := 2*i + 2
		backRight := pagesInBooklet - 2*i - 1

		// Convert to actual page numbers in original PDF
		sheets[i] = Sheet{
			Front: PagePosition{
				Left:  toActualPage(frontLeft, startPage, totalOriginalPages),
				Right: toActualPage(frontRight, startPage, totalOriginalPages),
			},
			Back: PagePosition{
				Left:  toActualPage(backLeft, startPage, totalOriginalPages),
				Right: toActualPage(backRight, startPage, totalOriginalPages),
			},
		}
	}

	return sheets
}

// toActualPage converts a logical page number (within booklet) to actual page number.
// Returns 0 if the page should be blank (beyond totalOriginalPages).
func toActualPage(logicalPage, startPage, totalOriginalPages int) int {
	actualPage := startPage + logicalPage - 1
	if actualPage > totalOriginalPages {
		return 0 // Blank page
	}
	return actualPage
}

// CalculateBookletDistribution calculates how pages should be distributed across booklets.
// Returns slice of (startPage, endPage) tuples for each booklet.
func CalculateBookletDistribution(totalPages, sheetsPerBooklet int) []struct{ Start, End int } {
	pagesPerBooklet := sheetsPerBooklet * 4
	numBooklets := (totalPages + pagesPerBooklet - 1) / pagesPerBooklet // ceil division

	booklets := make([]struct{ Start, End int }, numBooklets)
	for i := 0; i < numBooklets; i++ {
		start := i*pagesPerBooklet + 1
		end := (i + 1) * pagesPerBooklet
		if end > totalPages {
			end = totalPages
		}
		booklets[i] = struct{ Start, End int }{start, end}
	}

	return booklets
}
