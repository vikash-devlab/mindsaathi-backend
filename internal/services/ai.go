package services

import (
	"context"
)

// AIService encapsulates safety checks and LLM calls.
type AIService struct{}

func NewAIService() AIService {
	return AIService{}
}

// GenerateResponse applies input/output safety and returns a reply string.
func (s AIService) GenerateResponse(ctx context.Context, userID, input string) (string, bool, error) {
	if s.isUnsafeInput(input) {
		return s.safeFallback(), true, nil
	}

	// TODO: Build personalized prompt with user context.
	// TODO: Call OpenAI chat completion with system + user messages.
	reply := "This is a placeholder AI response. Personalization and safety moderation will be applied in production."

	if s.isUnsafeOutput(reply) {
		return s.safeFallback(), true, nil
	}

	return reply, false, nil
}

func (s AIService) isUnsafeInput(text string) bool {
	// TODO: wire OpenAI moderation input check.
	return text == ""
}

func (s AIService) isUnsafeOutput(text string) bool {
	// TODO: wire OpenAI moderation output check.
	return false
}

func (s AIService) safeFallback() string {
	return "I care about your wellbeing. If you are in danger or considering self-harm, please reach out to local helplines or someone you trust. I can also share coping steps."
}

