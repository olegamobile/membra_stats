package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Response structures
type TrainingData struct {
	OrgID          string `json:"org_id"`
	AssName        string `json:"ass_name"`
	TeaID          string `json:"tea_id"`
	TeaName        string `json:"tea_name"`
	TrnID          string `json:"trn_id"`
	TrnDate        string `json:"trn_date"`
	TrnType        string `json:"trn_type"`
	TrnPara        string `json:"trn_para"`
	TrnEducatedLdr string `json:"trn_educated_leader"`
	SpoCode        string `json:"spo_code"`
	SpoName        string `json:"spo_name"`
}

type ParticipantData struct {
	OrgID      string `json:"org_id"`
	AssName    string `json:"ass_name"`
	TeaID      string `json:"tea_id"`
	TrnID      string `json:"trn_id"`
	MemID      string `json:"mem_id"`
	MemSex     string `json:"mem_sex"`
	MemBirthdt string `json:"mem_birthdate"`
	TrnAge     string `json:"trn_age"`
	MemZipcode string `json:"mem_zipcode"`
	MemFirstNm string `json:"mem_firstname"`
	MemLastNm  string `json:"mem_lastname"`
}

type TrainingsResponse struct {
	Data []TrainingData `json:"data"`
}

type ParticipantsResponse struct {
	Data []ParticipantData `json:"data"`
}

type StatsResult struct {
	TotalTrainings    int            `json:"total_trainings"`
	TotalParticipant  int            `json:"total_participants"`
	ParticipantsByAge map[string]int `json:"participants_by_age"`
	AgeGroups         struct {
		Group0_6    int `json:"0_6"`
		Group7_12   int `json:"7_12"`
		Group13_25  int `json:"13_25"`
		Group26Plus int `json:"26_plus"`
	} `json:"age_groups"`
}

// Handler for the main page
func handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, indexHTML)
}

// Handler for fetching stats
func handleFetchStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		APIKey    string `json:"api_key"`
		StartDate string `json:"start_date"`
		EndDate   string `json:"end_date"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate inputs
	if req.APIKey == "" || req.StartDate == "" || req.EndDate == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Validate dates
	if _, err := time.Parse("2006-01-02", req.StartDate); err != nil {
		http.Error(w, "Invalid start date format (use YYYY-MM-DD)", http.StatusBadRequest)
		return
	}
	if _, err := time.Parse("2006-01-02", req.EndDate); err != nil {
		http.Error(w, "Invalid end date format (use YYYY-MM-DD)", http.StatusBadRequest)
		return
	}

	// Fetch trainings
	trainings, err := fetchTrainings(req.APIKey, req.StartDate, req.EndDate)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error fetching trainings: %v", err), http.StatusInternalServerError)
		return
	}

	// Fetch participants
	participants, err := fetchParticipants(req.APIKey, req.StartDate, req.EndDate)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error fetching participants: %v", err), http.StatusInternalServerError)
		return
	}

	// Filter trainings by type (exclude type "C")
	var filteredTrainings []TrainingData
	for _, t := range trainings {
		//if t.TrnType != "C" {
			filteredTrainings = append(filteredTrainings, t)
		//}
	}

	// Filter participants by training type and calculate age groups
	participantsByAge := make(map[string]int)
	var filteredParticipants []ParticipantData
	ageGroupCounts := struct {
		Group0_6    int
		Group7_12   int
		Group13_25  int
		Group26Plus int
	}{}

	trainingMap := make(map[string]bool)
	for _, t := range filteredTrainings {
		trainingMap[t.TrnID] = true
	}

	for _, p := range participants {
		if trainingMap[p.TrnID] {
			filteredParticipants = append(filteredParticipants, p)

			// Group by age
			age := p.TrnAge
			if age == "" || age == "0" {
				age = "Unknown"
			}
			participantsByAge[age]++

			// Calculate age group
			if age != "Unknown" {
				ageInt := 0
				_, err := fmt.Sscanf(age, "%d", &ageInt)
				if err == nil {
					if ageInt >= 0 && ageInt <= 6 {
						ageGroupCounts.Group0_6++
					} else if ageInt >= 7 && ageInt <= 12 {
						ageGroupCounts.Group7_12++
					} else if ageInt >= 13 && ageInt <= 25 {
						ageGroupCounts.Group13_25++
					} else if ageInt >= 26 {
						ageGroupCounts.Group26Plus++
					}
				}
			}
		}
	}

	// Create result
	result := StatsResult{
		TotalTrainings:    len(filteredTrainings),
		TotalParticipant:  len(filteredParticipants),
		ParticipantsByAge: participantsByAge,
	}
	result.AgeGroups.Group0_6 = ageGroupCounts.Group0_6
	result.AgeGroups.Group7_12 = ageGroupCounts.Group7_12
	result.AgeGroups.Group13_25 = ageGroupCounts.Group13_25
	result.AgeGroups.Group26Plus = ageGroupCounts.Group26Plus

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// Fetch trainings from Membra API
func fetchTrainings(apiKey, startDate, endDate string) ([]TrainingData, error) {
	url := fmt.Sprintf("https://api.membra.fi/v2/stats/training?trn_date_from=%s&trn_date_to=%s", startDate, endDate)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("X-Api-Key", apiKey)

	client := &http.Client{
		Timeout: time.Second * 10,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var trainingsResp TrainingsResponse
	if err := json.NewDecoder(resp.Body).Decode(&trainingsResp); err != nil {
		return nil, err
	}

	return trainingsResp.Data, nil
}

// Fetch participants from Membra API
func fetchParticipants(apiKey, startDate, endDate string) ([]ParticipantData, error) {
	url := fmt.Sprintf("https://api.membra.fi/v2/stats/training/participants?trn_date_from=%s&trn_date_to=%s", startDate, endDate)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Add("X-Api-Key", apiKey)

	client := &http.Client{
		Timeout: time.Second * 10,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var participantsResp ParticipantsResponse
	if err := json.NewDecoder(resp.Body).Decode(&participantsResp); err != nil {
		return nil, err
	}

	return participantsResp.Data, nil
}

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Membra Training Statistics</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            justify-content: center;
            align-items: center;
            padding: 20px;
        }
        .container {
            background: white;
            border-radius: 10px;
            box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
            max-width: 900px;
            width: 100%;
            padding: 40px;
        }
        h1 {
            color: #333;
            margin-bottom: 30px;
            text-align: center;
        }
        .form-group {
            margin-bottom: 20px;
        }
        label {
            display: block;
            margin-bottom: 8px;
            color: #555;
            font-weight: 600;
        }
        input[type="text"], input[type="date"] {
            width: 100%;
            padding: 12px;
            border: 2px solid #e0e0e0;
            border-radius: 5px;
            font-size: 14px;
            transition: border-color 0.3s;
        }
        input[type="text"]:focus, input[type="date"]:focus {
            outline: none;
            border-color: #667eea;
        }
        .form-row {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
        }
        .button-group {
            display: flex;
            gap: 10px;
            justify-content: center;
            margin-top: 30px;
        }
        button {
            padding: 12px 30px;
            font-size: 16px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            transition: all 0.3s;
            font-weight: 600;
        }
        .btn-primary {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
        }
        .btn-primary:hover {
            transform: translateY(-2px);
            box-shadow: 0 5px 15px rgba(102, 126, 234, 0.4);
        }
        .btn-reset {
            background: #f0f0f0;
            color: #333;
        }
        .btn-reset:hover {
            background: #e0e0e0;
        }
        .results {
            display: none;
            margin-top: 40px;
            padding-top: 30px;
            border-top: 2px solid #e0e0e0;
        }
        .results.active {
            display: block;
        }
        .stats-header {
            display: grid;
            grid-template-columns: repeat(2, 1fr);
            gap: 20px;
            margin-bottom: 30px;
        }
        .stat-card {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 20px;
            border-radius: 8px;
            text-align: center;
        }
        .stat-number {
            font-size: 32px;
            font-weight: bold;
            margin-bottom: 5px;
        }
        .stat-label {
            font-size: 14px;
            opacity: 0.9;
        }
        .age-breakdown {
            margin-top: 30px;
        }
        .age-breakdown h3 {
            color: #333;
            margin-bottom: 20px;
        }
        .age-groups {
            margin-top: 30px;
            margin-bottom: 30px;
        }
        .age-groups h3 {
            color: #333;
            margin-bottom: 20px;
        }
        .age-groups-table {
            width: 100%;
            border-collapse: collapse;
            margin-bottom: 20px;
        }
        .age-groups-table thead {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
        }
        .age-groups-table th {
            padding: 15px;
            text-align: left;
            font-weight: 600;
            font-size: 14px;
        }
        .age-groups-table tbody tr {
            border-bottom: 1px solid #e0e0e0;
            transition: background-color 0.2s;
        }
        .age-groups-table tbody tr:hover {
            background-color: #f8f9fa;
        }
        .age-groups-table td {
            padding: 15px;
            font-size: 16px;
        }
        .age-groups-table .age-range {
            font-weight: 600;
            color: #333;
        }
        .age-groups-table .age-count {
            color: #667eea;
            font-weight: bold;
            font-size: 18px;
        }
        .age-groups-table .age-percentage {
            color: #999;
            font-size: 13px;
        }
        .age-item {
            display: flex;
            justify-content: space-between;
            align-items: center;
            padding: 15px;
            background: #f8f9fa;
            border-radius: 5px;
            margin-bottom: 10px;
        }
        .age-label {
            font-weight: 600;
            color: #555;
        }
        .age-value {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 8px 16px;
            border-radius: 20px;
            font-weight: bold;
        }
        .error {
            display: none;
            background: #f8d7da;
            color: #721c24;
            padding: 15px;
            border-radius: 5px;
            margin-bottom: 20px;
            border: 1px solid #f5c6cb;
        }
        .error.active {
            display: block;
        }
        .loading {
            display: none;
            text-align: center;
            margin: 20px 0;
        }
        .loading.active {
            display: block;
        }
        .spinner {
            border: 4px solid #f3f3f3;
            border-top: 4px solid #667eea;
            border-radius: 50%;
            width: 40px;
            height: 40px;
            animation: spin 1s linear infinite;
            margin: 0 auto;
        }
        @keyframes spin {
            0% { transform: rotate(0deg); }
            100% { transform: rotate(360deg); }
        }
        @media (max-width: 600px) {
            .container { padding: 20px; }
            .form-row { grid-template-columns: 1fr; }
            .stats-header { grid-template-columns: 1fr; }
            .button-group { flex-direction: column; }
            button { width: 100%; }
            .age-groups-table th, .age-groups-table td {
                padding: 10px;
                font-size: 14px;
            }
            .age-groups-table .age-count {
                font-size: 16px;
            }
        }
        @media (max-width: 400px) {
            .age-groups-table {
                font-size: 13px;
            }
            .age-groups-table th, .age-groups-table td {
                padding: 8px;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>📊 Membra Training Statistics</h1>
        <div class="error" id="errorMsg"></div>
        <div class="loading" id="loading"><div class="spinner"></div><p>Loading...</p></div>
        <form id="statsForm">
            <div class="form-group">
                <label for="apiKey">API Key *</label>
                <input type="text" id="apiKey" name="apiKey" placeholder="Enter your Membra API key" required>
            </div>
            <div class="form-row">
                <div class="form-group">
                    <label for="startDate">Start Date *</label>
                    <input type="date" id="startDate" name="startDate" required>
                </div>
                <div class="form-group">
                    <label for="endDate">End Date *</label>
                    <input type="date" id="endDate" name="endDate" required>
                </div>
            </div>
            <div class="button-group">
                <button type="submit" class="btn-primary">Fetch Statistics</button>
                <button type="reset" class="btn-reset">Clear</button>
            </div>
        </form>
        <div class="results" id="results">
            <div class="stats-header">
                <div class="stat-card">
                    <div class="stat-number" id="totalTrainings">0</div>
                    <div class="stat-label">Total Trainings (Type ≠ C)</div>
                </div>
                <div class="stat-card">
                    <div class="stat-number" id="totalParticipants">0</div>
                    <div class="stat-label">Total Participants</div>
                </div>
            </div>
            <div class="age-groups">
                <h3>📊 Participants by Age Group</h3>
                <table class="age-groups-table">
                    <thead>
                        <tr>
                            <th>Age Range</th>
                            <th>Participants</th>
                            <th>Percentage</th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr>
                            <td class="age-range">0-6 Years</td>
                            <td class="age-count" id="ageGroup0_6">0</td>
                            <td class="age-percentage" id="ageGroupPct0_6">0%</td>
                        </tr>
                        <tr>
                            <td class="age-range">7-12 Years</td>
                            <td class="age-count" id="ageGroup7_12">0</td>
                            <td class="age-percentage" id="ageGroupPct7_12">0%</td>
                        </tr>
                        <tr>
                            <td class="age-range">13-25 Years</td>
                            <td class="age-count" id="ageGroup13_25">0</td>
                            <td class="age-percentage" id="ageGroupPct13_25">0%</td>
                        </tr>
                        <tr>
                            <td class="age-range">26+ Years</td>
                            <td class="age-count" id="ageGroup26Plus">0</td>
                            <td class="age-percentage" id="ageGroupPct26Plus">0%</td>
                        </tr>
                    </tbody>
                </table>
            </div>
            <div class="age-breakdown">
                <h3>📋 Individual Ages</h3>
                <div id="ageList"></div>
            </div>
        </div>
    </div>
    <script>
        document.getElementById('statsForm').addEventListener('submit', async (e) => {
            e.preventDefault();
            const apiKey = document.getElementById('apiKey').value;
            const startDate = document.getElementById('startDate').value;
            const endDate = document.getElementById('endDate').value;
            const errorMsg = document.getElementById('errorMsg');
            const loading = document.getElementById('loading');
            const results = document.getElementById('results');
            errorMsg.classList.remove('active');
            errorMsg.textContent = '';
            loading.classList.add('active');
            results.classList.remove('active');
            try {
                const response = await fetch('/api/stats', {
                    method: 'POST',
                    headers: {'Content-Type': 'application/json'},
                    body: JSON.stringify({api_key: apiKey, start_date: startDate, end_date: endDate})
                });
                if (!response.ok) {
                    const error = await response.text();
                    throw new Error(error);
                }
                const data = await response.json();
                document.getElementById('totalTrainings').textContent = data.total_trainings;
                document.getElementById('totalParticipants').textContent = data.total_participants;
                
                // Display age groups with percentages
                const totalParticipants = data.total_participants || 1;
                const group0_6 = data.age_groups['0_6'] || 0;
                const group7_12 = data.age_groups['7_12'] || 0;
                const group13_25 = data.age_groups['13_25'] || 0;
                const group26Plus = data.age_groups['26_plus'] || 0;
                
                document.getElementById('ageGroup0_6').textContent = group0_6;
                document.getElementById('ageGroupPct0_6').textContent = ((group0_6 / totalParticipants) * 100).toFixed(1) + '%';
                document.getElementById('ageGroup7_12').textContent = group7_12;
                document.getElementById('ageGroupPct7_12').textContent = ((group7_12 / totalParticipants) * 100).toFixed(1) + '%';
                document.getElementById('ageGroup13_25').textContent = group13_25;
                document.getElementById('ageGroupPct13_25').textContent = ((group13_25 / totalParticipants) * 100).toFixed(1) + '%';
                document.getElementById('ageGroup26Plus').textContent = group26Plus;
                document.getElementById('ageGroupPct26Plus').textContent = ((group26Plus / totalParticipants) * 100).toFixed(1) + '%';
                
                // Display individual ages
                const sortedAges = Object.keys(data.participants_by_age || {}).sort();
                const ageList = document.getElementById('ageList');
                ageList.innerHTML = '';
                sortedAges.forEach(age => {
                    const count = data.participants_by_age[age];
                    const ageItem = document.createElement('div');
                    ageItem.className = 'age-item';
                    ageItem.innerHTML = '<span class="age-label">Age: ' + age + '</span><span class="age-value">' + count + '</span>';
                    ageList.appendChild(ageItem);
                });
                results.classList.add('active');
            } catch (error) {
                errorMsg.textContent = 'Error: ' + error.message;
                errorMsg.classList.add('active');
            } finally {
                loading.classList.remove('active');
            }
        });
        const today = new Date();
        const thirtyDaysAgo = new Date(today.getTime() - 30 * 24 * 60 * 60 * 1000);
        document.getElementById('endDate').valueAsDate = today;
        document.getElementById('startDate').valueAsDate = thirtyDaysAgo;
    </script>
</body>
</html>`

func main() {
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/api/stats", handleFetchStats)

	log.Println("Server starting on http://localhost:8089")
	if err := http.ListenAndServe(":8089", nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
