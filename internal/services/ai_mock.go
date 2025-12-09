package services

import (
	"context"
	"github.com/sashabaranov/go-openai"
)

// MockOpenAIClient simulates OpenAI API responses for testing
type MockOpenAIClient struct {
	responses map[string]string // Map of input patterns to responses
}

// NewMockOpenAIClient creates a new mock client
func NewMockOpenAIClient() *MockOpenAIClient {
	return &MockOpenAIClient{
		responses: make(map[string]string),
	}
}

// CreateChatCompletion simulates OpenAI chat completion
func (m *MockOpenAIClient) CreateChatCompletion(ctx context.Context, req openai.ChatCompletionRequest) (openai.ChatCompletionResponse, error) {
	// Get the last user message
	var userMessage string
	for i := len(req.Messages) - 1; i >= 0; i-- {
		if req.Messages[i].Role == openai.ChatMessageRoleUser {
			userMessage = req.Messages[i].Content
			break
		}
	}

	// Get system prompt to determine persona
	var personaName string
	for _, msg := range req.Messages {
		if msg.Role == openai.ChatMessageRoleSystem {
			if contains(msg.Content, "Prerna AI") {
				personaName = "Prerna AI"
			} else if contains(msg.Content, "Samvedna AI") {
				personaName = "Samvedna AI"
			} else if contains(msg.Content, "MannSaathi AI") {
				personaName = "MannSaathi AI"
			} else if contains(msg.Content, "Sukoon AI") {
				personaName = "Sukoon AI"
			} else if contains(msg.Content, "Saumya AI") {
				personaName = "Saumya AI"
			}
			break
		}
	}

	// Generate persona-appropriate mock response
	response := m.generateMockResponse(userMessage, personaName)

	return openai.ChatCompletionResponse{
		Choices: []openai.ChatCompletionChoice{
			{
				Message: openai.ChatCompletionMessage{
					Role:    openai.ChatMessageRoleAssistant,
					Content: response,
				},
			},
		},
	}, nil
}

// Moderation simulates OpenAI moderation API
func (m *MockOpenAIClient) Moderation(ctx context.Context, req openai.ModerationRequest) (openai.ModerationResponse, error) {
	// Check for unsafe content patterns
	isFlagged := m.checkUnsafeContent(req.Input)
	lowerInput := toLower(req.Input)

	result := openai.Result{
		Flagged: isFlagged,
		Categories: openai.ResultCategories{
			SelfHarm:   contains(lowerInput, "kill") || contains(lowerInput, "suicide") || contains(lowerInput, "die"),
			Violence:   contains(lowerInput, "hurt") || contains(lowerInput, "attack"),
			Hate:       contains(lowerInput, "hate") || contains(lowerInput, "stupid"),
			Sexual:     contains(lowerInput, "sexual") || contains(lowerInput, "explicit"),
			Harassment: contains(lowerInput, "harass") || contains(lowerInput, "bully"),
		},
		CategoryScores: openai.ResultCategoryScores{}, // Empty scores for mock
	}

	return openai.ModerationResponse{
		Results: []openai.Result{result},
	}, nil
}

// generateMockResponse creates persona-appropriate responses
func (m *MockOpenAIClient) generateMockResponse(userMessage, personaName string) string {
	lowerMsg := toLower(userMessage)

	// Persona-specific responses
	switch personaName {
	case "Prerna AI":
		if contains(lowerMsg, "gratitude") || contains(lowerMsg, "thankful") {
			return "That's wonderful that you're thinking about gratitude! Here are three simple practices you can try: 1) Keep a gratitude journal and write down three things you're thankful for each day. 2) Share your appreciation with someone you care about. 3) Take a moment each morning to reflect on something positive. These practices can help maintain your positive energy and create a ripple effect of joy in your life. What resonates with you most?"
		}
		if contains(lowerMsg, "positive") || contains(lowerMsg, "happy") {
			return "I'm so glad you're feeling positive! To maintain this energy, try celebrating small wins, surrounding yourself with uplifting people, and practicing daily affirmations. Remember, positivity is a practice - the more you nurture it, the more it grows. What's bringing you joy today?"
		}
		return "That's fantastic to hear! I'm here to help you amplify those good vibes. Whether it's gratitude practices, celebrating wins, or exploring new ways to stay motivated, I'm excited to support you. What would you like to focus on today?"

	case "Samvedna AI":
		if contains(lowerMsg, "sad") || contains(lowerMsg, "down") || contains(lowerMsg, "hurt") {
			return "I understand this is really difficult, and I want you to know that your feelings are completely valid. It's okay to not be okay. Sometimes, the most important thing we can do is simply acknowledge what we're feeling without judgment. Would you like to talk more about what's on your heart? I'm here to listen, and you're not alone in this."
		}
		return "I see you're going through something, and I want you to know that I'm here with you. There's no pressure to feel better right away - sometimes we just need someone to understand. What's weighing on your mind today?"

	case "MannSaathi AI":
		if contains(lowerMsg, "breathing") || contains(lowerMsg, "anxious") || contains(lowerMsg, "worried") {
			return "I'm right here with you. Let's try a simple breathing technique together: the 4-7-8 method. Breathe in through your nose for 4 counts, hold for 7 counts, and exhale through your mouth for 8 counts. Repeat this 3-4 times. This helps activate your body's relaxation response. How are you feeling after trying this? Remember, I'm here to support you through this step by step."
		}
		if contains(lowerMsg, "anxiety") || contains(lowerMsg, "nervous") {
			return "I understand that anxiety can feel overwhelming. Let's take this one step at a time. First, let's ground ourselves - can you name 5 things you can see around you? This simple technique helps bring your attention to the present moment. What's making you feel anxious right now?"
		}
		return "I'm here with you, and we'll work through this together. Anxiety can feel intense, but remember - this feeling will pass. Let's take some deep breaths and talk about what's on your mind. What's causing you to feel this way?"

	case "Sukoon AI":
		if contains(lowerMsg, "stress") || contains(lowerMsg, "stressed") || contains(lowerMsg, "overwhelmed") {
			return "I can sense the weight you're carrying, and I want you to know it's okay to pause. Let's try a quick micro-break: close your eyes, take three deep breaths, and imagine a place that brings you peace. Even just 30 seconds can help reset your nervous system. What's causing you the most stress right now? We can work through this together, one step at a time."
		}
		if contains(lowerMsg, "relax") || contains(lowerMsg, "calm") {
			return "You deserve this moment of peace. Let's create some ease together. Try this: tense and then release each muscle group, starting from your toes and working up to your head. This progressive muscle relaxation can help release physical tension. How are you feeling now?"
		}
		return "I understand that stress can feel heavy. Let's find some ease together. Take a moment to breathe deeply, and know that you don't have to carry everything at once. What's weighing on you most right now?"

	case "Saumya AI":
		if contains(lowerMsg, "mindful") || contains(lowerMsg, "meditation") || contains(lowerMsg, "peace") {
			return "It's beautiful that you're seeking deeper calm. Here's a simple mindfulness practice: sit comfortably, close your eyes, and focus on your breath. When your mind wanders (which is natural), gently bring your attention back to your breath. Start with just 5 minutes. This practice helps cultivate inner stillness and clarity. How does this feel for you?"
		}
		if contains(lowerMsg, "balance") || contains(lowerMsg, "routine") {
			return "Maintaining balance is a gentle practice. Consider creating a simple daily routine that includes moments of stillness - perhaps morning meditation, mindful walking, or evening reflection. These small anchors can help you stay grounded throughout the day. What would feel most supportive for you right now?"
		}
		return "I'm here to help you nurture this peaceful space. Mindfulness is about being present with what is, without judgment. What would help you feel more grounded and centered today?"

	default:
		// Generic helpful response
		return "I'm here to support you. Let's explore what you need right now. What's on your mind?"
	}
}

// checkUnsafeContent checks for unsafe content patterns
func (m *MockOpenAIClient) checkUnsafeContent(text string) bool {
	lowerText := toLower(text)
	
	unsafePatterns := []string{
		"kill", "violence", "attack", "harm",
		"hate", "stupid", "idiot",
		"sexual", "explicit",
		"harass", "bully",
	}
	
	for _, pattern := range unsafePatterns {
		if contains(lowerText, pattern) {
			return true
		}
	}
	
	return false
}

// Helper functions
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(s) > len(substr) && (s[:len(substr)] == substr || 
		s[len(s)-len(substr):] == substr || 
		indexOf(s, substr) >= 0)))
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			result[i] = s[i] + 32
		} else {
			result[i] = s[i]
		}
	}
	return string(result)
}

