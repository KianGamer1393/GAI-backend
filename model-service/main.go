package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Request struct {
	Prompt string `json:"prompt"`
}

type Response struct {
	Code string `json:"code"`
}

func generateHandler(w http.ResponseWriter, r *http.Request) {
	var req Request
	json.NewDecoder(r.Body).Decode(&req)

	resp := Response{
		Code: "// مدل GDI-Space هنوز وصل نشده\n// ورودی شما: " + req.Prompt,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func main() {
	http.HandleFunc("/generate", generateHandler)
	log.Println("model service on 127.0.0.1:8081")
	log.Fatal(http.ListenAndServe("127.0.0.1:8081", nil))
}
