package main

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileData_SavesToCorrectDirectory(t *testing.T) {
	// Setup: Create test data
	testSymbol := "AAPL"
	testData := []StockData{
		{
			Timestamp: "2024-01-15",
			Open:      "185.00",
			High:      "187.50",
			Low:       "184.00",
			Close:     "186.25",
			Volume:    "50000000",
		},
		{
			Timestamp: "2024-01-14",
			Open:      "183.00",
			High:      "185.50",
			Low:       "182.50",
			Close:     "185.00",
			Volume:    "45000000",
		},
	}

	// Ensure test directory exists
	testDir := "./data/outbox/"
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	// Execute: Call fileData
	err := fileData(testSymbol, testData)
	if err != nil {
		t.Fatalf("fileData() returned error: %v", err)
	}

	// Verify: Check that file exists in correct directory
	expectedFilename := testSymbol + "_" + time.Now().Format("20060102") + ".csv"
	expectedPath := filepath.Join(testDir, expectedFilename)

	if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
		t.Errorf("Expected file %s does not exist", expectedPath)
	}

	// Cleanup
	defer os.Remove(expectedPath)
}

func TestFileData_CorrectNamingConvention(t *testing.T) {
	// Setup: Create test data
	testSymbol := "TSLA"
	testData := []StockData{
		{
			Timestamp: "2024-01-15",
			Open:      "240.00",
			High:      "245.00",
			Low:       "238.00",
			Close:     "243.50",
			Volume:    "80000000",
		},
	}

	// Ensure test directory exists
	testDir := "./data/outbox/"
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	// Execute: Call fileData
	err := fileData(testSymbol, testData)
	if err != nil {
		t.Fatalf("fileData() returned error: %v", err)
	}

	// Verify: Check naming convention (SYMBOL_YYYYMMDD.csv)
	expectedDate := time.Now().Format("20060102")
	expectedFilename := testSymbol + "_" + expectedDate + ".csv"
	expectedPath := filepath.Join(testDir, expectedFilename)

	fileInfo, err := os.Stat(expectedPath)
	if os.IsNotExist(err) {
		t.Errorf("Expected file with naming convention %s does not exist", expectedFilename)
	}
	if err == nil && fileInfo.IsDir() {
		t.Errorf("Expected a file but got a directory at %s", expectedPath)
	}

	// Additional verification: Check file content
	file, err := os.Open(expectedPath)
	if err != nil {
		t.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	csvReader := csv.NewReader(file)

	// Read and verify header
	header, err := csvReader.Read()
	if err != nil {
		t.Fatalf("Failed to read CSV header: %v", err)
	}

	expectedHeader := []string{"symbol", "timestamp", "open", "high", "low", "close", "volume"}
	if len(header) != len(expectedHeader) {
		t.Errorf("Header length mismatch: got %d, want %d", len(header), len(expectedHeader))
	}
	for i, h := range expectedHeader {
		if header[i] != h {
			t.Errorf("Header[%d] = %s, want %s", i, header[i], h)
		}
	}

	// Read first data row
	row, err := csvReader.Read()
	if err != nil {
		t.Fatalf("Failed to read CSV row: %v", err)
	}

	// Verify symbol is included in the row
	if row[0] != testSymbol {
		t.Errorf("First column (symbol) = %s, want %s", row[0], testSymbol)
	}

	// Cleanup
	defer os.Remove(expectedPath)
}
