package main

import (
	"log"
	"os/exec"
	"strings"
)

type model struct {
	files    []string
	cursor   int
	selected map[int]bool
}

func initialModel() model {
	files := getUnstagedFiles()
	return model{
		files:    files,
		selected: make(map[int]bool),
	}
}

func getUnstagedFiles() []string {
	cmd := exec.Command("git", "diff", "--name-only")
	log.Println("Executing command to get unstaged files...", cmd.String())
	output, err := cmd.Output()
	if err != nil {
		log.Fatalf("Failed to get unstaged files: %v", err)
		return []string{}
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var files []string
	for _, line := range lines {
		if line != "" {
			files = append(files, line)
		}
	}
	return files
}

func main() {
	log.Println("Building gitadd tui...")

	m := initialModel()
	log.Printf("Unstaged files: %v", m.files)

}
