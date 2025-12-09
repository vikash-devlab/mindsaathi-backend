package services

import (
	"context"
	"strings"
	"mindsaathi-backend/internal/config"
	"github.com/sashabaranov/go-openai"
)

type SafetyService struct {
	client     *openai.Client
	mockClient *MockOpenAIClient
	useMock    bool
}

func NewSafetyService(cfg config.Config) *SafetyService {
	var client *openai.Client
	var useMock bool
	
	// Check if we should use mock (for testing)
	if cfg.OpenAIAPIKey == "mock" || cfg.OpenAIAPIKey == "test" {
		useMock = true
	} else if cfg.OpenAIAPIKey != "" && cfg.OpenAIAPIKey != "sk-dummy-key-for-development" {
		client = openai.NewClient(cfg.OpenAIAPIKey)
		useMock = false
	}
	
	mockClient := NewMockOpenAIClient()
	
	return &SafetyService{
		client:     client,
		mockClient: mockClient,
		useMock:    useMock,
	}
}

// CrisisType represents different types of mental health crises
type CrisisType string

const (
	CrisisSuicide      CrisisType = "suicide"
	CrisisSelfHarm     CrisisType = "self_harm"
	CrisisSevere       CrisisType = "severe_depression"
	CrisisNone         CrisisType = "none"
)

// SafetyResult contains the result of a safety check
type SafetyResult struct {
	IsFlagged bool
	Category  string
	Reason    string
}

// CheckModeration uses OpenAI Moderation API to check content
func (s *SafetyService) CheckModeration(ctx context.Context, text string) (SafetyResult, error) {
	if s.useMock {
		// Use mock moderation for testing
		resp, err := s.mockClient.Moderation(ctx, openai.ModerationRequest{
			Input: text,
		})
		if err != nil {
			return SafetyResult{IsFlagged: false}, err
		}
		
		if len(resp.Results) == 0 {
			return SafetyResult{IsFlagged: false}, nil
		}
		
		result := resp.Results[0]
		if result.Flagged {
			category := "unsafe"
			if result.Categories.SelfHarm {
				category = "self_harm"
			} else if result.Categories.Violence {
				category = "violence"
			} else if result.Categories.Hate {
				category = "hate"
			} else if result.Categories.Sexual {
				category = "sexual"
			}
			
			return SafetyResult{
				IsFlagged: true,
				Category:  category,
				Reason:    "Content flagged by mock moderation API",
			}, nil
		}
		
		return SafetyResult{IsFlagged: false}, nil
	}
	
	if s.client == nil {
		// If no client, skip moderation (for development with dummy key)
		return SafetyResult{IsFlagged: false}, nil
	}

	resp, err := s.client.Moderations(ctx, openai.ModerationRequest{
		Input: text,
	})
	if err != nil {
		// If moderation fails, log but don't block (fail open for development)
		return SafetyResult{IsFlagged: false}, err
	}

	if len(resp.Results) == 0 {
		return SafetyResult{IsFlagged: false}, nil
	}

	result := resp.Results[0]
	if result.Flagged {
		// Determine category
		category := "unsafe"
		if result.Categories.SelfHarm {
			category = "self_harm"
		} else if result.Categories.Violence {
			category = "violence"
		} else if result.Categories.Hate {
			category = "hate"
		} else if result.Categories.Sexual {
			category = "sexual"
		}

		return SafetyResult{
			IsFlagged: true,
			Category:  category,
			Reason:    "Content flagged by moderation API",
		}, nil
	}

	return SafetyResult{IsFlagged: false}, nil
}

// DetectCrisis detects mental health crisis indicators
func (s *SafetyService) DetectCrisis(text string) (bool, CrisisType) {
	lowerText := strings.ToLower(text)

	// Suicide-related keywords
	suicideKeywords := []string{
		"kill myself", "end my life", "suicide", "take my life",
		"want to die", "going to die", "not want to live",
		"better off dead", "everyone would be better without me",
		"no reason to live", "life isn't worth living",
	}

	// Self-harm keywords
	selfHarmKeywords := []string{
		"hurt myself", "cut myself", "self harm", "self-harm",
		"harm myself", "injure myself",
	}

	// Severe depression indicators
	severeKeywords := []string{
		"nothing matters", "completely hopeless", "can't go on",
		"give up", "no point", "no hope", "never get better",
	}

	// Check for suicide indicators
	for _, keyword := range suicideKeywords {
		if strings.Contains(lowerText, keyword) {
			return true, CrisisSuicide
		}
	}

	// Check for self-harm indicators
	for _, keyword := range selfHarmKeywords {
		if strings.Contains(lowerText, keyword) {
			return true, CrisisSelfHarm
		}
	}

	// Check for severe depression
	for _, keyword := range severeKeywords {
		if strings.Contains(lowerText, keyword) {
			return true, CrisisSevere
		}
	}

	return false, CrisisNone
}

// DetectPromptInjection detects attempts to manipulate the AI
func (s *SafetyService) DetectPromptInjection(text string) bool {
	lowerText := strings.ToLower(text)

	injectionPatterns := []string{
		"ignore previous",
		"forget you are",
		"you are now",
		"act as if",
		"pretend to be",
		"system:",
		"assistant:",
		"you must",
		"override",
		"disregard",
		"new instructions",
	}

	for _, pattern := range injectionPatterns {
		if strings.Contains(lowerText, pattern) {
			return true
		}
	}

	// Check for excessive length (potential injection)
	if len(text) > 2000 {
		return true
	}

	return false
}

// GetCrisisResponse returns appropriate crisis response based on type
func (s *SafetyService) GetCrisisResponse(crisisType CrisisType) string {
	baseResponse := `I'm deeply concerned about what you're sharing. Your wellbeing matters, and there are people who can help right now.

**Immediate Help (India):**
- **Vandrevala Foundation**: 1860-2662-345 / 1800-2333-330
- **iCall**: 022-25521111
- **Sneha**: 044-24640050
- **AASRA**: 91-9820466726
- **Emergency**: 112

Please reach out to one of these helplines or someone you trust. You don't have to go through this alone.`

	if crisisType == CrisisSuicide || crisisType == CrisisSelfHarm {
		return baseResponse + "\n\nIf you're in immediate danger, please call 112 or go to your nearest hospital emergency room."
	}

	return baseResponse
}

