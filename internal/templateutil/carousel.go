package templateutil

import (
	"fmt"
	"strings"
)

// Meta's limits for Media Card Carousel templates.
const (
	MinCarouselCards         = 2
	MaxCarouselCards         = 10
	MaxCarouselCardBodyChars = 160
	MaxCarouselCardButtons   = 2
)

// carouselCardButtonTypes are the only button types Meta allows on a
// carousel card (no OTP, FLOW, COPY_CODE, or VOICE_CALL).
var carouselCardButtonTypes = map[string]bool{
	"QUICK_REPLY":  true,
	"URL":          true,
	"PHONE_NUMBER": true,
}

// ValidateCarouselCards validates a template's carousel cards against Meta's
// Media Card Carousel rules: https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/marketing-templates/media-card-carousel-templates
//
// category is the template's category (case-insensitive) — carousel cards
// are only allowed on MARKETING templates. Returns nil when cards is empty
// (i.e. this isn't a carousel template).
func ValidateCarouselCards(category string, cards []any) error {
	if len(cards) == 0 {
		return nil
	}

	if !strings.EqualFold(category, "MARKETING") {
		return fmt.Errorf("carousel cards are only supported on MARKETING templates")
	}

	if len(cards) < MinCarouselCards || len(cards) > MaxCarouselCards {
		return fmt.Errorf("carousel templates must have between %d and %d cards (got %d)", MinCarouselCards, MaxCarouselCards, len(cards))
	}

	var refButtonTypes []string
	bodyPresentOnFirst := false

	for i, raw := range cards {
		card, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("card %d: invalid card data", i+1)
		}

		headerType := strings.ToUpper(asString(card["header_type"]))
		if headerType != "IMAGE" && headerType != "VIDEO" {
			return fmt.Errorf("card %d: header_type must be IMAGE or VIDEO", i+1)
		}
		if asString(card["header_content"]) == "" {
			return fmt.Errorf("card %d: header media is required", i+1)
		}

		bodyContent := asString(card["body_content"])
		bodyPresent := bodyContent != ""
		if len(bodyContent) > MaxCarouselCardBodyChars {
			return fmt.Errorf("card %d: body text exceeds %d characters", i+1, MaxCarouselCardBodyChars)
		}
		if i == 0 {
			bodyPresentOnFirst = bodyPresent
		} else if bodyPresent != bodyPresentOnFirst {
			return fmt.Errorf("card %d: either all cards must have body text or none of them can", i+1)
		}
		if err := ValidateNoMixedParams(bodyContent); err != nil {
			return fmt.Errorf("card %d: %w", i+1, err)
		}

		buttons, _ := card["buttons"].([]any)
		if len(buttons) > MaxCarouselCardButtons {
			return fmt.Errorf("card %d: at most %d buttons are allowed", i+1, MaxCarouselCardButtons)
		}

		btnTypes := make([]string, 0, len(buttons))
		for j, rawBtn := range buttons {
			btn, ok := rawBtn.(map[string]any)
			if !ok {
				return fmt.Errorf("card %d button %d: invalid button data", i+1, j+1)
			}
			btnType := strings.ToUpper(asString(btn["type"]))
			if !carouselCardButtonTypes[btnType] {
				return fmt.Errorf("card %d button %d: type must be QUICK_REPLY, URL, or PHONE_NUMBER for carousel cards", i+1, j+1)
			}
			btnTypes = append(btnTypes, btnType)
		}

		if i == 0 {
			refButtonTypes = btnTypes
		} else if !equalStrings(refButtonTypes, btnTypes) {
			return fmt.Errorf("card %d: all cards must have the same buttons (same count, types, and order)", i+1)
		}
	}

	return nil
}

// ResolveCarouselCardParams resolves a single card's body parameter values
// (positional or named) from a recipient's flat template_params map, using
// the "card{index}_{paramName}" key convention — e.g. a card at index 0 with
// body "{{1}}, save {{2}}" looks up "card0_1" and "card0_2". This keeps each
// card's parameters isolated from the main body's and from other cards',
// since Meta indexes variables per-component.
func ResolveCarouselCardParams(cardBodyContent string, cardIndex int, params map[string]any) []string {
	paramNames := ExtParamNames(cardBodyContent)
	if len(paramNames) == 0 {
		return nil
	}

	result := make([]string, len(paramNames))
	for i, name := range paramNames {
		key := fmt.Sprintf("card%d_%s", cardIndex, name)
		if val, ok := params[key]; ok {
			result[i] = fmt.Sprintf("%v", val)
		}
	}
	return result
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
