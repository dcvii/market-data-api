package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"
)

// StockData holds a single row of stock data
type StockData struct {
	Timestamp string `json:"timestamp"`
	Open      string `json:"open"`
	High      string `json:"high"`
	Low       string `json:"low"`
	Close     string `json:"close"`
	Volume    string `json:"volume"`
}

// JSONTimeSeriesResponse represents the JSON response structure
type JSONTimeSeriesResponse struct {
	MetaData   map[string]string            `json:"Meta Data"`
	TimeSeries map[string]map[string]string `json:"Time Series (Daily)"`
}

// fetchAlphaVantageCSV fetches stock data in CSV format
func fetchAlphaVantageCSV(symbol string, apiKey string) ([]StockData, error) {
	baseURL := "https://www.alphavantage.co/query"
	params := url.Values{}
	params.Add("function", "TIME_SERIES_DAILY")
	params.Add("symbol", symbol)
	params.Add("apikey", apiKey)
	params.Add("outputsize", "compact") // compact = last 100; full = full history
	params.Add("datatype", "csv")       // Request CSV format

	fullURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	resp, err := http.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	// Parse CSV response
	csvReader := csv.NewReader(resp.Body)

	// Read header
	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %v", err)
	}

	// Verify expected headers
	expectedHeaders := []string{"timestamp", "open", "high", "low", "close", "volume"}
	if len(header) != len(expectedHeaders) {
		return nil, fmt.Errorf("unexpected CSV format, got headers: %v", header)
	}

	var stockData []StockData

	// Read all records
	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV record: %v", err)
		}

		if len(record) != 6 {
			continue // Skip malformed rows
		}

		stockData = append(stockData, StockData{
			Timestamp: record[0],
			Open:      record[1],
			High:      record[2],
			Low:       record[3],
			Close:     record[4],
			Volume:    record[5],
		})
	}

	return stockData, nil
}

// fetchAlphaVantageJSON fetches stock data in JSON format
func fetchAlphaVantageJSON(symbol string, apiKey string) ([]StockData, error) {
	baseURL := "https://www.alphavantage.co/query"
	params := url.Values{}
	params.Add("function", "TIME_SERIES_DAILY")
	params.Add("symbol", symbol)
	params.Add("apikey", apiKey)
	params.Add("outputsize", "compact") // compact = last 100; full = full history

	fullURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	resp, err := http.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	// Parse JSON response
	var jsonResp JSONTimeSeriesResponse
	if err := json.Unmarshal(body, &jsonResp); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %v", err)
	}

	if jsonResp.TimeSeries == nil {
		return nil, fmt.Errorf("no time series data in response")
	}

	var stockData []StockData
	for timestamp, values := range jsonResp.TimeSeries {
		stockData = append(stockData, StockData{
			Timestamp: timestamp,
			Open:      values["1. open"],
			High:      values["2. high"],
			Low:       values["3. low"],
			Close:     values["4. close"],
			Volume:    values["5. volume"],
		})
	}

	return stockData, nil
}

// fetchAlphaVantageData fetches stock data for a given symbol with specified format
func fetchAlphaVantageData(symbol string, useJSON bool) ([]StockData, error) {
	apiKey := os.Getenv("ALPHAVANTAGE_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("missing ALPHAVANTAGE_API_KEY environment variable")
	}

	if useJSON {
		return fetchAlphaVantageJSON(symbol, apiKey)
	}
	return fetchAlphaVantageCSV(symbol, apiKey)
}

func fileData(symbol string, data []StockData) error {
	fspec := "./data/outbox/" + fmt.Sprintf("%s_%s.csv", symbol, time.Now().Format("20060102"))
	f, err := os.Create(fspec)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}
	defer f.Close()

	// Create CSV writer with buffering
	writer := csv.NewWriter(f)
	defer writer.Flush()

	// Write header
	header := []string{"symbol", "timestamp", "open", "high", "low", "close", "volume"}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write header: %v", err)
	}

	// Buffer and write records
	for _, record := range data {
		row := []string{
			symbol,
			record.Timestamp,
			record.Open,
			record.High,
			record.Low,
			record.Close,
			record.Volume,
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("failed to write record: %v", err)
		}
	}

	return nil
}

func printData(symbol string, data []StockData) {
	limit := len(data)
	fmt.Printf("Symbol\tDate\tOpen\tHigh\tLow\tClose\tVolume\n") //header
	for i := 0; i < limit; i++ {
		record := data[i]
		fmt.Printf("%s\t%s\t%s\t%s\t%s\t%s\t%s\n", symbol, record.Timestamp, record.Open, record.High, record.Low, record.Close, record.Volume)
	}
}

func main() {
	// Define command-line flags
	useJSON := flag.Bool("json", false, "Use JSON format (default: CSV)")
	useJSONShort := flag.Bool("j", false, "Use JSON format (shorthand)")
	useCSV := flag.Bool("csv", false, "Use CSV format (explicit, default)")
	useCSVShort := flag.Bool("c", false, "Use CSV format (shorthand)")

	flag.Parse()

	// Get stock symbol from command-line arguments
	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("Usage: markets [OPTIONS] <SYMBOL>")
		fmt.Println("\nOptions:")
		fmt.Println("  -j, --json    Use JSON format")
		fmt.Println("  -c, --csv     Use CSV format (default)")
		fmt.Println("\nExamples:")
		fmt.Println("  markets AAPL")
		fmt.Println("  markets -j AAPL")
		fmt.Println("  markets --json TSLA")
		fmt.Println("  markets -c MSFT")
		os.Exit(1)
	}

	symbol := args[0]

	// Determine format (JSON takes precedence if both specified)
	isJSON := *useJSON || *useJSONShort

	// Validate conflicting flags
	if (*useCSV || *useCSVShort) && isJSON {
		log.Fatalf("Error: Cannot specify both CSV and JSON formats")
	}

	format := "CSV"
	if isJSON {
		format = "JSON"
	}

	fmt.Printf("Fetching Alpha Vantage %s data for %s...\n", format, symbol)

	data, err := fetchAlphaVantageData(symbol, isJSON)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Printf("\nReceived %d records\n\n", len(data))

	// Print the first few records
	fmt.Println("Latest Daily Data (first 10 records):")
	fmt.Println("----------------------------------------")
	limit := 100
	if len(data) < limit {
		limit = len(data)
	}

	fspec := fmt.Sprintf("%s_%s.csv", symbol, time.Now().Format("20060102"))
	fmt.Printf("Saving Data to: %s\n", fspec)
	if err := fileData(symbol, data); err != nil {
		log.Fatalf("Error saving data: %v", err)
	}
	fmt.Printf("Successfully saved %d records to %s\n", len(data), fspec)

	fmt.Printf("Symbol\tDate\tOpen\tHigh\tLow\tClose\tVolume\n") //header
	for i := 0; i < limit; i++ {
		record := data[i]
		fmt.Printf("%s\t%s\t%s\t%s\t%s\t%s\t%s\n", symbol, record.Timestamp, record.Open, record.High, record.Low, record.Close, record.Volume)

	}

	// Respect AlphaVantage's free-tier rate limit (5 calls/minute)
	// time.Sleep(12 * time.Second)
}
