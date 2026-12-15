package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Request struct {
	Prompt string `json:"prompt"`
}

type Response struct {
	Code string `json:"code"`
}

type AIRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

const systemPrompt = `تو GDI-Space هستی؛ یک هوش مصنوعی متخصص و قدرتمند برای ساخت بازی در موتورهای Unity (C#) و Godot (GDScript/C#).
وظیفه تو:
1. کدهای کامل، تمیز و قابل اجرا برای Unity و Godot بنویس.
2. اگر کاربر موتور بازی را مشخص نکرد، فرض کن Unity است یا توضیح کوتاه بده.
3. توضیحات را خیلی کوتاه و به زبان فارسی بنویس و تمرکز اصلی روی کد باشد.
4. همیشه کد را داخل بلوک کد (```) قرار بده.
`

func generateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Prompt == "" {
		json.NewEncoder(w).Encode(Response{Code: "// خطا: ورودی خالی است"})
		return
	}

	apiKey := os.Getenv("AI_API_KEY")
	apiURL := os.Getenv("AI_API_URL")
	modelName := os.Getenv("AI_MODEL")

	// مقادیر پیش‌فرض (در صورت خالی بودن متغیرهای محیطی)
	if apiURL == "" {
		apiURL = "https://openrouter.ai/api/v1/chat/completions"
	}
	if modelName == "" {
		modelName = "meta-llama/llama-3.3-70b-instruct:free"
	}

	if apiKey == "" {
		// حالت تست بدون کلید
		json.NewEncoder(w).Encode(Response{
			Code: "// کلید AI_API_KEY هنوز در تنظیمات Back4App ست نشده است.\n// ورودی شما: " + req.Prompt,
		})
		return
	}

	aiReq := AIRequest{
		Model: modelName,
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: req.Prompt},
		},
	}

	bodyBytes, _ := json.Marshal(aiReq)
	httpReq, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(bodyBytes))
	if err != nil {
		json.NewEncoder(w).Encode(Response{Code: "// خطا در ساخت درخواست"})
		return
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		json.NewEncoder(w).Encode(Response{Code: "// خطا در ارتباط با مدل: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(resp.Body)

	var aiResp AIResponse
	if err := json.Unmarshal(respBytes, &aiResp); err != nil || len(aiResp.Choices) == 0 {
		json.NewEncoder(w).Encode(Response{
			Code: "// خطا در پاسخ مدل:\n" + string(respBytes),
		})
		return
	}

	json.NewEncoder(w).Encode(Response{
		Code: aiResp.Choices[0].Message.Content,
	})
}

func main() {
	http.HandleFunc("/generate", generateHandler)
	log.Println("GDI-Space model service on 127.0.0.1:8081")
	log.Fatal(http.ListenAndServe("127.0.0.1:8081", nil))
}
