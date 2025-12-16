# Membra API Configuration Reference

## Getting Started with Membra API

### 1. Get Your API Key

1. Visit: https://dev.membra.fi/
2. Look for your organization settings
3. Navigate to API section
4. Generate or copy your API token (X-Api-Key header value)

### 2. API Endpoints Used

This application uses the following endpoints:

#### Get Trainings
```
GET /stats/training?trn_date_from=YYYY-MM-DD&trn_date_to=YYYY-MM-DD
Headers: X-Api-Key: YOUR_API_KEY
```

Response fields:
- `trn_id`: Training ID
- `trn_date`: Date of training
- `trn_type`: Type of training (we exclude "C")
- `tea_name`: Team name
- `ass_name`: Association name
- `spo_name`: Sport name

#### Get Participants
```
GET /stats/training/participants?trn_date_from=YYYY-MM-DD&trn_date_to=YYYY-MM-DD
Headers: X-Api-Key: YOUR_API_KEY
```

Response fields:
- `trn_id`: Training ID
- `mem_id`: Member ID
- `mem_firstname`: First name
- `mem_lastname`: Last name
- `mem_birthdate`: Birth date
- `trn_age`: Age (calculated)
- `mem_sex`: Gender

### 3. Filtering Rules

The application implements:

```
Include trainings WHERE:
  trn_date >= start_date 
  AND trn_date <= end_date
  AND trn_type != "C"

Include participants WHERE:
  trn_date >= start_date 
  AND trn_date <= end_date
  AND training's trn_type != "C"
```

### 4. Age Grouping

Participants are grouped by the `trn_age` field:
- If age is 0 or empty → "Unknown"
- Otherwise → Age value as string

### 5. Rate Limits

Membra API typically has rate limits. The application:
- Uses reasonable timeouts (10 seconds)
- Makes efficient requests
- Processes data in memory

## Error Codes from Membra API

- `200`: Success
- `400`: Bad request (invalid parameters)
- `401`: Unauthorized (invalid API key)
- `403`: Forbidden (no permission for resource)
- `404`: Not found
- `500`: Server error

## Date Format

All dates must be in ISO format: `YYYY-MM-DD`

Examples:
- 2024-01-15
- 2023-12-31
- 2024-06-30

## Example Request Flow

```
1. User enters API key and date range
2. Application validates inputs
3. GET /stats/training
   → Filters by date, excludes type "C"
   → Returns list of trainings
4. GET /stats/training/participants
   → Filters by date
   → Returns list of participants
5. Application filters participants by training IDs from step 3
6. Groups participants by age
7. Returns aggregated statistics
```

## Testing Your API Key

Use curl to test:

```bash
curl -H "X-Api-Key: YOUR_API_KEY" \
  "https://api.membra.fi/v2/stats/training?trn_date_from=2024-01-01&trn_date_to=2024-01-31"
```

## Documentation

Full Membra API documentation: https://dev.membra.fi/reference/

## Notes

- Keep your API key private
- Each request counts against your API quota
- Large date ranges may return thousands of records
- Consider implementing caching for frequently used date ranges
