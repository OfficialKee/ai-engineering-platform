package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func main() {
	type ChatResponse struct {
		ID      string `json:"id"`
		Model   string `json:"model"`
		Choices []struct {
			Index   int `json:"index"`
			Message struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	client := &http.Client{}

	data := strings.NewReader(`{
    "model": "YOUR_MODEL_ID",
    "messages": [
        {
            "role": "system",
            "content": "You are a senior Go engineer."
        },
        {
            "role": "user",
            "content": "Explain Go interfaces in three sentences."
        }
    ],
    "temperature": 0.2
}`)

	req, err := http.NewRequest("POST", "http://127.0.0.1:1234/v1/chat/completions", data)
	if err != nil {
		fmt.Println(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
	}
	defer resp.Body.Close()

	var aiResponse ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&aiResponse); err != nil {
		fmt.Println(err)
	}
	fmt.Println(aiResponse.Choices[0].Message.Content)

}
