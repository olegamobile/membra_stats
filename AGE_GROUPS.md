# Age Group Statistics Update

## What's New

The Membra Training Statistics app now includes **age group statistics** in addition to individual age breakdown.

### Age Groups Added

1. **0-6 Years** - Young children
2. **7-12 Years** - School-age children  
3. **13-25 Years** - Youth
4. **26+ Years** - Adults

### Features

✅ **Age Group Cards** - Display total participants in each age group
✅ **Visual Design** - Gradient cards with clear labels and counts
✅ **Individual Ages** - Still shows breakdown by individual age
✅ **Responsive Layout** - Adjusts to 2 columns on tablet, 1 column on mobile
✅ **Automatic Calculation** - Groups are calculated from `trn_age` field

### JSON Response Format

The API now returns:

```json
{
  "total_trainings": 25,
  "total_participants": 156,
  "age_groups": {
    "0_6": 5,
    "7_12": 18,
    "13_25": 42,
    "26_plus": 91
  },
  "participants_by_age": {
    "18": 12,
    "19": 18,
    "20": 25,
    "Unknown": 101
  }
}
```

### Display Layout

**Results section now shows:**
1. Total Trainings & Total Participants (stats cards at top)
2. **Age Groups** (new section with 4 group cards)
3. Individual Ages (detail breakdown)

### Age Group Logic

```
0-6:    age >= 0 AND age <= 6
7-12:   age >= 7 AND age <= 12
13-25:  age >= 13 AND age <= 25
26+:    age >= 26
```

Participants with unknown age are not counted in age groups but appear in individual age breakdown.

### Building & Running

```bash
cd /Users/oleg.balandin/Desktop/work/membra_stats
go build -o membra-stats
./membra-stats
```

Then visit: `http://localhost:8080`

### CSS Changes

- Added `.age-groups` section styling
- Added `.age-groups-grid` for 4-column layout
- Added `.age-group-card` for individual group display
- Added `.age-group-label` and `.age-group-value` styles
- Updated responsive media queries for mobile display

### JavaScript Changes

- Updated form submission handler to display age groups
- Extracts `age_groups` from JSON response
- Populates individual age group counters
- Maintains individual age breakdown below

---

**Status**: ✅ Complete and tested
