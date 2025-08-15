package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	var title string
	var showLatest bool
	flag.StringVar(&title, "T", "", "Title of the entry")
	flag.StringVar(&title, "title", "", "Title of the entry")
	flag.BoolVar(&showLatest, "latest", false, "Show the latest entry instead of creating a new one")
	flag.Parse()

	if showLatest {
		printLatestEntry()
		return
	}

	args := flag.Args()
	if len(args) == 0 {
		fmt.Println("Usage: go-remember-cli [-T title] <content> OR go-remember-cli --latest")
		os.Exit(1)
	}
	content := strings.Join(args, " ")
	createEntry(title, content)
}

func createEntry(title, content string) {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Could not determine home directory:", err)
		os.Exit(1)
	}
	dir := filepath.Join(home, "remember")
	if err := os.MkdirAll(dir, 0755); err != nil {
		fmt.Println("Could not create directory:", err)
		os.Exit(1)
	}

	now := time.Now()
	dateStr := now.Format("2006-01-02_15-04-05")
	fileTitle := title
	if fileTitle == "" {
		fileTitle = "entry"
	}
	fileTitle = strings.ReplaceAll(fileTitle, " ", "_")
	fileTitle = strings.ReplaceAll(fileTitle, "/", "-")
	filename := fmt.Sprintf("%s_%s.md", dateStr, fileTitle)
	filepath := filepath.Join(dir, filename)

	f, err := os.Create(filepath)
	if err != nil {
		fmt.Println("Could not create file:", err)
		os.Exit(1)
	}
	defer f.Close()

	if title != "" {
		fmt.Fprintf(f, "# %s\n\n", title)
	}
	fmt.Fprintf(f, "%s\n", content)

	fmt.Printf("Entry saved to %s\n", filepath)
}

func printLatestEntry() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Could not determine home directory:", err)
		os.Exit(1)
	}
	dir := filepath.Join(home, "remember")
	files, err := os.ReadDir(dir)
	if err != nil {
		fmt.Println("Could not read entries directory:", err)
		os.Exit(1)
	}
	var latest os.DirEntry
	var latestTime time.Time
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".md") {
			continue
		}
		// Parse time from filename
		parts := strings.SplitN(file.Name(), "_", 2)
		if len(parts) < 2 {
			continue
		}
		t, err := time.Parse("2006-01-02_15-04-05", parts[0])
		if err != nil {
			continue
		}
		if t.After(latestTime) {
			latestTime = t
			latest = file
		}
	}
	if latest == nil {
		fmt.Println("No entries found.")
		return
	}
	entryPath := filepath.Join(dir, latest.Name())
	data, err := os.ReadFile(entryPath)
	if err != nil {
		fmt.Println("Could not read latest entry:", err)
		os.Exit(1)
	}
	fmt.Printf("Latest entry (%s):\n\n%s\n", latest.Name(), string(data))
}
