package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// SECClient handles SEC API requests
type SECClient struct {
	baseURL    string
	httpClient *http.Client
	userAgent  string
}

// CompanyFacts represents the company facts structure from SEC API
type CompanyFacts struct {
	CIK        string                 `json:"cik"`
	EntityName string                 `json:"entityName"`
	Facts      map[string]interface{} `json:"facts"`
}

// Filing represents a single SEC filing
type Filing struct {
	AccessionNumber string `json:"accessionNumber"`
	FilingDate      string `json:"filingDate"`
	ReportDate      string `json:"reportDate"`
	AcceptanceDate  string `json:"acceptanceDateTime"`
	Act             string `json:"act"`
	Form            string `json:"form"`
	FileNumber      string `json:"fileNumber"`
	FilmNumber      string `json:"filmNumber"`
	Items           string `json:"items"`
	Size            int    `json:"size"`
	IsXBRL          int    `json:"isXBRL"`
	IsInlineXBRL    int    `json:"isInlineXBRL"`
	PrimaryDocument string `json:"primaryDocument"`
}

// CompanyFilings represents the structure of company filings from SEC API
type CompanyFilings struct {
	AccessionNumber []string `json:"accessionNumber"`
	FilingDate      []string `json:"filingDate"`
	ReportDate      []string `json:"reportDate"`
	AcceptanceDate  []string `json:"acceptanceDateTime"`
	Act             []string `json:"act"`
	Form            []string `json:"form"`
	FileNumber      []string `json:"fileNumber"`
	FilmNumber      []string `json:"filmNumber"`
	Items           []string `json:"items"`
	Size            []int    `json:"size"`
	IsXBRL          []int    `json:"isXBRL"`
	IsInlineXBRL    []int    `json:"isInlineXBRL"`
	PrimaryDocument []string `json:"primaryDocument"`
}

// CompanySubmissions represents the submissions response from SEC API
type CompanySubmissions struct {
	CIK             string         `json:"cik"`
	EntityType      string         `json:"entityType"`
	SIC             string         `json:"sic"`
	SICDescription  string         `json:"sicDescription"`
	Name            string         `json:"name"`
	Tickers         []string       `json:"tickers"`
	Exchanges       []string       `json:"exchanges"`
	Ein             string         `json:"ein"`
	Description     string         `json:"description"`
	Website         string         `json:"website"`
	InvestorWebsite string         `json:"investorWebsite"`
	Category        string         `json:"category"`
	FiscalYearEnd   string         `json:"fiscalYearEnd"`
	StateOfInc      string         `json:"stateOfInc"`
	StateOfIncDesc  string         `json:"stateOfIncDescription"`
	Addresses       interface{}    `json:"addresses"`
	Phone           string         `json:"phone"`
	Flags           string         `json:"flags"`
	FormerNames     interface{}    `json:"formerNames"`
	Filings         FilingsWrapper `json:"filings"`
}

// FilingsWrapper contains the recent filings data
type FilingsWrapper struct {
	Recent CompanyFilings `json:"recent"`
}

// NewSECClient creates a new SEC API client
func NewSECClient() *SECClient {
	return &SECClient{
		baseURL: "https://data.sec.gov",
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		// SEC requires a User-Agent header - replace with your actual contact info
		userAgent: "MyCompany contact@example.com",
	}
}

// GetCIKByTicker fetches the CIK (Central Index Key) for a given ticker symbol
func (c *SECClient) GetCIKByTicker(ticker string) (string, error) {
	// First, try to get company tickers mapping
	url := fmt.Sprintf("https://www.sec.gov/files/company_tickers.json")

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch company tickers: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("SEC API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse the company tickers JSON
	var tickers map[string]map[string]interface{}
	if err := json.Unmarshal(body, &tickers); err != nil {
		return "", fmt.Errorf("failed to parse tickers JSON: %w", err)
	}

	// Search for the ticker
	ticker = strings.ToUpper(ticker)
	for _, company := range tickers {
		if tickerVal, ok := company["ticker"].(string); ok {
			if strings.ToUpper(tickerVal) == ticker {
				if cikVal, ok := company["cik_str"].(float64); ok {
					return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", cikVal), "0"), "."), nil
				}
			}
		}
	}

	return "", fmt.Errorf("ticker %s not found", ticker)
}

// GetCompanySubmissions fetches all submissions for a company by CIK
func (c *SECClient) GetCompanySubmissions(cik string) (*CompanySubmissions, error) {
	// Pad CIK to 10 digits
	cik = fmt.Sprintf("%010s", cik)
	url := fmt.Sprintf("%s/submissions/CIK%s.json", c.baseURL, cik)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch company submissions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("SEC API returned status %d", resp.StatusCode)
	}

	var submissions CompanySubmissions
	if err := json.NewDecoder(resp.Body).Decode(&submissions); err != nil {
		return nil, fmt.Errorf("failed to decode submissions JSON: %w", err)
	}

	return &submissions, nil
}

// FilterFilingsByYear filters filings by the specified year
func (c *SECClient) FilterFilingsByYear(submissions *CompanySubmissions, year int) ([]Filing, error) {
	var filings []Filing
	yearStr := strconv.Itoa(year)

	// Get the length of any array to determine number of filings
	numFilings := len(submissions.Filings.Recent.AccessionNumber)

	for i := 0; i < numFilings; i++ {
		// Extract filing date and check if it matches the year
		if len(submissions.Filings.Recent.FilingDate) > i {
			filingDateStr := submissions.Filings.Recent.FilingDate[i]

			// Check if the filing date starts with the specified year
			if strings.HasPrefix(filingDateStr, yearStr) {
				filing := Filing{}

				// Safely extract all fields
				if len(submissions.Filings.Recent.AccessionNumber) > i {
					filing.AccessionNumber = submissions.Filings.Recent.AccessionNumber[i]
				}

				filing.FilingDate = filingDateStr

				if len(submissions.Filings.Recent.ReportDate) > i {
					filing.ReportDate = submissions.Filings.Recent.ReportDate[i]
				}

				if len(submissions.Filings.Recent.AcceptanceDate) > i {
					filing.AcceptanceDate = submissions.Filings.Recent.AcceptanceDate[i]
				}

				if len(submissions.Filings.Recent.Act) > i {
					filing.Act = submissions.Filings.Recent.Act[i]
				}

				if len(submissions.Filings.Recent.Form) > i {
					filing.Form = submissions.Filings.Recent.Form[i]
				}

				if len(submissions.Filings.Recent.FileNumber) > i {
					filing.FileNumber = submissions.Filings.Recent.FileNumber[i]
				}

				if len(submissions.Filings.Recent.FilmNumber) > i {
					filing.FilmNumber = submissions.Filings.Recent.FilmNumber[i]
				}

				if len(submissions.Filings.Recent.Items) > i {
					filing.Items = submissions.Filings.Recent.Items[i]
				}

				if len(submissions.Filings.Recent.Size) > i {
					filing.Size = submissions.Filings.Recent.Size[i]
				}

				if len(submissions.Filings.Recent.IsXBRL) > i {
					filing.IsXBRL = submissions.Filings.Recent.IsXBRL[i]
				}

				if len(submissions.Filings.Recent.IsInlineXBRL) > i {
					filing.IsInlineXBRL = submissions.Filings.Recent.IsInlineXBRL[i]
				}

				if len(submissions.Filings.Recent.PrimaryDocument) > i {
					filing.PrimaryDocument = submissions.Filings.Recent.PrimaryDocument[i]
				}

				filings = append(filings, filing)
			}
		}
	}

	return filings, nil
}

// DownloadFiling downloads a specific filing document
func (c *SECClient) DownloadFiling(cik, accessionNumber, filename string) ([]byte, error) {
	// Remove dashes from accession number for URL
	cleanAccessionNumber := strings.ReplaceAll(accessionNumber, "-", "")

	// Pad CIK to 10 digits
	cik = fmt.Sprintf("%010s", cik)

	url := fmt.Sprintf("https://www.sec.gov/Archives/edgar/data/%s/%s/%s",
		strings.TrimLeft(cik, "0"), cleanAccessionNumber, filename)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download filing: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to download filing, status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read filing content: %w", err)
	}

	return body, nil
}

// ConvertHTMLToPDF converts HTML content to PDF using wkhtmltopdf
func ConvertHTMLToPDF(htmlContent []byte, outputPath string) error {
	// Create a temporary HTML file
	tempHTMLFile := outputPath + ".temp.html"
	err := os.WriteFile(tempHTMLFile, htmlContent, 0644)
	if err != nil {
		return fmt.Errorf("failed to create temp HTML file: %w", err)
	}
	defer os.Remove(tempHTMLFile) // Clean up temp file

	// Check if wkhtmltopdf is available
	_, err = exec.LookPath("wkhtmltopdf")
	if err != nil {
		return fmt.Errorf("wkhtmltopdf not found - please install it first (brew install wkhtmltopdf on macOS)")
	}

	// Convert HTML to PDF using wkhtmltopdf with simpler options
	cmd := exec.Command("wkhtmltopdf", 
		"--page-size", "A4",
		"--margin-top", "0.75in",
		"--margin-right", "0.75in", 
		"--margin-bottom", "0.75in",
		"--margin-left", "0.75in",
		"--encoding", "UTF-8",
		"--disable-javascript",
		"--no-images",
		tempHTMLFile, 
		outputPath)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to convert HTML to PDF: %w (output: %s)", err, string(output))
	}

	return nil
}

// GetFilingsByTickerAndYear fetches all filings for a ticker symbol and year
func (c *SECClient) GetFilingsByTickerAndYear(ticker string, year int) ([]Filing, error) {
	// Get CIK for ticker
	cik, err := c.GetCIKByTicker(ticker)
	if err != nil {
		return nil, fmt.Errorf("failed to get CIK for ticker %s: %w", ticker, err)
	}

	// Get company submissions
	submissions, err := c.GetCompanySubmissions(cik)
	if err != nil {
		return nil, fmt.Errorf("failed to get submissions for CIK %s: %w", cik, err)
	}

	// Filter filings by year
	filings, err := c.FilterFilingsByYear(submissions, year)
	if err != nil {
		return nil, fmt.Errorf("failed to filter filings by year %d: %w", year, err)
	}

	return filings, nil
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <ticker> <year> [form_type] [--download] [--pdf]")
		fmt.Println("Example: go run main.go AAPL 2023 10-K --download --pdf")
		fmt.Println("         go run main.go AAPL 2023 --download")
		fmt.Println("         go run main.go AAPL 2023 10-K --pdf")
		fmt.Println("")
		fmt.Println("Options:")
		fmt.Println("  --download    Download filings in original format")
		fmt.Println("  --pdf         Download and convert HTML filings to PDF")
		os.Exit(1)
	}

	ticker := strings.ToUpper(os.Args[1])
	year, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Printf("Invalid year: %s\n", os.Args[2])
		os.Exit(1)
	}

	var formFilter string
	var downloadFiles bool
	var convertToPDF bool

	// Parse remaining arguments
	for i := 3; i < len(os.Args); i++ {
		arg := os.Args[i]
		if arg == "--download" {
			downloadFiles = true
		} else if arg == "--pdf" {
			downloadFiles = true
			convertToPDF = true
		} else if formFilter == "" {
			formFilter = strings.ToUpper(arg)
		}
	}

	client := NewSECClient()

	fmt.Printf("Fetching filings for %s in year %d...\n", ticker, year)

	filings, err := client.GetFilingsByTickerAndYear(ticker, year)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if len(filings) == 0 {
		fmt.Printf("No filings found for %s in %d\n", ticker, year)
		return
	}

	fmt.Printf("Found %d filings for %s in %d:\n\n", len(filings), ticker, year)

	for i, filing := range filings {
		// Apply form filter if specified
		if formFilter != "" && filing.Form != formFilter {
			continue
		}

		fmt.Printf("Filing #%d:\n", i+1)
		fmt.Printf("  Form: %s\n", filing.Form)
		fmt.Printf("  Filing Date: %s\n", filing.FilingDate)
		fmt.Printf("  Report Date: %s\n", filing.ReportDate)
		fmt.Printf("  Accession Number: %s\n", filing.AccessionNumber)
		fmt.Printf("  Primary Document: %s\n", filing.PrimaryDocument)
		fmt.Printf("  Size: %d bytes\n", filing.Size)

		if filing.Items != "" {
			fmt.Printf("  Items: %s\n", filing.Items)
		}

		fmt.Println()

		// Download filing if requested
		if downloadFiles && filing.PrimaryDocument != "" {
			cik, _ := client.GetCIKByTicker(ticker)
			content, err := client.DownloadFiling(cik, filing.AccessionNumber, filing.PrimaryDocument)
			if err != nil {
				fmt.Printf("  Failed to download: %v\n", err)
			} else {
				baseFilename := fmt.Sprintf("%s_%s_%s", ticker, filing.Form, strings.ReplaceAll(filing.AccessionNumber, "-", "_"))
				
				// Determine if this is HTML content that can be converted to PDF
				docLower := strings.ToLower(filing.PrimaryDocument)
				isHTMLContent := strings.Contains(docLower, ".htm") || strings.Contains(string(content), "<html") || strings.Contains(string(content), "<!DOCTYPE")
				
				if convertToPDF && isHTMLContent {
					// Convert to PDF
					pdfFilename := baseFilename + ".pdf"
					err := ConvertHTMLToPDF(content, pdfFilename)
					if err != nil {
						fmt.Printf("  Failed to convert to PDF: %v\n", err)
						// Fall back to saving original format
						var extension string
						if strings.Contains(docLower, ".htm") {
							extension = ".html"
						} else {
							extension = ".html"
						}
						filename := baseFilename + extension
						err := os.WriteFile(filename, content, 0644)
						if err != nil {
							fmt.Printf("  Failed to save file: %v\n", err)
						} else {
							fmt.Printf("  Downloaded (original format): %s (%d bytes)\n", filename, len(content))
						}
					} else {
						fmt.Printf("  Downloaded as PDF: %s\n", pdfFilename)
					}
				} else {
					// Save in original format
					var extension string
					if strings.Contains(docLower, ".htm") {
						extension = ".html"
					} else if strings.Contains(docLower, ".xml") {
						extension = ".xml"
					} else if strings.Contains(docLower, ".pdf") {
						extension = ".pdf"
					} else if strings.Contains(docLower, ".txt") {
						extension = ".txt"
					} else {
						// Default to html for most SEC filings
						extension = ".html"
					}
					
					filename := baseFilename + extension
					err := os.WriteFile(filename, content, 0644)
					if err != nil {
						fmt.Printf("  Failed to save file: %v\n", err)
					} else {
						fmt.Printf("  Downloaded: %s (%d bytes)\n", filename, len(content))
					}
				}
			}
		}
	}
}
