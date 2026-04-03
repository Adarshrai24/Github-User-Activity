# 📊 GitHub Activity CLI

A simple command-line tool written in Go that fetches and displays a user's recent GitHub activity in a human-readable format.

## 🚀 Project Reference

This project is based on the roadmap.sh challenge:

https://roadmap.sh/projects/github-user-activity

The goal is to fetch a GitHub user's recent public events and show them in the terminal in a clean, readable way.

## ✨ Features

- Fetches public events of any GitHub user
- Groups events by type and repository
- Displays summarized activity such as:
  - Push events
  - Watch events
  - Create events
  - Other GitHub events
- Lightweight and fast
- Uses only Go standard library

## 🛠️ Tech Stack

- Go (Golang)
- GitHub REST API
- Standard libraries:
  - `net/http`
  - `encoding/json`
  - `io`
  - `os`
  - `fmt`

## 📦 Installation

### 1. Clone the repository

```bash 
git clone https://github.com/your-username/github-activity-cli.git
cd github-activity-cli
```

### 2. Build the project 
```Bash 
go build -o github-activity
```

### 3. Run the Program
```Bash 
./github-activity <github-username>
```

## ⚠️ Limitations
- Only fetches recent public events from GitHub
- GitHub API returns a limited number of events 
- No authentication token support yet 
- Output is not sorted 

## 🔮 Future Improvements
- Add sorting by event count or time 
- Support GitHub token authentication
- Improve output formatting 
- Add colored terminal output 
- Cache data 
- Export results to JSON 
