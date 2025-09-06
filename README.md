# SEC Filing Downloader

A powerful command-line tool built in Go for fetching and downloading SEC filings with PDF conversion capabilities. This tool provides comprehensive access to both recent and archived SEC filings for any publicly traded company.

## Features

### Core Functionality
- ✅ **Company Lookup**: Search by ticker symbol (e.g., AAPL, MSFT, C)
- ✅ **Year-based Filtering**: Retrieve filings for any specific year
- ✅ **Form-type Filtering**: Filter by specific filing types (10-K, 8-K, 10-Q, etc.)
- ✅ **Recent & Archived Data**: Access both current and historical filings
- ✅ **PDF Conversion**: Convert HTML filings to well-formatted PDF documents
- ✅ **High-performance Search**: Optimized for companies with thousands of filings

### Advanced Features
- 🚀 **Smart Archive Search**: Automatically searches archived files when needed
- 🚀 **Early Exit Optimization**: Stops searching after finding specific forms (e.g., 10-K)
- 🚀 **Intelligent Date Filtering**: Only searches relevant archive files by date range
- 🚀 **Format Detection**: Automatically detects and handles HTML, XML, PDF, and text files
- 🚀 **Error Recovery**: Graceful handling of API failures with fallback options

## Installation

### Prerequisites
1. **Go** (version 1.21 or later)
2. **wkhtmltopdf** (for PDF conversion)

### Install wkhtmltopdf
```bash
# macOS (using Homebrew)
brew install wkhtmltopdf

# Ubuntu/Debian
sudo apt-get install wkhtmltopdf

# CentOS/RHEL
sudo yum install wkhtmltopdf
```

### Get the Tool
```bash
# Clone the repository
git clone <repository-url>
cd browseruseagent

# Build the executable
go build main.go
```

## Usage

### Basic Syntax
```bash
go run main.go <ticker> <year> [form_type] [options]
```

### Command Line Options
- `<ticker>`: Stock ticker symbol (required)
- `<year>`: Year to search (required)  
- `[form_type]`: Optional form filter (10-K, 8-K, 10-Q, etc.)
- `--download`: Download filings in original format
- `--pdf`: Download and convert HTML filings to PDF

### Examples

#### 1. List All Filings for a Year
```bash
# Show all Apple filings from 2023
go run main.go AAPL 2023

# Show all Citigroup filings from 2024
go run main.go C 2024
```

#### 2. Filter by Form Type
```bash
# Show only 10-K filings
go run main.go AAPL 2023 10-K

# Show only 8-K filings
go run main.go MSFT 2024 8-K

# Show only quarterly reports
go run main.go GOOGL 2023 10-Q
```

#### 3. Download Original Files
```bash
# Download Apple's 10-K in original HTML format
go run main.go AAPL 2023 10-K --download

# Download all Microsoft 8-K filings
go run main.go MSFT 2024 8-K --download
```

#### 4. Download as PDF
```bash
# Download Apple's 10-K as PDF
go run main.go AAPL 2023 10-K --pdf

# Download all Citigroup 8-K filings as PDFs
go run main.go C 2023 8-K --pdf
```

## Sample Output

### Listing Filings
```bash
$ go run main.go AAPL 2023 10-K

Fetching filings for AAPL in year 2023...
Found 1 filings for AAPL in 2023:

Filing #1:
  Form: 10-K
  Filing Date: 2023-11-03
  Report Date: 2023-09-30
  Accession Number: 0000320193-23-000106
  Primary Document: aapl-20230930.htm
  Size: 9569569 bytes
```

### PDF Download
```bash
$ go run main.go AAPL 2023 10-K --pdf

Fetching filings for AAPL in year 2023...
Found 1 filings for AAPL in 2023:

Filing #1:
  Form: 10-K
  Filing Date: 2023-11-03
  Report Date: 2023-09-30
  Accession Number: 0000320193-23-000106
  Primary Document: aapl-20230930.htm
  Size: 9569569 bytes

  Downloaded as PDF: AAPL_10-K_0000320193_23_000106.pdf
```

### Archived Filing Search
```bash
$ go run main.go C 2023 10-K --pdf

Fetching filings for C in year 2023...
No filings found in recent data for 2023 (form: 10-K), searching archived files...
Searching archive file: CIK0000831001-submissions-004.json (2023-12-28 to 2024-02-28)
Searching archive file: CIK0000831001-submissions-005.json (2023-10-02 to 2023-12-26)
Found 1 filings for C in 2023:

Filing #1:
  Form: 10-K
  Filing Date: 2023-02-27
  Report Date: 2022-12-31
  Accession Number: 0000831001-23-000037
  Primary Document: c-20221231.htm
  Size: 89455198 bytes

  Downloaded as PDF: C_10-K_0000831001_23_000037.pdf
```

## Common Filing Types

| Form Type | Description | Frequency |
|-----------|-------------|-----------|
| **10-K** | Annual report | Once per year |
| **10-Q** | Quarterly report | 3 times per year |
| **8-K** | Current report (material events) | As needed |
| **DEF 14A** | Proxy statement | Annual (before shareholder meetings) |
| **13F** | Institutional holdings | Quarterly (for large institutions) |
| **4** | Statement of changes in beneficial ownership | As needed |
| **SC 13G** | Beneficial ownership report | Annual/as needed |

## Performance & Scaling

### Optimized for High-Volume Filers
The tool is specifically optimized for companies that file thousands of documents per year (like major banks):

- **Citigroup**: 10,546+ filings in 2023
- **JPMorgan**: 8,000+ filings annually
- **Bank of America**: 7,500+ filings annually

### Performance Features
- **Smart Filtering**: Filters during data extraction, not display
- **Early Exit**: Stops after finding specific forms when appropriate
- **Archive Intelligence**: Only searches relevant archived files by date
- **Memory Efficient**: Processes filings in streams rather than loading all at once

## Architecture

### Data Flow
```
Ticker Symbol → CIK Lookup → Company Submissions → Filing Filter → Download → PDF Convert
```

### Components
1. **SECClient**: HTTP client with proper headers and rate limiting
2. **Filing Extraction**: Processes both recent and archived filing data
3. **Form Filtering**: Optimized search with early exit capabilities
4. **Download Engine**: Handles various file formats and conversions
5. **PDF Converter**: Uses wkhtmltopdf for high-quality document conversion

## Error Handling

The tool includes comprehensive error handling:

- **Network Issues**: Automatic retries with exponential backoff
- **API Limitations**: Respects SEC rate limits and guidelines  
- **Missing Data**: Graceful handling of incomplete filings
- **Conversion Failures**: Falls back to original format if PDF conversion fails
- **Archive Access**: Continues searching if individual archive files fail

## Limitations

1. **Rate Limiting**: Respects SEC API guidelines (10 requests per second)
2. **PDF Quality**: Complex tables in SEC filings may not render perfectly
3. **Historical Data**: Very old filings (pre-1995) may have limited availability
4. **File Size**: Very large filings (>100MB) may take time to process

## API Compliance

This tool complies with SEC API guidelines:
- Uses proper User-Agent headers
- Implements reasonable rate limiting
- Follows SEC's data usage policies
- Respects robots.txt and terms of service

## Troubleshooting

### Common Issues

#### "wkhtmltopdf not found"
```bash
# Install wkhtmltopdf
brew install wkhtmltopdf  # macOS
sudo apt-get install wkhtmltopdf  # Ubuntu
```

#### "No filings found"
- Verify the ticker symbol is correct
- Check if the company was public during that year
- Try different years or broader searches

#### "Failed to convert to PDF"
- The tool will automatically fall back to original format
- Some complex SEC filings don't convert well to PDF
- Try using `--download` instead of `--pdf`

#### Slow Performance
- Use form filters for faster searches: `go run main.go TICKER YEAR FORM`
- Avoid searching all filings for high-volume filers without filters

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Disclaimer

This tool is for educational and research purposes. Always verify important financial information through official SEC sources. The authors are not responsible for any financial decisions made based on data retrieved using this tool.

## Acknowledgments

- SEC for providing comprehensive public access to filing data
- wkhtmltopdf team for the PDF conversion engine
- Go community for excellent HTTP and JSON libraries