# Membra Training Statistics Web App - Project Summary

## 📋 Project Overview

A complete Go web application that connects to the Membra API to fetch training data and participant information, then provides statistical analysis of trainings and their participants.

## 🎯 What It Does

1. **Accepts User Input**
   - API key for Membra authentication
   - Start date for the analysis period
   - End date for the analysis period

2. **Fetches Data from Membra API**
   - Retrieves training records within the date range
   - Retrieves participant records within the date range
   - Handles API authentication and errors

3. **Processes and Filters Data**
   - Excludes trainings with type "C"
   - Filters participants to only those in non-"C" trainings
   - Calculates age groups for participants

4. **Displays Statistics**
   - Total count of trainings (type ≠ "C")
   - Total count of participants
   - Breakdown of participants by age group

## 📁 File Structure

```
membra_stats/
├── main.go              # Main Go application
├── go.mod              # Go module definition
├── README.md           # Comprehensive documentation
├── QUICKSTART.md       # Quick start guide
├── API_REFERENCE.md    # API configuration reference
└── .gitignore          # Git ignore file
```

## 🚀 Getting Started

### 1. Run the Application

```bash
cd /Users/oleg.balandin/Desktop/work/membra_stats
go run main.go
```

### 2. Open in Browser

Navigate to: `http://localhost:8080`

### 3. Use the App

1. Enter your Membra API key (from https://dev.membra.fi/)
2. Select start and end dates
3. Click "Fetch Statistics"
4. View the results showing training and participant statistics

## 💻 Technology Stack

- **Backend**: Go 1.21+
- **Frontend**: HTML5, CSS3, Vanilla JavaScript
- **API**: Membra API v2
- **Server**: Built-in Go HTTP server

## 🔧 Features

✅ **User-Friendly Interface**
- Beautiful gradient design
- Responsive layout (works on mobile)
- Real-time error messages
- Loading indicators

✅ **Data Processing**
- Fetches training and participant data
- Filters trainings by type (excludes "C")
- Groups participants by age
- Handles missing/unknown ages

✅ **Error Handling**
- Invalid API key detection
- Date format validation
- Network error handling
- Timeout management

✅ **Performance**
- Efficient API calls
- Client-side rendering
- JSON responses
- Fast data aggregation

## 📊 Output Example

```json
{
  "total_trainings": 25,
  "total_participants": 156,
  "participants_by_age": {
    "18": 12,
    "19": 18,
    "20": 25,
    "Unknown": 101
  }
}
```

## 🔐 Security

- API keys are not stored
- HTTPS used for Membra API communication
- No sensitive data logged
- Input validation on all fields

## 📚 Documentation Included

1. **README.md** - Complete guide with features, requirements, usage
2. **QUICKSTART.md** - Quick start with step-by-step instructions
3. **API_REFERENCE.md** - Membra API details and configuration

## 🛠️ Building for Production

```bash
# Build executable
go build -o membra-stats

# Run it
./membra-stats
```

The application will be available at `http://localhost:8080`

## 🎨 UI Features

- Modern gradient design (purple theme)
- Responsive card layout
- Interactive form with date pickers
- Real-time statistics display
- Age breakdown with visual indicators
- Loading spinner during API calls
- Clear error messages

## 📝 Code Quality

- Well-commented Go code
- Proper error handling
- Type-safe JSON marshaling
- Clean separation of concerns
- Follows Go conventions

## 🔗 API Integration

The app integrates with Membra API:
- `GET /stats/training` - Fetch training data
- `GET /stats/training/participants` - Fetch participant data

Both endpoints require:
- `X-Api-Key` header for authentication
- `trn_date_from` and `trn_date_to` query parameters

## 🎓 Learning Resources

- Membra API docs: https://dev.membra.fi/reference/
- Go documentation: https://golang.org/doc/
- HTTP client usage: https://golang.org/pkg/net/http/

## ✅ Requirements Met

✓ Web app that requests API key
✓ Start date and end date input
✓ Fetches data from Membra API stats endpoints
✓ Shows total number of trainings (type ≠ "C")
✓ Shows total amount of participations/participants
✓ Splits/groups participants by age
✓ Includes total count display
✓ Beautiful, responsive UI
✓ Comprehensive documentation

## 🚦 Next Steps

1. Get your Membra API key from https://dev.membra.fi/
2. Run the application: `go run main.go`
3. Open http://localhost:8080 in your browser
4. Enter API key and date range
5. Click "Fetch Statistics" to see the results

## 📞 Support

- For Membra API issues: https://dev.membra.fi/
- For Go issues: https://golang.org/
- Check API_REFERENCE.md for configuration help

---

**Project Ready for Use!** 🎉
