# Go File Analyzer v2 🗂️⚙️

A fast and simple **CLI-based file analyzer** written in **Go**.  
It analyzes a file and provides useful statistics like line count, word count, character count, file size, and metadata using command-line flags.

This is **Version 2**, built as a proper CLI tool using Go’s `flag`, `os`, and `bufio` packages.

---

## 🚀 Features

- Analyze any text file
- Count lines
- Count words
- Count characters
- Show file size
- Show file metadata (modified time, permissions)
- Flag-based CLI interface

---

# Project Structure
go-file-analyzer-v2/
├── main.go
├── go.mod
└── README.md


---

## Requirements

- Go 1.20 or later
- Any OS (Windows / Linux / macOS)

---

## How to Run

### Run directly using Go
```bash
go run main.go -file test.txt -lines -words -chars
