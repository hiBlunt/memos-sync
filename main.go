package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	RepoPath    string   `yaml:"repo_path"`
	ContentPath string   `yaml:"content_path"` // e.g., content/shuoshuo
	IncludeTags []string `yaml:"include_tags"`
	Host        string   `yaml:"host"`
	Port        int      `yaml:"port"`
	GitAutoPush bool     `yaml:"git_auto_push"`
	Tokens      []string `yaml:"tokens"`
}

type MemosWebhook struct {
	EventName string `json:"event_name"` // MEMO.CREATED, MEMO.UPDATED, MEMO.DELETED
	Memo      struct {
		ID        int    `json:"id"`
		Content   string `json:"content"`
		CreatedTs int64  `json:"created_ts"`
		UpdatedTs int64  `json:"updated_ts"`
		Resources []struct {
			Filename string `json:"filename"`
			URL      string `json:"url"`
			Type     string `json:"type"`
		} `json:"resources"`
	} `json:"memo"`
}

var config Config

func main() {
	loadConfig()

	http.HandleFunc("/webhook", handleWebhook)
	addr := fmt.Sprintf("%s:%d", config.Host, config.Port)
	fmt.Printf("Starting server on %s...\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func loadConfig() {
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		// Default config if file missing
		config = Config{
			RepoPath:    "..",
			ContentPath: "content/shuoshuo",
			IncludeTags: []string{"#博客"},
			Host:        "0.0.0.0",
			Port:        8080,
			GitAutoPush: false,
		}
		return
	}
	yaml.Unmarshal(data, &config)
}

func handleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload MemosWebhook
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	log.Printf("Received event: %s for memo ID: %d", payload.EventName, payload.Memo.ID)

	// Verify Token
	if !isAuthorized(r) {
		log.Println("Unauthorized: Invalid or missing token")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Filter by tag
	if !hasRequiredTag(payload.Memo.Content) {
		log.Println("Memo ignored: required tags not found.")
		w.WriteHeader(http.StatusOK)
		return
	}

	targetDir := filepath.Join(config.RepoPath, config.ContentPath, fmt.Sprintf("memos-%d", payload.Memo.ID))

	switch payload.EventName {
	case "MEMO.CREATED", "MEMO.UPDATED":
		err := processMemo(targetDir, payload)
		if err != nil {
			log.Printf("Error processing memo: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	case "MEMO.DELETED":
		log.Printf("Deleting directory: %s", targetDir)
		err := os.RemoveAll(targetDir)
		if err != nil {
			log.Printf("Error deleting memo: %v", err)
		}
	}

	if config.GitAutoPush {
		go gitSync()
	}

	w.WriteHeader(http.StatusOK)
}

func isAuthorized(r *http.Request) bool {
	if len(config.Tokens) == 0 {
		return true // No tokens configured, allow all
	}
	token := r.Header.Get("Authorization")
	if token == "" {
		return false
	}
	// Memos usually sends "Bearer <token>"
	token = strings.TrimPrefix(token, "Bearer ")
	for _, t := range config.Tokens {
		if t == token {
			return true
		}
	}
	return false
}

func hasRequiredTag(content string) bool {
	if len(config.IncludeTags) == 0 {
		return true
	}
	for _, tag := range config.IncludeTags {
		if strings.Contains(content, tag) {
			return true
		}
	}
	return false
}

func processMemo(dir string, payload MemosWebhook) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Download images
	for _, res := range payload.Memo.Resources {
		if strings.HasPrefix(res.Type, "image/") {
			err := downloadFile(res.URL, filepath.Join(dir, res.Filename))
			if err != nil {
				log.Printf("Failed to download resource: %v", err)
			}
		}
	}

	// Generate index.md
	createdTime := time.Unix(payload.Memo.CreatedTs, 0).Format(time.RFC3339)
	updatedTime := time.Unix(payload.Memo.UpdatedTs, 0).Format(time.RFC3339)

	frontmatter := fmt.Sprintf(`---
date: %s
memos_id: "%d"
created_at: "%s"
updated_at: "%s"
type: "shuoshuo"
---
%s
`, createdTime, payload.Memo.ID, createdTime, updatedTime, payload.Memo.Content)

	return os.WriteFile(filepath.Join(dir, "index.md"), []byte(frontmatter), 0644)
}

func downloadFile(url, path string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func gitSync() {
	log.Println("Syncing with Git...")
	commands := [][]string{
		{"git", "add", "."},
		{"git", "commit", "-m", "chore: sync memos"},
		{"git", "push"},
	}
	for _, cmd := range commands {
		c := exec.Command(cmd[0], cmd[1:]...)
		c.Dir = config.RepoPath
		if err := c.Run(); err != nil {
			log.Printf("Git command failed: %v", err)
			return
		}
	}
}
