package model

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type ChatRequest struct {
	Model          string          `json:"model"`
	Messages       []Message       `json:"messages"`
	Stream         bool            `json:"stream"`
	LogProbs       bool            `json:"logprobs,omitempty"`
	ResponseFormat *ResponseFormat `json:"response_format,omitempty"`
	Temperature    *float64        `json:"temperature,omitempty"`
	TopP           *float64        `json:"top_p,omitempty"`
	MaxTokens      *int            `json:"max_tokens,omitempty"`
	Seed           *int            `json:"seed,omitempty"`
	Stop           []string        `json:"stop,omitempty"`
}

type ResponseFormat struct {
	Type string `json:"type"`
}
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type StreamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
}

type ChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type ModelTestResult struct {
	Model           string        `json:"model"`
	TokenCount      int           `json:"tokenCount"`
	TTFT            time.Duration `json:"ttft"`
	GenerationSpeed float64       `json:"generationSpeed"`
	TotalLatency    time.Duration `json:"totalLatency"`
	Response        string        `json:"response"`
	Prompt          string        `json:"prompt"`
	ExpectedAnswer  string        `json:"expectedAnswer"`
}

func modelTesting(v string, data ModelData) (ModelTestResult, error) {
	client := &http.Client{}
	results := ModelTestResult{}
	payload := ChatRequest{
		Model:  data.Model,
		Stream: true,
		Messages: []Message{
			{Role: "user", Content: v},
		},
		Temperature: &data.Temperature,
		TopP:        &data.TopP,
		MaxTokens:   &data.MaxTokens,
		Seed:        &data.Seed,
		Stop:        data.Stop,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return results, fmt.Errorf("encode chat request: %w", err)
	}
	req, err := http.NewRequest("POST", data.URL, bytes.NewBuffer(body))
	if err != nil {
		return results, fmt.Errorf("create chat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	apiKey := data.APIKey

	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	startTime := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return results, fmt.Errorf("send chat request: %w", err)
	}

	var firstTokenTime time.Time
	tokenCount := 0
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	var responseBody strings.Builder
	var modelResponse strings.Builder

	fmt.Printf("Prompt: %s\nResponse:\n", v)
	for scanner.Scan() {
		line := scanner.Text()
		responseBody.WriteString(line)
		responseBody.WriteByte('\n')
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		chunkData := strings.TrimPrefix(line, "data: ")
		if chunkData == "[DONE]" {
			break
		}

		var chunk StreamChunk
		if err := json.Unmarshal([]byte(chunkData), &chunk); err != nil {
			resp.Body.Close()
			return results, fmt.Errorf("decode streaming response: %w", err)
		}

		if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
			if tokenCount == 0 {
				firstTokenTime = time.Now()
			}
			tokenCount++
			modelResponse.WriteString(chunk.Choices[0].Delta.Content)
			fmt.Print(chunk.Choices[0].Delta.Content)
		}
	}
	fmt.Println()
	if err := scanner.Err(); err != nil {
		resp.Body.Close()
		return results, fmt.Errorf("read streaming response: %w", err)
	}
	if err := resp.Body.Close(); err != nil {
		return results, fmt.Errorf("close streaming response: %w", err)
	}

	isNonStreaming := tokenCount == 0
	if isNonStreaming {
		var chatResponse ChatResponse
		responseText := strings.TrimSpace(responseBody.String())
		if err := json.Unmarshal([]byte(responseText), &chatResponse); err == nil {
			if chatResponse.Error != nil {
				return results, fmt.Errorf("chat API error: %s", chatResponse.Error.Message)
			}
			if len(chatResponse.Choices) > 0 && chatResponse.Choices[0].Message.Content != "" {
				content := chatResponse.Choices[0].Message.Content
				modelResponse.WriteString(content)
				fmt.Println(content)
				fmt.Println("Non-streaming response; token timing unavailable.")
			} else {
				return results, fmt.Errorf("no response content received (Content-Type: %s): %s", resp.Header.Get("Content-Type"), responseText)
			}
		} else {
			return results, fmt.Errorf("no response content received (Content-Type: %s): %s", resp.Header.Get("Content-Type"), responseText)
		}
	}

	endTime := time.Now()
	ttft := time.Duration(0)
	genDuration := time.Duration(0)
	if !firstTokenTime.IsZero() {
		ttft = firstTokenTime.Sub(startTime)
		genDuration = endTime.Sub(firstTokenTime)
	}
	totalDuration := endTime.Sub(startTime)
	tps := 0.0
	if genDuration > 0 {
		tps = float64(tokenCount-1) / genDuration.Seconds()
	}

	results = ModelTestResult{
		Model:           payload.Model,
		TokenCount:      tokenCount,
		TTFT:            ttft,
		GenerationSpeed: tps,
		TotalLatency:    totalDuration,
		Response:        modelResponse.String(),
		Prompt:          v,
	}

	return results, nil
}
