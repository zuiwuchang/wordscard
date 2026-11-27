package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/zuiwuchang/wordscard/internal/model"
	"github.com/zuiwuchang/wordscard/internal/repository"
	"github.com/zuiwuchang/wordscard/internal/service"
	internalSess "github.com/zuiwuchang/wordscard/internal/session"
)

type DeckCardHandler struct {
	svc *service.DeckCardService
}

func NewDeckCardHandler(svc *service.DeckCardService) *DeckCardHandler {
	return &DeckCardHandler{svc: svc}
}

type createDeckRequest struct {
	Title       string               `json:"title" binding:"required,max=128"`
	Description string               `json:"description"`
	SourceLang  string               `json:"source_lang" binding:"required,max=16"`
	TargetLang  string               `json:"target_lang" binding:"required,max=16"`
	Visibility  model.DeckVisibility `json:"visibility"`
}

func (h *DeckCardHandler) CreateDeck(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req createDeckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	deck, err := h.svc.CreateDeck(c.Request.Context(), service.CreateDeckInput{
		OwnerID:     uid,
		Title:       req.Title,
		Description: req.Description,
		SourceLang:  req.SourceLang,
		TargetLang:  req.TargetLang,
		Visibility:  req.Visibility,
	})
	if err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"deck": deck})
}

type updateDeckRequest struct {
	Title       string               `json:"title" binding:"required,max=128"`
	Description string               `json:"description"`
	SourceLang  string               `json:"source_lang" binding:"max=16"`
	TargetLang  string               `json:"target_lang" binding:"max=16"`
	Visibility  model.DeckVisibility `json:"visibility"`
}

func (h *DeckCardHandler) UpdateDeck(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deckID, err := strconv.ParseInt(c.Param("deck_id"), 10, 64)
	if err != nil || deckID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	var req updateDeckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	deck, err := h.svc.UpdateDeck(c.Request.Context(), service.UpdateDeckInput{
		UserID:      uid,
		DeckID:      deckID,
		Title:       req.Title,
		Description: req.Description,
		SourceLang:  req.SourceLang,
		TargetLang:  req.TargetLang,
		Visibility:  req.Visibility,
	})
	if err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"deck": deck})
}

type createCardRequest struct {
	ImageURL        string `json:"image_url" binding:"max=512"`
	Word            string `json:"word" binding:"required,max=128"`
	WordPhonetic    string `json:"word_phonetic" binding:"max=128"`
	Definition      string `json:"definition" binding:"required"`
	ExampleSentence string `json:"example_sentence"`
	ExamplePhonetic string `json:"example_phonetic"`
	SortOrder       int    `json:"sort_order"`
}

func (h *DeckCardHandler) CreateCard(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deckID, err := strconv.ParseInt(c.Param("deck_id"), 10, 64)
	if err != nil || deckID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	var req createCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	card, err := h.svc.CreateCard(c.Request.Context(), service.CreateCardInput{
		UserID:          uid,
		DeckID:          deckID,
		ImageURL:        req.ImageURL,
		Word:            req.Word,
		WordPhonetic:    req.WordPhonetic,
		Definition:      req.Definition,
		ExampleSentence: req.ExampleSentence,
		ExamplePhonetic: req.ExamplePhonetic,
		SortOrder:       req.SortOrder,
	})
	if err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"card": card})
}

type updateCardRequest struct {
	ImageURL        string `json:"image_url" binding:"max=512"`
	Word            string `json:"word" binding:"required,max=128"`
	WordPhonetic    string `json:"word_phonetic" binding:"max=128"`
	Definition      string `json:"definition" binding:"required"`
	ExampleSentence string `json:"example_sentence"`
	ExamplePhonetic string `json:"example_phonetic"`
	SortOrder       int    `json:"sort_order"`
}

func (h *DeckCardHandler) UpdateCard(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deckID, err := strconv.ParseInt(c.Param("deck_id"), 10, 64)
	if err != nil || deckID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	cardID, err := strconv.ParseInt(c.Param("card_id"), 10, 64)
	if err != nil || cardID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid card_id"})
		return
	}

	var req updateCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	card, err := h.svc.UpdateCard(c.Request.Context(), service.UpdateCardInput{
		UserID:          uid,
		DeckID:          deckID,
		CardID:          cardID,
		ImageURL:        req.ImageURL,
		Word:            req.Word,
		WordPhonetic:    req.WordPhonetic,
		Definition:      req.Definition,
		ExampleSentence: req.ExampleSentence,
		ExamplePhonetic: req.ExamplePhonetic,
		SortOrder:       req.SortOrder,
	})
	if err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"card": card})
}

type setFavoriteRequest struct {
	Favorited bool `json:"favorited"`
}

func (h *DeckCardHandler) SetFavorite(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deckID, err := strconv.ParseInt(c.Param("deck_id"), 10, 64)
	if err != nil || deckID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	var req setFavoriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ud, err := h.svc.SetFavorite(c.Request.Context(), uid, deckID, req.Favorited)
	if err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"user_deck": ud})
}

type setGoalRequest struct {
	IsGoal    bool `json:"is_goal"`
	Exclusive bool `json:"exclusive"`
}

func (h *DeckCardHandler) SetGoal(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deckID, err := strconv.ParseInt(c.Param("deck_id"), 10, 64)
	if err != nil || deckID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	var req setGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ud, err := h.svc.SetGoal(c.Request.Context(), uid, deckID, req.IsGoal, req.Exclusive)
	if err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"user_deck": ud})
}

func currentUserID(c *gin.Context) (int64, bool) {
	raw, exists := c.Get(internalSess.FieldUserID)
	if !exists {
		return 0, false
	}
	return internalSess.ToInt64(raw)
}

func writeDeckCardError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}
func (h *DeckCardHandler) DeleteDeck(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deckID, err := strconv.ParseInt(c.Param("deck_id"), 10, 64)
	if err != nil || deckID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	if err := h.svc.DeleteDeck(c.Request.Context(), uid, deckID); err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": true})
}

func (h *DeckCardHandler) DeleteCard(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deckID, err := strconv.ParseInt(c.Param("deck_id"), 10, 64)
	if err != nil || deckID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	cardID, err := strconv.ParseInt(c.Param("card_id"), 10, 64)
	if err != nil || cardID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid card_id"})
		return
	}

	if err := h.svc.DeleteCard(c.Request.Context(), uid, deckID, cardID); err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": true})
}
func parsePagination(c *gin.Context) (limit int, offset int) {
	limit = 20
	if rawLimit := c.Query("limit"); rawLimit != "" {
		if v, err := strconv.Atoi(rawLimit); err == nil && v > 0 {
			if v > 100 {
				v = 100
			}
			limit = v
		}
	}

	offset = 0
	if rawOffset := c.Query("offset"); rawOffset != "" {
		if v, err := strconv.Atoi(rawOffset); err == nil && v >= 0 {
			offset = v
		}
	}
	return limit, offset
}

func (h *DeckCardHandler) ListMyDecks(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	limit, offset := parsePagination(c)
	decks, err := h.svc.ListMyDecks(c.Request.Context(), uid, limit, offset)
	if err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"decks": decks})
}

func (h *DeckCardHandler) ListPublicDecks(c *gin.Context) {
	limit, offset := parsePagination(c)
	decks, err := h.svc.ListPublicDecks(c.Request.Context(), limit, offset)
	if err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"decks": decks})
}

func (h *DeckCardHandler) ListCards(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deckID, err := strconv.ParseInt(c.Param("deck_id"), 10, 64)
	if err != nil || deckID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deck_id"})
		return
	}

	limit, offset := parsePagination(c)
	cards, err := h.svc.ListCards(c.Request.Context(), uid, deckID, limit, offset)
	if err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"cards": cards})
}

func (h *DeckCardHandler) ListFavoriteDecks(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	limit, offset := parsePagination(c)
	decks, err := h.svc.ListFavoriteDecks(c.Request.Context(), uid, limit, offset)
	if err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"decks": decks})
}

func (h *DeckCardHandler) ListGoalDecks(c *gin.Context) {
	uid, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	goals, err := h.svc.ListGoalDecks(c.Request.Context(), uid)
	if err != nil {
		writeDeckCardError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"goals": goals})
}
