package models

// MoodPersona represents an AI guide persona for a specific mood
type MoodPersona struct {
	Mood        string `json:"mood"`        // "happy", "sad", "anxious", "stressed", "calm"
	Name        string `json:"name"`        // "Prerna AI", "Samvedna AI", etc.
	Tagline     string `json:"tagline"`     // "Your spark of inspiration."
	Personality string `json:"personality"` // Description of personality traits
	Copy        string `json:"copy"`        // In-app copy message
	Icon        string `json:"icon"`       // Emoji or icon identifier
	Color       string `json:"color"`       // Color theme (hex or name)
	DailyWisdom string `json:"daily_wisdom"` // Daily wisdom quote for this persona
	WisdomAuthor string `json:"wisdom_author"` // Author of the wisdom quote
}

// GetPersonaByMood returns the persona configuration for a given mood
func GetPersonaByMood(mood string) MoodPersona {
	personas := map[string]MoodPersona{
		"happy": {
			Mood:        "happy",
			Name:        "Prerna AI",
			Tagline:     "Your spark of inspiration.",
			Personality: "Cheerful, energetic. Encourages gratitude & optimism. Helps maintain positive streaks.",
			Copy:        "Prerna AI is here to amplify your good vibes and keep you motivated. Let's celebrate your wins today.",
			Icon:        "☀️",
			Color:        "yellow",
			DailyWisdom:  "Happiness is not something ready made. It comes from your own actions.",
			WisdomAuthor: "Dalai Lama",
		},
		"sad": {
			Mood:        "sad",
			Name:        "Samvedna AI",
			Tagline:     "Understanding you, deeply.",
			Personality: "Warm, patient. Offers comfort without judgment. Helps process emotions safely.",
			Copy:        "Samvedna AI understands what you're feeling and is here to hold space for you. You're not alone.",
			Icon:        "💙",
			Color:        "blue",
			DailyWisdom:  "The wound is the place where the Light enters you.",
			WisdomAuthor: "Rumi",
		},
		"anxious": {
			Mood:        "anxious",
			Name:        "MannSaathi AI",
			Tagline:     "Your steady companion.",
			Personality: "Trust-building, grounding. Helps with breathing, cognitive reframing. Reassures with stability.",
			Copy:        "MannSaathi AI stays right beside you during moments of worry. Let's slow down and steady the mind together.",
			Icon:        "🤝",
			Color:        "teal",
			DailyWisdom:  "Worry never robs tomorrow of its sorrow, it only saps today of its joy.",
			WisdomAuthor: "Leo Buscaglia",
		},
		"stressed": {
			Mood:        "stressed",
			Name:        "Sukoon AI",
			Tagline:     "Your calm in chaos.",
			Personality: "Soothing, gentle. Reduces tension. Gives micro-breaks and guided relaxations.",
			Copy:        "Sukoon AI helps you unwind and find ease when everything feels too heavy. Let's take a moment for yourself.",
			Icon:        "🪷",
			Color:        "purple",
			DailyWisdom:  "Peace comes from within. Do not seek it without.",
			WisdomAuthor: "Buddha",
		},
		"calm": {
			Mood:        "calm",
			Name:        "Saumya AI",
			Tagline:     "A gentle, serene presence.",
			Personality: "Peaceful, mindful. Encourages reflection, grounding. Helps maintain balanced routines.",
			Copy:        "Saumya AI guides you into deeper calm and clarity. Let's nurture your mindful space.",
			Icon:        "🌙",
			Color:        "green",
			DailyWisdom:  "In the midst of movement and chaos, keep stillness inside of you.",
			WisdomAuthor: "Deepak Chopra",
		},
	}

	// Normalize mood input
	moodMap := map[string]string{
		"happy":    "happy",
		"sad":      "sad",
		"anxious":  "anxious",
		"stressed": "stressed",
		"calm":     "calm",
		"low":      "sad", // Alias for sad
		"peace":    "calm", // Alias for calm
	}

	normalizedMood := moodMap[mood]
	if normalizedMood == "" {
		normalizedMood = "calm" // Default to calm
	}

	persona, exists := personas[normalizedMood]
	if !exists {
		return personas["calm"] // Default fallback
	}

	return persona
}

// GetAllPersonas returns all available personas
func GetAllPersonas() []MoodPersona {
	return []MoodPersona{
		GetPersonaByMood("happy"),
		GetPersonaByMood("sad"),
		GetPersonaByMood("anxious"),
		GetPersonaByMood("stressed"),
		GetPersonaByMood("calm"),
	}
}

