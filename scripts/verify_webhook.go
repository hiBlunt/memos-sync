package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

type WebhookPayload struct {
	EventName string `json:"event_name"`
	Memo      struct {
		ID        int    `json:"id"`
		Content   string `json:"content"`
		CreatedTs int64  `json:"created_ts"`
		UpdatedTs int64  `json:"updated_ts"`
	} `json:"memo"`
}

func main() {
	// 1. Test Create with tag
	sendPayload("MEMO.CREATED", 101, "Hello #博客", true)
	time.Sleep(1 * time.Second)
	checkFileExists(101, true)

	// 2. Test Create without tag (should be ignored)
	sendPayload("MEMO.CREATED", 102, "Hello world", true)
	time.Sleep(1 * time.Second)
	checkFileExists(102, false)

	// 3. Test Update
	sendPayload("MEMO.UPDATED", 101, "Updated #博客 content", true)
	time.Sleep(1 * time.Second)
	checkFileContent(101, "Updated #博客 content")

	// 4. Test Delete
	sendPayload("MEMO.DELETED", 101, "", true)
	time.Sleep(1 * time.Second)
	checkFileExists(101, false)

	fmt.Println("\nVerification finished!")
}

func sendPayload(event string, id int, content string, success bool) {
	fmt.Printf("Sending %s for ID %d... ", event, id)
	payload := WebhookPayload{
		EventName: event,
	}
	payload.Memo.ID = id
	payload.Memo.Content = content
	payload.Memo.CreatedTs = time.Now().Unix()
	payload.Memo.UpdatedTs = time.Now().Unix()

	data, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "http://localhost:8080/webhook", bytes.NewBuffer(data))
	req.Header.Set("Authorization", "Bearer your-secret-token-1")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("FAILED: %v\n", err)
		return
	}
	defer resp.Body.Close()
	fmt.Printf("Response: %s\n", resp.Status)
}

func checkFileExists(id int, expected bool) {
	// Using the path specified in the user's config.yaml
	path := filepath.Join("..", "hugo-theme-simple", "exampleSite", "content", "shuoshuo", fmt.Sprintf("memos-%d", id), "index.md")
	_, err := os.Stat(path)
	exists := !os.IsNotExist(err)
	if exists == expected {
		fmt.Printf("CHECK: ID %d existence is %v (AS EXPECTED)\n", id, exists)
	} else {
		fmt.Printf("CHECK: ID %d existence is %v (FAILED, expected %v)\n", id, exists, expected)
	}
}

func checkFileContent(id int, expectedContent string) {
	path := filepath.Join("..", "hugo-theme-simple", "exampleSite", "content", "shuoshuo", fmt.Sprintf("memos-%d", id), "index.md")
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("CHECK: ID %d content FAILED: %v\n", id, err)
		return
	}
	if bytes.Contains(data, []byte(expectedContent)) {
		fmt.Printf("CHECK: ID %d content contains expected text (AS EXPECTED)\n", id)
	} else {
		fmt.Printf("CHECK: ID %d content FAILED to find expected text for ID %d\n", id, id)
	}
}
