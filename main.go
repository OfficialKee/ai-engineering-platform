package main

import (
	"fmt"
	"net/http"
	"strings"
)

func main() {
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
	fmt.Println(resp.Body)

}
