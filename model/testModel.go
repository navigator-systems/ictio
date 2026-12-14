package model

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"ictio/config"
	"io"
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

func ModelTesting(data config.IctioConfig) error {
	client := &http.Client{}

	for _, prompt := range data.Prompts {
		payload := ChatRequest{
			Model:  data.Model,
			Stream: true,
			Messages: []Message{
				{Role: "user", Content: prompt},
			},
			Temperature: &data.Temperature,
			TopP:        &data.TopP,
			MaxTokens:   &data.MaxTokens,
			Seed:        &data.Seed,
			Stop:        data.Stop,
		}

		body, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode chat request: %w", err)
		}
		req, err := http.NewRequest("POST", data.URL, bytes.NewBuffer(body))
		if err != nil {
			return fmt.Errorf("create chat request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		apiKey := data.APIKey

		if apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+apiKey)
		}

		startTime := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("send chat request: %w", err)
		}
		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			responseBody, readErr := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
			closeErr := resp.Body.Close()
			if readErr != nil {
				return fmt.Errorf("read error response (HTTP %s): %w", resp.Status, readErr)
			}
			if closeErr != nil {
				return fmt.Errorf("close error response (HTTP %s): %w", resp.Status, closeErr)
			}
			return fmt.Errorf("chat request failed (HTTP %s): %s", resp.Status, strings.TrimSpace(string(responseBody)))
		}

		var firstTokenTime time.Time
		tokenCount := 0
		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
		var responseBody strings.Builder

		fmt.Printf("Prompt: %s\nResponse:\n", prompt)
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
				return fmt.Errorf("decode streaming response: %w", err)
			}

			if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
				if tokenCount == 0 {
					firstTokenTime = time.Now()
				}
				tokenCount++
				fmt.Print(chunk.Choices[0].Delta.Content)
			}
		}
		fmt.Println()
		if err := scanner.Err(); err != nil {
			resp.Body.Close()
			return fmt.Errorf("read streaming response: %w", err)
		}
		if err := resp.Body.Close(); err != nil {
			return fmt.Errorf("close streaming response: %w", err)
		}

		if tokenCount == 0 {
			var chatResponse ChatResponse
			responseText := strings.TrimSpace(responseBody.String())
			if err := json.Unmarshal([]byte(responseText), &chatResponse); err == nil {
				if chatResponse.Error != nil {
					return fmt.Errorf("chat API error: %s", chatResponse.Error.Message)
				}
				if len(chatResponse.Choices) > 0 && chatResponse.Choices[0].Message.Content != "" {
					fmt.Println(chatResponse.Choices[0].Message.Content)
					fmt.Println("Non-streaming response; token timing unavailable.")
					continue
				}
			}
			return fmt.Errorf("no response content received (Content-Type: %s): %s", resp.Header.Get("Content-Type"), responseText)
		}

		endTime := time.Now()
		ttft := firstTokenTime.Sub(startTime)
		genDuration := endTime.Sub(firstTokenTime)
		totalDuration := endTime.Sub(startTime)
		tps := 0.0
		if genDuration > 0 {
			tps = float64(tokenCount-1) / genDuration.Seconds()
		}

		fmt.Printf("Model:            %s\n", payload.Model)
		fmt.Printf("Tokens Generated: %d\n", tokenCount)
		fmt.Printf("TTFT:             %v\n", ttft.Round(time.Millisecond))
		fmt.Printf("Generation Speed: %.2f tokens/sec\n", tps)
		fmt.Printf("Total Latency:    %v\n\n", totalDuration.Round(time.Millisecond))
	}
	return nil
}
