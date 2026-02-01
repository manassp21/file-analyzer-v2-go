package main

import(
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Stats struct{
	Lines int
	Words int
	Chars int
	Bytes int64
}

func analyzeFile(path string) (Stats, error){
	file, err := os.Open(path)
	if err != nil {
		return Stats{}, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return Stats{}, err
	}

	stats:=Stats{Bytes: info.Size()}
	scanner := bufio.NewScanner(file)

	for scanner.Scan(){
		line:= scanner.Text()
		stats.Lines++
		stats.Chars+=len(line)
		stats.Words+=len(strings.Fields(line))
	}

	return stats, scanner.Err()
}

func printStats(path string, stats Stats, showLines, showWords, showChars, showBytes bool) {
	fmt.Println( path)

	if showLines {
		fmt.Println("Lines:", stats.Lines)
	}
	if showWords {
		fmt.Println("Words:", stats.Words)
	}
	if showChars {
		fmt.Println("Characters:", stats.Chars)
	}
	if showBytes {
		fmt.Println("Bytes:", stats.Bytes)
	}
	fmt.Println("----------------------------")
}

func main(){
	filePath := flag.String("file", "", "Analyze a single file")
	dirPath := flag.String("dir", "", "Analyze all files in a directory")

	lines := flag.Bool("lines", false, "Show line count")
	words := flag.Bool("words", false, "Show word count")
	chars := flag.Bool("chars", false, "Show character count")
	bytes := flag.Bool("bytes", false, "Show byte size")
	all := flag.Bool("all", false, "Show all stats")

	flag.Parse()

	if *all {
		*lines, *words, *chars, *bytes = true, true, true, true
	}

	if *filePath == "" && *dirPath == "" {
		fmt.Println("Please provide -file or -dir")
		flag.Usage()
		return
	}

	if *filePath != "" {
		stats, err := analyzeFile(*filePath)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		printStats(*filePath, stats, *lines, *words, *chars, *bytes)
	}

	if *dirPath != "" {
		filepath.WalkDir(*dirPath, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			stats, err := analyzeFile(path)
			if err == nil {
				printStats(path, stats, *lines, *words, *chars, *bytes)
			}
			return nil
		})
	}
}