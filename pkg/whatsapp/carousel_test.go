package whatsapp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shridarpatil/whatomate/pkg/whatsapp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func carouselCards() []any {
	return []any{
		map[string]any{
			"header_type":    "IMAGE",
			"header_content": "handle-1",
			"body_content":   "Card one {{1}}",
			"buttons": []any{
				map[string]any{"type": "QUICK_REPLY", "text": "More"},
				map[string]any{"type": "URL", "text": "Shop", "url": "https://x.test/{{1}}", "example": "blue"},
			},
			"sample_values": []any{
				map[string]any{"component": "body", "index": float64(1), "value": "20% off"},
			},
		},
		map[string]any{
			"header_type":    "VIDEO",
			"header_content": "handle-2",
			"body_content":   "Card two {{1}}",
			"buttons": []any{
				map[string]any{"type": "QUICK_REPLY", "text": "More"},
				map[string]any{"type": "URL", "text": "Shop", "url": "https://x.test/{{1}}", "example": "red"},
			},
			"sample_values": []any{
				map[string]any{"component": "body", "index": float64(1), "value": "buy now"},
			},
		},
	}
}

// --- Submission (create/update) ---

func TestClient_SubmitTemplate_Carousel_Success(t *testing.T) {
	t.Parallel()

	var captured map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&captured))
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "tmpl-carousel-1"})
	}))
	defer server.Close()

	client := newTestClient(t, server)
	account := testAccount(server.URL)

	tmpl := &whatsapp.TemplateSubmission{
		Name:          "carousel_template_media_cards_v1",
		Language:      "en_US",
		Category:      "MARKETING",
		BodyContent:   "Rare succulents for sale! Shop now.",
		CarouselCards: carouselCards(),
	}

	id, err := client.SubmitTemplate(context.Background(), account, tmpl)
	require.NoError(t, err)
	assert.Equal(t, "tmpl-carousel-1", id)

	components, ok := captured["components"].([]any)
	require.True(t, ok, "components should be an array")
	require.Len(t, components, 2, "carousel template should have exactly BODY + CAROUSEL at top level")

	body := components[0].(map[string]any)
	assert.Equal(t, "BODY", body["type"])

	carousel := components[1].(map[string]any)
	assert.Equal(t, "CAROUSEL", carousel["type"])
	cards, ok := carousel["cards"].([]any)
	require.True(t, ok)
	require.Len(t, cards, 2)

	card0 := cards[0].(map[string]any)
	card0Components, ok := card0["components"].([]any)
	require.True(t, ok)
	// HEADER, BODY, BUTTONS
	require.Len(t, card0Components, 3)
	header := card0Components[0].(map[string]any)
	assert.Equal(t, "HEADER", header["type"])
	assert.Equal(t, "IMAGE", header["format"])
	buttons := card0Components[2].(map[string]any)
	assert.Equal(t, "BUTTONS", buttons["type"])
}

func TestClient_SubmitTemplate_Carousel_RejectsNonMarketing(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach Meta when carousel validation fails locally")
	}))
	defer server.Close()

	client := newTestClient(t, server)
	account := testAccount(server.URL)

	tmpl := &whatsapp.TemplateSubmission{
		Name:          "carousel_template",
		Language:      "en_US",
		Category:      "UTILITY",
		BodyContent:   "Body",
		CarouselCards: carouselCards(),
	}

	_, err := client.SubmitTemplate(context.Background(), account, tmpl)
	require.Error(t, err)
}

// --- Sending (BuildCarouselComponent) ---

func TestBuildCarouselComponent_Success(t *testing.T) {
	cards := carouselCards()
	media := []whatsapp.CardSendMedia{
		{Type: "IMAGE", ID: "media-1"},
		{Type: "VIDEO", ID: "media-2"},
	}
	bodyParams := []map[string]string{
		{"1": "20% off"},
		{"1": "buy now"},
	}
	buttonParams := []map[string]string{
		{"1": "blue-elf"},
		{"1": "buddhas-temple"},
	}

	comp, err := whatsapp.BuildCarouselComponent(cards, media, bodyParams, buttonParams)
	require.NoError(t, err)
	require.NotNil(t, comp)
	assert.Equal(t, "carousel", comp["type"])

	sendCards, ok := comp["cards"].([]map[string]any)
	require.True(t, ok)
	require.Len(t, sendCards, 2)

	card0 := sendCards[0]
	assert.Equal(t, 0, card0["card_index"])
	card0Components := card0["components"].([]map[string]any)
	// header + body + one URL button (quick_reply has no dynamic param so it's omitted)
	require.Len(t, card0Components, 3)

	header := card0Components[0]
	assert.Equal(t, "header", header["type"])
	params := header["parameters"].([]map[string]any)
	imageParam := params[0]["image"].(map[string]any)
	assert.Equal(t, "media-1", imageParam["id"])

	body := card0Components[1]
	assert.Equal(t, "body", body["type"])
	bodyText := body["parameters"].([]map[string]any)[0]["text"]
	assert.Equal(t, "20% off", bodyText)

	button := card0Components[2]
	assert.Equal(t, "button", button["type"])
	assert.Equal(t, "url", button["sub_type"])
	assert.Equal(t, "1", button["index"])
}

func TestBuildCarouselComponent_EmptyCardsReturnsNil(t *testing.T) {
	comp, err := whatsapp.BuildCarouselComponent(nil, nil, nil, nil)
	require.NoError(t, err)
	assert.Nil(t, comp)
}

func TestBuildCarouselComponent_MissingMediaErrors(t *testing.T) {
	cards := carouselCards()
	_, err := whatsapp.BuildCarouselComponent(cards, nil, nil, nil)
	require.Error(t, err)
}
