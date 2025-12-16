# Membra Training Statistics - Quick Reference Card

## 🚀 Start the App

```bash
# Option 1: Direct run
cd /Users/oleg.balandin/Desktop/work/membra_stats
go run main.go

# Option 2: Using built executable
./membra-stats
```

## 🌐 Open in Browser

```
http://localhost:8080
```

## 📋 Required Information

You'll need:
1. **API Key** from Membra (https://dev.membra.fi/)
2. **Start Date** in YYYY-MM-DD format
3. **End Date** in YYYY-MM-DD format

## 📊 What You Get

- **Total Trainings**: Count excluding type "C"
- **Total Participants**: Number of people in those trainings
- **Age Breakdown**: Participants grouped by age

## 🔍 Example Usage

```
API Key: abc123def456xyz789
Start Date: 2024-01-01
End Date: 2024-01-31

Results:
├── Total Trainings: 25
├── Total Participants: 156
└── By Age:
    ├── 18: 12
    ├── 19: 18
    ├── 20: 25
    └── Unknown: 101
```

## 📁 Project Files

```
membra_stats/
├── main.go                 # Main application (15KB)
├── membra-stats           # Executable (8.4MB)
├── go.mod                 # Go module file
├── README.md              # Full documentation
├── QUICKSTART.md          # Quick start guide
├── API_REFERENCE.md       # API details
├── PROJECT_SUMMARY.md     # Project overview
└── .gitignore             # Git configuration
```

## 🛠️ Building from Source

```bash
cd /Users/oleg.balandin/Desktop/work/membra_stats
go build -o membra-stats
```

## 📊 API Endpoints Used

```
GET https://api.membra.fi/v2/stats/training
    ?trn_date_from=YYYY-MM-DD&trn_date_to=YYYY-MM-DD
    
GET https://api.membra.fi/v2/stats/training/participants
    ?trn_date_from=YYYY-MM-DD&trn_date_to=YYYY-MM-DD
```

## 🔐 Security Notes

- API keys are NOT stored
- All communication uses HTTPS
- API key required each session
- No sensitive data logged

## ⚙️ Configuration

- **Port**: 8080 (localhost:8080)
- **Timeout**: 10 seconds per API call
- **Default Date Range**: Last 30 days

## ❌ Troubleshooting

| Issue | Solution |
|-------|----------|
| Invalid API key | Verify at https://dev.membra.fi/ |
| No data | Check date range has trainings |
| Date error | Use YYYY-MM-DD format |
| Connection error | Verify internet connection |
| Port in use | Change port in main.go |

## 📝 JSON Response Format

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

## 💡 Tips

- Default dates are pre-filled (last 30 days)
- Ages marked "Unknown" = no age data
- Type "C" trainings are auto-filtered
- Large date ranges may take longer
- Results are real-time from Membra API

## 🎓 Documentation

- `README.md` - Complete guide
- `QUICKSTART.md` - Step-by-step start
- `API_REFERENCE.md` - API configuration
- `PROJECT_SUMMARY.md` - Project overview

## 📞 Support

- **Membra API**: https://dev.membra.fi/
- **Go**: https://golang.org/
- **HTTP Debugging**: Use curl or Postman

## 🔗 Useful Links

- Main App: http://localhost:8080
- Membra Dev: https://dev.membra.fi/
- Membra Docs: https://dev.membra.fi/reference/

---

**App Status**: ✅ Ready to Use
**Build Status**: ✅ Compiled Successfully  
**Documentation**: ✅ Complete
