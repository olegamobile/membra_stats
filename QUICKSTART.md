# Quick Start Guide

## 1. Installation

```bash
# Navigate to project directory
cd /Users/oleg.balandin/Desktop/work/membra_stats

# Download dependencies (if needed)
go mod download

# Run the application
go run main.go
```

## 2. Access the Web App

Open your browser and go to:
```
http://localhost:8080
```

## 3. Using the App

### Step 1: Enter Your API Key
- Get your API key from Membra: https://dev.membra.fi/
- Navigate to Settings → API Keys
- Copy your token and paste it in the "API Key" field

### Step 2: Select Date Range
- **Start Date**: Beginning of the period you want to analyze
- **End Date**: End of the period you want to analyze
- Default is set to last 30 days

### Step 3: Fetch Statistics
- Click the "Fetch Statistics" button
- The app will query the Membra API and process the data
- Results display:
  - **Total Trainings**: Count of trainings with type ≠ "C"
  - **Total Participants**: Number of people in those trainings
  - **Participants by Age**: Breakdown grouped by age

## Example

```
Date Range: 2024-01-01 to 2024-01-31
Results:
- Total Trainings (Type ≠ C): 25
- Total Participants: 156
- Breakdown:
  Age 18: 12 participants
  Age 19: 18 participants
  Age 20: 25 participants
  Unknown: 101 participants
```

## Features

✅ **Real-time data**: Fetches latest data from Membra API
✅ **Filtering**: Automatically excludes type "C" trainings
✅ **Age grouping**: Organizes participants by age
✅ **Error handling**: Clear messages for any issues
✅ **Responsive design**: Works on desktop and mobile

## Tips

- Set a reasonable date range for faster results
- The API may take a few seconds for large date ranges
- Ages marked as "Unknown" are participants without age data
- API key is never stored - use a new one each session

## Support

For issues with:
- **Membra API**: Visit https://dev.membra.fi/
- **Go**: Visit https://golang.org/
- **Application**: Check the main.go file for the implementation

## Building for Production

```bash
# Build executable
go build -o membra-stats

# Run the executable
./membra-stats

# Access at http://localhost:8080
```

## Stopping the Server

Press `Ctrl+C` in the terminal where the app is running.
