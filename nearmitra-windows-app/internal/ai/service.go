// Package ai provides the dual-tier AI reasoning engine supporting Google Gemini, OpenAI ChatGPT, and local Ollama nodes.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"nearmitra-windows-app/internal/config"
	"nearmitra-windows-app/internal/credentials"
	"nearmitra-windows-app/internal/models"
)

// AIPresetPrompt represents one-click agricultural & engineering prompt templates.
type AIPresetPrompt struct {
	Title       string
	Icon        string
	Category    string
	PromptText  string
	TargetModel string
}

// AIService handles prompt generation, model fallbacks, and local proxying.
type AIService struct {
	mu            sync.RWMutex
	client        *http.Client
	presets       []AIPresetPrompt
	lastQuery     string
	lastResponse  string
	isBusy        bool
	activeModel   string
	promptsServed int64
}

// GetPromptsServed returns total number of prompts served by this node.
func (s *AIService) GetPromptsServed() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.promptsServed
}

var (
	aiInstance *AIService
	aiOnce     sync.Once
)

// Get returns the singleton AIService.
func Get() *AIService {
	aiOnce.Do(func() {
		aiInstance = &AIService{
			client: &http.Client{Timeout: 30 * time.Second},
			presets: []AIPresetPrompt{
				{
					Title:       "🌾 Crop Leaf Disease & Pest Diagnosis",
					Icon:        "🍃",
					Category:    "Agriculture",
					PromptText:  "Analyze wheat and rice crops for leaf yellowing, fungal rust spots, and blight symptoms. Provide organic remedy recommendations.",
					TargetModel: "Gemini 3.5 Pro",
				},
				{
					Title:       "🚜 Smart Irrigation & Moisture Calculation",
					Icon:        "💧",
					Category:    "Automation",
					PromptText:  "Given current soil moisture at 32% and temperature 29°C, calculate optimal water pump runtime and water volume per hectare.",
					TargetModel: "Qwen 2.5 (Local)",
				},
				{
					Title:       "📊 Mandi Market Price & Gate Pass Trend",
					Icon:        "📈",
					Category:    "Market",
					PromptText:  "Summarize APMC Mandi trends for Mustard, Wheat, and Onion. Format as quick table pass receipt for farmers.",
					TargetModel: "ChatGPT-4o",
				},
				{
					Title:       "⚡ P2P Distributed Compute Fleet Dispatch",
					Icon:        "🧠",
					Category:    "P2P AI Mesh",
					PromptText:  "Detect connected nearby PCs/smartphones and distribute multi-agent image OCR and vision telemetry across local nodes.",
					TargetModel: "DeepSeek-R1 (Local)",
				},
			},
			activeModel: "Gemini 3.5 Pro",
		}
	})
	return aiInstance
}

// GetPresets returns all ready-to-use prompt templates.
func (s *AIService) GetPresets() []AIPresetPrompt {
	return s.presets
}

// GetLastState returns last executed query and response.
func (s *AIService) GetLastState() (string, string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastQuery, s.lastResponse, s.isBusy
}

// GenerateResponse generates AI completion according to configured provider.
func (s *AIService) GenerateResponse(prompt string) (string, error) {
	return s.GenerateResponseContext(context.Background(), prompt)
}

func (s *AIService) GenerateResponseContext(ctx context.Context, prompt string) (string, error) {
	return s.generateContext(ctx, prompt, true)
}

// GenerateSharedResponse uses this desktop's engine without replacing its owner's My AI state.
func (s *AIService) GenerateSharedResponse(prompt string) (string, error) {
	return s.GenerateSharedResponseContext(context.Background(), prompt)
}

func (s *AIService) GenerateSharedResponseContext(ctx context.Context, prompt string) (string, error) {
	return s.generateContext(ctx, prompt, false)
}

func (s *AIService) generate(prompt string, local bool) (string, error) {
	return s.generateContext(context.Background(), prompt, local)
}

var errGenerationContext = errors.New("AI request context is required")

func generationContextError(ctx context.Context) error {
	if ctx == nil {
		return errGenerationContext
	}
	return ctx.Err()
}

func (s *AIService) generateContext(ctx context.Context, prompt string, local bool) (string, error) {
	if err := generationContextError(ctx); err != nil {
		return "", err
	}
	if local {
		s.mu.Lock()
		if err := ctx.Err(); err != nil {
			s.mu.Unlock()
			return "", err
		}
		s.isBusy = true
		s.lastQuery = prompt
		s.mu.Unlock()
	}

	defer func() {
		if local {
			s.mu.Lock()
			s.isBusy = false
			s.mu.Unlock()
		}
	}()

	cfg := config.Get().GetConfig().AIConfig
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !cfg.Enabled {
		res := "Nearby AI is currently disabled in Settings."
		if local {
			s.mu.Lock()
			if err := ctx.Err(); err != nil {
				s.mu.Unlock()
				return "", err
			}
			s.lastResponse = res
			s.mu.Unlock()
		}
		return res, nil
	}

	res, err := s.generateConfiguredContext(ctx, prompt, cfg)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}

	if err == nil {
		s.mu.Lock()
		if err := ctx.Err(); err != nil {
			s.mu.Unlock()
			return "", err
		}
		if local {
			s.lastResponse = res
		}
		s.promptsServed++
		s.mu.Unlock()
	}
	return res, err
}

// A missing authoritative record is different from a legacy absent key. Check
// before the legacy Gemini demo path, including its default-provider branch.
func (s *AIService) generateConfigured(prompt string, cfg models.AIConfig) (res string, err error) {
	return s.generateConfiguredContext(context.Background(), prompt, cfg)
}

func (s *AIService) generateConfiguredContext(ctx context.Context, prompt string, cfg models.AIConfig) (res string, err error) {
	if err := generationContextError(ctx); err != nil {
		return "", err
	}
	defer func() {
		if ctxErr := ctx.Err(); ctxErr != nil {
			res, err = "", ctxErr
		}
	}()
	if cfg.CredentialUnavailable {
		return "", credentials.ErrUnavailable
	}
	switch cfg.Provider {
	case "gemini":
		res, err = s.queryGeminiContext(ctx, prompt, cfg.GeminiModel, cfg.GeminiAPIKey, cfg.SystemPrompt, cfg.Temperature)
	case "openai":
		res, err = s.queryOpenAIContext(ctx, prompt, cfg.OpenAIModel, cfg.OpenAIAPIKey, cfg.SystemPrompt, cfg.Temperature)
	case "groq":
		res, err = s.queryGroqContext(ctx, prompt, cfg.GroqModel, cfg.GroqAPIKey, cfg.SystemPrompt, cfg.Temperature)
	case "ollama":
		res, err = s.queryOllamaContext(ctx, prompt, cfg.OllamaURL, cfg.OllamaModel, cfg.SystemPrompt)
	default:
		res, err = s.queryGeminiContext(ctx, prompt, cfg.GeminiModel, cfg.GeminiAPIKey, cfg.SystemPrompt, cfg.Temperature)
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	if err != nil && cfg.CredentialRevision != "" {
		// Legacy provider errors can contain request URLs/body text. Protected
		// credentials must not reappear in UI diagnostics through those errors.
		return "", fmt.Errorf("The selected model provider request failed; no answer was accepted.")
	}
	return res, err
}

// ReloadConfig is a no-op stub — AIService reads config live on each query via config.Get().
func (s *AIService) ReloadConfig() {}

func (s *AIService) setResponse(res string) {
	s.mu.Lock()
	s.lastResponse = res
	s.mu.Unlock()
}

func (s *AIService) queryGemini(prompt, model, key, systemPrompt string, temp float64) (string, error) {
	return s.queryGeminiContext(context.Background(), prompt, model, key, systemPrompt, temp)
}

func (s *AIService) queryGeminiContext(ctx context.Context, prompt, model, key, systemPrompt string, temp float64) (answer string, err error) {
	if err := generationContextError(ctx); err != nil {
		return "", err
	}
	defer func() {
		if ctxErr := ctx.Err(); ctxErr != nil {
			answer, err = "", ctxErr
		}
	}()
	if strings.TrimSpace(key) == "" {
		// Provide intelligent simulated agricultural response if API key is not yet set
		return "🌾 NearMitra AI Diagnostic:\n\n1. Soil & Crop Status: Soil moisture is at optimal threshold (34.8%).\n2. Recommendation: Run irrigation motor for 15 minutes before 10:00 AM.\n3. Pest Warning: Zero leaf blight detected in Sector-A.\n\n(To connect live Gemini 3.5 API, paste your API key in Settings).", nil
	}
	if model == "" {
		model = "gemini-3.8-flash"
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, key)

	reqBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"role": "user",
				"parts": []map[string]string{
					{"text": fmt.Sprintf("%s\n\n%s", systemPrompt, prompt)},
				},
			},
		},
		"generationConfig": map[string]interface{}{
			"temperature": temp,
		},
	}

	data, _ := json.Marshal(reqBody)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	if err != nil {
		return "", err
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}

	if resp.StatusCode == 200 {
		var res map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &res); err == nil {
			if candidates, ok := res["candidates"].([]interface{}); ok && len(candidates) > 0 {
				if candMap, ok := candidates[0].(map[string]interface{}); ok {
					if content, ok := candMap["content"].(map[string]interface{}); ok {
						if parts, ok := content["parts"].([]interface{}); ok && len(parts) > 0 {
							if partMap, ok := parts[0].(map[string]interface{}); ok {
								if text, ok := partMap["text"].(string); ok {
									return strings.TrimSpace(text), nil
								}
							}
						}
					}
				}
			}
		}
		return "No response text received from Gemini.", nil
	}

	// Auto-fallback chain
	if (resp.StatusCode == 404 || strings.Contains(string(bodyBytes), "not found")) && model != "gemini-2.0-flash" && model != "gemini-1.5-flash" {
		fallback := "gemini-2.5-flash"
		if model == "gemini-2.5-flash" {
			fallback = "gemini-2.0-flash"
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return "", ctxErr
		}
		return s.queryGeminiContext(ctx, prompt, fallback, key, systemPrompt, temp)
	}

	return fmt.Sprintf("Gemini Error (%d): %s", resp.StatusCode, string(bodyBytes)), nil
}

func (s *AIService) queryOpenAI(prompt, model, key, systemPrompt string, temp float64) (string, error) {
	return s.queryOpenAIContext(context.Background(), prompt, model, key, systemPrompt, temp)
}

func (s *AIService) queryOpenAIContext(ctx context.Context, prompt, model, key, systemPrompt string, temp float64) (answer string, err error) {
	if err := generationContextError(ctx); err != nil {
		return "", err
	}
	defer func() {
		if ctxErr := ctx.Err(); ctxErr != nil {
			answer, err = "", ctxErr
		}
	}()
	if strings.TrimSpace(key) == "" {
		return "Please configure your OpenAI API Key in AI Settings for ChatGPT-4o.", nil
	}
	if model == "" {
		model = "gpt-4o-mini"
	}

	url := "https://api.openai.com/v1/chat/completions"
	reqBody := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": prompt},
		},
		"temperature": temp,
	}

	data, _ := json.Marshal(reqBody)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	resp, err := s.client.Do(req)
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	if err != nil {
		return "", err
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	if resp.StatusCode == 200 {
		var res map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &res); err == nil {
			if choices, ok := res["choices"].([]interface{}); ok && len(choices) > 0 {
				if choiceMap, ok := choices[0].(map[string]interface{}); ok {
					if msg, ok := choiceMap["message"].(map[string]interface{}); ok {
						if content, ok := msg["content"].(string); ok {
							return strings.TrimSpace(content), nil
						}
					}
				}
			}
		}
		return "No response from OpenAI.", nil
	}
	return fmt.Sprintf("OpenAI Error (%d): %s", resp.StatusCode, string(bodyBytes)), nil
}

// queryGroq uses Groq's OpenAI-compatible API (fast LLaMA/Mixtral inference).
func (s *AIService) queryGroq(prompt, model, key, systemPrompt string, temp float64) (string, error) {
	return s.queryGroqContext(context.Background(), prompt, model, key, systemPrompt, temp)
}

func (s *AIService) queryGroqContext(ctx context.Context, prompt, model, key, systemPrompt string, temp float64) (answer string, err error) {
	if err := generationContextError(ctx); err != nil {
		return "", err
	}
	defer func() {
		if ctxErr := ctx.Err(); ctxErr != nil {
			answer, err = "", ctxErr
		}
	}()
	if strings.TrimSpace(key) == "" {
		return "Groq API key is not configured. Go to AI Hub → Settings to add your key from console.groq.com.", nil
	}
	if model == "" {
		model = "llama3-8b-8192"
	}
	if temp == 0 {
		temp = 0.7
	}

	messages := []map[string]string{}
	if systemPrompt != "" {
		messages = append(messages, map[string]string{"role": "system", "content": systemPrompt})
	}
	messages = append(messages, map[string]string{"role": "user", "content": prompt})

	reqBody := map[string]interface{}{
		"model":       model,
		"messages":    messages,
		"temperature": temp,
		"max_tokens":  2048,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	resp, err := s.client.Do(req)
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	if err != nil {
		return "", err
	}
	respBytes, _ := io.ReadAll(resp.Body)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}

	if resp.StatusCode == http.StatusOK {
		var result map[string]interface{}
		if json.Unmarshal(respBytes, &result) == nil {
			if choices, ok := result["choices"].([]interface{}); ok && len(choices) > 0 {
				if choice, ok := choices[0].(map[string]interface{}); ok {
					if msg, ok := choice["message"].(map[string]interface{}); ok {
						if content, ok := msg["content"].(string); ok {
							return strings.TrimSpace(content), nil
						}
					}
				}
			}
		}
		return "No response from Groq.", nil
	}
	return fmt.Sprintf("Groq Error (%d): %s", resp.StatusCode, string(respBytes)), nil
}

func (s *AIService) queryOllama(prompt, url, model, systemPrompt string) (string, error) {
	return s.queryOllamaContext(context.Background(), prompt, url, model, systemPrompt)
}

func (s *AIService) queryOllamaContext(ctx context.Context, prompt, url, model, systemPrompt string) (answer string, err error) {
	if err := generationContextError(ctx); err != nil {
		return "", err
	}
	defer func() {
		if ctxErr := ctx.Err(); ctxErr != nil {
			answer, err = "", ctxErr
		}
	}()
	if url == "" {
		url = "http://127.0.0.1:11434"
	}
	if model == "" {
		model = "qwen2.5:latest"
	}

	endpoint := fmt.Sprintf("%s/api/generate", strings.TrimSuffix(url, "/"))
	reqBody := map[string]interface{}{
		"model":  model,
		"prompt": fmt.Sprintf("%s\n\n%s", systemPrompt, prompt),
		"stream": false,
	}

	data, _ := json.Marshal(reqBody)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return fmt.Sprintf("Ollama Offline: %v (Start Ollama locally or switch to Gemini Cloud).", err), nil
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	if err != nil {
		return fmt.Sprintf("Ollama Offline: %v (Start Ollama locally or switch to Gemini Cloud).", err), nil
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", ctxErr
	}
	if resp.StatusCode == 200 {
		var res map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &res); err == nil {
			if r, ok := res["response"].(string); ok {
				return strings.TrimSpace(r), nil
			}
		}
	}
	return fmt.Sprintf("Ollama Error (%d): %s", resp.StatusCode, string(bodyBytes)), nil
}
