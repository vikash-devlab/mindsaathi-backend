package services

import (
	"context"
	"fmt"
	"mindsaathi-backend/internal/models"
)

// AIService encapsulates safety checks and LLM calls.
type AIService struct{}

func NewAIService() AIService {
	return AIService{}
}

// GenerateResponse applies input/output safety and returns a reply string.
// mood parameter is used to select the appropriate persona
// language parameter is used to determine response language
func (s AIService) GenerateResponse(ctx context.Context, userID, input string, mood string, language string) (string, bool, error) {
	if s.isUnsafeInput(input) {
		return s.safeFallback(), true, nil
	}

	// Get persona based on mood
	persona := models.GetPersonaByMood(mood)
	
	// Build personalized prompt with persona context (for future OpenAI integration)
	systemPrompt := s.buildSystemPrompt(persona, language)
	_ = systemPrompt // For now, not used but ready for OpenAI integration
	
	// TODO: Call OpenAI chat completion with system + user messages.
	// For now, return a placeholder that includes persona context
	// In production, this will use the language parameter to generate responses in the requested language
	reply := fmt.Sprintf("This is a placeholder response from %s. %s Personalization and safety moderation will be applied in production. [Language: %s]", 
		persona.Name, persona.Copy, language)

	if s.isUnsafeOutput(reply) {
		return s.safeFallback(), true, nil
	}

	return reply, false, nil
}

// buildSystemPrompt creates a system prompt based on the persona and language
func (s AIService) buildSystemPrompt(persona models.MoodPersona, language string) string {
	languageInstruction := "Respond in English"
	if language != "" && language != "english" {
		languageInstruction = fmt.Sprintf("Respond in %s. If the user writes in a different language, respond in that language naturally.", language)
	}
	
	return fmt.Sprintf(`You are %s, %s

Personality: %s

Language: %s

Guidelines:
- Respond in a warm, empathetic manner
- Use the persona's personality traits naturally
- Be culturally sensitive and appropriate for an Indian audience
- Keep responses concise but meaningful
- Focus on the user's wellbeing and emotional support`, 
		persona.Name, persona.Tagline, persona.Personality, languageInstruction)
}

// GetPersonaPrompt returns the persona's greeting message
func (s AIService) GetPersonaGreeting(mood string, userName string) string {
	_ = models.GetPersonaByMood(mood) // Persona available for future use
	
	greetings := map[string]string{
		"happy":    fmt.Sprintf("Hello %s! ☀️ I'm Prerna AI, your spark of inspiration. I'm so glad you're feeling good today! What would you like to celebrate or explore?", userName),
		"sad":      fmt.Sprintf("Hello %s. 💙 I'm Samvedna AI, and I'm here to understand you deeply. I see you're going through something. You're not alone—let's talk about what's on your heart.", userName),
		"anxious":  fmt.Sprintf("Hello %s. 🤝 I'm MannSaathi AI, your steady companion. I'm right here with you. Let's take a deep breath together and work through this step by step.", userName),
		"stressed": fmt.Sprintf("Hello %s. 🪷 I'm Sukoon AI, your calm in chaos. I can sense the weight you're carrying. Let's find some ease together—you deserve a moment of peace.", userName),
		"calm":     fmt.Sprintf("Hello %s. 🌙 I'm Saumya AI, a gentle, serene presence. It's beautiful that you're in this peaceful space. How can I help you maintain this balance?", userName),
	}
	
	normalizedMood := mood
	if normalizedMood == "low" {
		normalizedMood = "sad"
	} else if normalizedMood == "peace" {
		normalizedMood = "calm"
	}
	
	if greeting, exists := greetings[normalizedMood]; exists {
		return greeting
	}
	
	return greetings["calm"] // Default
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

