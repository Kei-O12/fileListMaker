# Project instructions

## Goal
Create a Windows desktop utility in Go.
The tool scans a selected directory and outputs folder names and file names in sorted order as either Markdown or CSV.

## Requirements
- Target OS: Windows
- Language: Go
- Output: single executable if possible
- GUI required
- Scan only immediate children of the selected directory, not recursive
- Sort by name ascending
- CSV has no header, one item per line
- Markdown uses "- " list format
- Keep code simple and maintainable

## UI
- Input path selector
- Output path selector
- Format selector: csv / md
- Export button

## Deliverables
- Source code
- go.mod
- README with build instructions