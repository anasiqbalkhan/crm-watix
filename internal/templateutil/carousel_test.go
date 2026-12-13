package templateutil

import "testing"

func card(headerType, headerContent, body string, buttons []any) map[string]any {
	m := map[string]any{
		"header_type":    headerType,
		"header_content": headerContent,
	}
	if body != "" {
		m["body_content"] = body
	}
	if buttons != nil {
		m["buttons"] = buttons
	}
	return m
}

func TestValidateCarouselCards_EmptyIsValid(t *testing.T) {
	if err := ValidateCarouselCards("MARKETING", nil); err != nil {
		t.Fatalf("expected no error for empty cards, got: %v", err)
	}
}

func TestValidateCarouselCards_RequiresMarketingCategory(t *testing.T) {
	cards := []any{
		card("IMAGE", "handle1", "", nil),
		card("IMAGE", "handle2", "", nil),
	}
	err := ValidateCarouselCards("UTILITY", cards)
	if err == nil {
		t.Fatal("expected error for non-MARKETING category")
	}
}

func TestValidateCarouselCards_CardCountBounds(t *testing.T) {
	oneCard := []any{card("IMAGE", "h1", "", nil)}
	if err := ValidateCarouselCards("MARKETING", oneCard); err == nil {
		t.Fatal("expected error for fewer than 2 cards")
	}

	var eleven []any
	for i := 0; i < 11; i++ {
		eleven = append(eleven, card("IMAGE", "h", "", nil))
	}
	if err := ValidateCarouselCards("MARKETING", eleven); err == nil {
		t.Fatal("expected error for more than 10 cards")
	}
}

func TestValidateCarouselCards_HeaderTypeMustBeImageOrVideo(t *testing.T) {
	cards := []any{
		card("DOCUMENT", "h1", "", nil),
		card("IMAGE", "h2", "", nil),
	}
	if err := ValidateCarouselCards("MARKETING", cards); err == nil {
		t.Fatal("expected error for DOCUMENT header on a carousel card")
	}
}

func TestValidateCarouselCards_RequiresHeaderMedia(t *testing.T) {
	cards := []any{
		card("IMAGE", "", "", nil),
		card("IMAGE", "h2", "", nil),
	}
	if err := ValidateCarouselCards("MARKETING", cards); err == nil {
		t.Fatal("expected error for missing header media")
	}
}

func TestValidateCarouselCards_BodyTextAllOrNothing(t *testing.T) {
	cards := []any{
		card("IMAGE", "h1", "Card one body", nil),
		card("IMAGE", "h2", "", nil),
	}
	if err := ValidateCarouselCards("MARKETING", cards); err == nil {
		t.Fatal("expected error when only some cards have body text")
	}
}

func TestValidateCarouselCards_BodyTextLengthLimit(t *testing.T) {
	long := make([]byte, MaxCarouselCardBodyChars+1)
	for i := range long {
		long[i] = 'a'
	}
	cards := []any{
		card("IMAGE", "h1", string(long), nil),
		card("IMAGE", "h2", "short", nil),
	}
	if err := ValidateCarouselCards("MARKETING", cards); err == nil {
		t.Fatal("expected error for body text exceeding 160 characters")
	}
}

func TestValidateCarouselCards_ButtonTypesRestricted(t *testing.T) {
	cards := []any{
		card("IMAGE", "h1", "", []any{map[string]any{"type": "COPY_CODE", "text": "Copy"}}),
		card("IMAGE", "h2", "", []any{map[string]any{"type": "COPY_CODE", "text": "Copy"}}),
	}
	if err := ValidateCarouselCards("MARKETING", cards); err == nil {
		t.Fatal("expected error for COPY_CODE button on a carousel card")
	}
}

func TestValidateCarouselCards_ButtonsMustMatchAcrossCards(t *testing.T) {
	cards := []any{
		card("IMAGE", "h1", "", []any{map[string]any{"type": "URL", "text": "Shop", "url": "https://x.test"}}),
		card("IMAGE", "h2", "", []any{map[string]any{"type": "QUICK_REPLY", "text": "More"}}),
	}
	if err := ValidateCarouselCards("MARKETING", cards); err == nil {
		t.Fatal("expected error when cards have different button types")
	}
}

func TestValidateCarouselCards_ValidCarousel(t *testing.T) {
	buttons := []any{
		map[string]any{"type": "QUICK_REPLY", "text": "More"},
		map[string]any{"type": "URL", "text": "Shop", "url": "https://x.test/{{1}}"},
	}
	cards := []any{
		card("IMAGE", "handle1", "Card one {{1}}", buttons),
		card("IMAGE", "handle2", "Card two {{1}}", buttons),
		card("VIDEO", "handle3", "Card three {{1}}", buttons),
	}
	if err := ValidateCarouselCards("MARKETING", cards); err != nil {
		t.Fatalf("expected valid carousel to pass, got: %v", err)
	}
}

func TestResolveCarouselCardParams_UsesCardPrefixedKeys(t *testing.T) {
	params := map[string]any{
		"card0_1":    "Alice",
		"card0_2":    "ORD-1",
		"card1_1":    "Bob",
		"1":          "ignored-top-level",
		"card0_name": "unused",
	}

	got := ResolveCarouselCardParams("Hi {{1}}, order {{2}}", 0, params)
	want := []string{"Alice", "ORD-1"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("card 0: got %v, want %v", got, want)
	}

	got1 := ResolveCarouselCardParams("Hi {{1}}", 1, params)
	if len(got1) != 1 || got1[0] != "Bob" {
		t.Fatalf("card 1: got %v, want [Bob]", got1)
	}
}

func TestResolveCarouselCardParams_NoVariablesReturnsNil(t *testing.T) {
	got := ResolveCarouselCardParams("No variables here", 0, map[string]any{"card0_1": "x"})
	if got != nil {
		t.Fatalf("expected nil for content with no variables, got: %v", got)
	}
}
