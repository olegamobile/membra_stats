# Membra Training Statistics Web App

A Go web application that fetches training data from the Membra API and displays statistics about trainings and participants.

## Features

- **API Key Input**: Securely enter your Membra API key
- **Date Range Selection**: Choose start and end dates for the period you want to analyze
- **Training Statistics**: 
  - Total number of trainings (excluding type "C")
  - Total number of participants
  - Breakdown of participants by age group
- **Modern UI**: Beautiful, responsive interface
- **Error Handling**: Clear error messages for API issues

## Requirements

- Go 1.21 or higher
- Valid Membra API key from https://dev.membra.fi/

## Installation & Running

### 1. Using Go directly

```bash
cd /Users/oleg.balandin/Desktop/work/membra_stats
go run main.go
```

### 2. Building an executable

```bash
cd /Users/oleg.balandin/Desktop/work/membra_stats
go build -o membra-stats
./membra-stats
```

### 3. Access the application

Open your browser and navigate to:
```
http://localhost:8080
```

## Usage

1. **Enter API Key**: Paste your Membra API key (get it from https://dev.membra.fi/)
2. **Select Date Range**: Choose the start and end dates for the period you want to analyze
3. **Click "Fetch Statistics"**: The app will query the Membra API and display:
   - Total number of trainings (with type ≠ "C")
   - Total number of participants in those trainings
   - Breakdown of participants grouped by age

## API Endpoints Used

The application uses the following Membra API endpoints:

- `GET /stats/training` - Fetches training data for a date range
- `GET /stats/training/participants` - Fetches participant data for a date range

### Query Parameters

Both endpoints accept:
- `trn_date_from` (required): Start date in YYYY-MM-DD format
- `trn_date_to` (required): End date in YYYY-MM-DD format

## What the App Does

1. Fetches all trainings within the specified date range
2. Filters out trainings with type "C"
3. Fetches all participants for trainings within the date range
4. Filters participants to only include those from non-"C" trainings
5. Groups participants by age (from `trn_age` field)
6. Displays:
   - Total filtered trainings count
   - Total participant count
   - Participants split by age group

## Architecture

```
Web App (Browser)
    ↓
Go Backend (main.go)
    ├── GET / → Serves HTML/CSS/JS
    ├── POST /api/stats → Processes request
    │   ├── Fetches /stats/training
    │   ├── Fetches /stats/training/participants
    │   ├── Filters by training type
    │   ├── Groups by age
    │   └── Returns JSON response
    └── Makes HTTP requests to Membra API

Membra API
    ├── /stats/training
    └── /stats/training/participants
```

## Response Format

The API returns a JSON object with:

```json
{
  "total_trainings": 15,
  "total_participants": 42,
  "participants_by_age": {
    "18": 5,
    "19": 8,
    "20": 12,
    "Unknown": 17
  }
}
```

## Error Handling

The application handles:
- Invalid API keys (API will return 401)
- Invalid date formats
- Network errors
- Missing required fields

## Notes

- Default date range is set to the last 30 days
- The API key is sent via the `X-Api-Key` header to Membra API
- All dates must be in YYYY-MM-DD format
- Trainings with type "C" are automatically excluded from the count
- Participants without age data are grouped as "Unknown"

## Security

- API keys are sent via HTTPS to Membra API
- The app does not store API keys
- All communication with Membra API uses proper headers

## Troubleshooting

### "Invalid API key" error
- Check that your API key is correct
- Verify the API key has proper permissions

### No data returned
- Check that the date range has trainings
- Verify the trainings are not all of type "C"

### Date format error
- Ensure dates are in YYYY-MM-DD format
- Example: 2024-01-15 (not 01/15/2024)

## License

This application is provided as-is for use with Membra API.
