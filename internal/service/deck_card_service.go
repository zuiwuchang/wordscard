package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zuiwuchang/wordscard/internal/model"
	"github.com/zuiwuchang/wordscard/internal/repository"
)

var (
	ErrForbidden = errors.New("permission denied")
)

type DeckCardService struct {
	decks     repository.DeckRepository
	cards     repository.CardRepository
	userDecks repository.UserDeckRepository
}

func NewDeckCardService(
	decks repository.DeckRepository,
	cards repository.CardRepository,
	userDecks repository.UserDeckRepository,
) *DeckCardService {
	return &DeckCardService{
		decks:     decks,
		cards:     cards,
		userDecks: userDecks,
	}
}

type CreateDeckInput struct {
	OwnerID     int64
	Title       string
	Description string
	SourceLang  string
	TargetLang  string
	Visibility  model.DeckVisibility
}

func (s *DeckCardService) CreateDeck(ctx context.Context, in CreateDeckInput) (*model.Deck, error) {
	title := strings.TrimSpace(in.Title)
	sourceLang := strings.TrimSpace(in.SourceLang)
	targetLang := strings.TrimSpace(in.TargetLang)
	if title == "" || sourceLang == "" || targetLang == "" {
		return nil, fmt.Errorf("title, source_lang and target_lang are required")
	}

	visibility := in.Visibility
	if visibility == "" {
		visibility = model.DeckVisibilityPrivate
	}
	if visibility != model.DeckVisibilityPrivate && visibility != model.DeckVisibilityPublic {
		return nil, fmt.Errorf("invalid visibility: %s", visibility)
	}

	deck := &model.Deck{
		OwnerID:     in.OwnerID,
		Title:       title,
		Description: strings.TrimSpace(in.Description),
		SourceLang:  sourceLang,
		TargetLang:  targetLang,
		Visibility:  visibility,
		CardCount:   0,
	}

	if err := s.decks.Create(ctx, deck); err != nil {
		return nil, err
	}
	return deck, nil
}

type UpdateDeckInput struct {
	UserID      int64
	DeckID      int64
	Title       string
	Description string
	SourceLang  string
	TargetLang  string
	Visibility  model.DeckVisibility
}

func (s *DeckCardService) UpdateDeck(ctx context.Context, in UpdateDeckInput) (*model.Deck, error) {
	deck, err := s.decks.GetByID(ctx, in.DeckID)
	if err != nil {
		return nil, err
	}
	if deck.OwnerID != in.UserID {
		return nil, ErrForbidden
	}

	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}

	sourceLang := strings.TrimSpace(in.SourceLang)
	if sourceLang == "" {
		sourceLang = deck.SourceLang
	}
	targetLang := strings.TrimSpace(in.TargetLang)
	if targetLang == "" {
		targetLang = deck.TargetLang
	}

	visibility := in.Visibility
	if visibility == "" {
		visibility = deck.Visibility
	}
	if visibility != model.DeckVisibilityPrivate && visibility != model.DeckVisibilityPublic {
		return nil, fmt.Errorf("invalid visibility: %s", visibility)
	}

	deck.Title = title
	deck.Description = strings.TrimSpace(in.Description)
	deck.SourceLang = sourceLang
	deck.TargetLang = targetLang
	deck.Visibility = visibility

	if err := s.decks.Update(ctx, deck); err != nil {
		return nil, err
	}
	return deck, nil
}

type CreateCardInput struct {
	UserID          int64
	DeckID          int64
	ImageURL        string
	Word            string
	WordPhonetic    string
	Definition      string
	ExampleSentence string
	ExamplePhonetic string
	SortOrder       int
}

func (s *DeckCardService) CreateCard(ctx context.Context, in CreateCardInput) (*model.Card, error) {
	deck, err := s.decks.GetByID(ctx, in.DeckID)
	if err != nil {
		return nil, err
	}
	if deck.OwnerID != in.UserID {
		return nil, ErrForbidden
	}

	word := strings.TrimSpace(in.Word)
	definition := strings.TrimSpace(in.Definition)
	if word == "" || definition == "" {
		return nil, fmt.Errorf("word and definition are required")
	}

	card := &model.Card{
		DeckID:          in.DeckID,
		ImageURL:        strings.TrimSpace(in.ImageURL),
		Word:            word,
		WordPhonetic:    strings.TrimSpace(in.WordPhonetic),
		Definition:      definition,
		ExampleSentence: strings.TrimSpace(in.ExampleSentence),
		ExamplePhonetic: strings.TrimSpace(in.ExamplePhonetic),
		SortOrder:       in.SortOrder,
	}

	if err := s.cards.CreateInDeck(ctx, card); err != nil {
		return nil, err
	}
	return card, nil
}

type UpdateCardInput struct {
	UserID          int64
	DeckID          int64
	CardID          int64
	ImageURL        string
	Word            string
	WordPhonetic    string
	Definition      string
	ExampleSentence string
	ExamplePhonetic string
	SortOrder       int
}

func (s *DeckCardService) UpdateCard(ctx context.Context, in UpdateCardInput) (*model.Card, error) {
	deck, err := s.decks.GetByID(ctx, in.DeckID)
	if err != nil {
		return nil, err
	}
	if deck.OwnerID != in.UserID {
		return nil, ErrForbidden
	}

	card, err := s.cards.GetByID(ctx, in.CardID)
	if err != nil {
		return nil, err
	}
	if card.DeckID != in.DeckID {
		return nil, repository.ErrNotFound
	}

	word := strings.TrimSpace(in.Word)
	definition := strings.TrimSpace(in.Definition)
	if word == "" || definition == "" {
		return nil, fmt.Errorf("word and definition are required")
	}

	card.ImageURL = strings.TrimSpace(in.ImageURL)
	card.Word = word
	card.WordPhonetic = strings.TrimSpace(in.WordPhonetic)
	card.Definition = definition
	card.ExampleSentence = strings.TrimSpace(in.ExampleSentence)
	card.ExamplePhonetic = strings.TrimSpace(in.ExamplePhonetic)
	card.SortOrder = in.SortOrder

	if err := s.cards.UpdateInDeck(ctx, card); err != nil {
		return nil, err
	}
	return card, nil
}

func (s *DeckCardService) ensureAccessibleDeck(ctx context.Context, userID, deckID int64) (*model.Deck, error) {
	deck, err := s.decks.GetByID(ctx, deckID)
	if err != nil {
		return nil, err
	}
	if deck.Visibility != model.DeckVisibilityPublic && deck.OwnerID != userID {
		return nil, ErrForbidden
	}
	return deck, nil
}

func (s *DeckCardService) SetFavorite(ctx context.Context, userID, deckID int64, favorited bool) (*model.UserDeck, error) {
	if _, err := s.ensureAccessibleDeck(ctx, userID, deckID); err != nil {
		return nil, err
	}
	return s.userDecks.SetFavorite(ctx, userID, deckID, favorited, time.Now().UTC())
}

func (s *DeckCardService) SetGoal(ctx context.Context, userID, deckID int64, isGoal bool, exclusive bool) (*model.UserDeck, error) {
	if _, err := s.ensureAccessibleDeck(ctx, userID, deckID); err != nil {
		return nil, err
	}
	return s.userDecks.SetGoal(ctx, userID, deckID, isGoal, exclusive, time.Now().UTC())
}
func (s *DeckCardService) DeleteDeck(ctx context.Context, userID, deckID int64) error {
	deck, err := s.decks.GetByID(ctx, deckID)
	if err != nil {
		return err
	}
	if deck.OwnerID != userID {
		return ErrForbidden
	}

	return s.decks.SoftDelete(ctx, deckID, userID)
}

func (s *DeckCardService) DeleteCard(ctx context.Context, userID, deckID, cardID int64) error {
	deck, err := s.decks.GetByID(ctx, deckID)
	if err != nil {
		return err
	}
	if deck.OwnerID != userID {
		return ErrForbidden
	}

	card, err := s.cards.GetByID(ctx, cardID)
	if err != nil {
		return err
	}
	if card.DeckID != deckID {
		return repository.ErrNotFound
	}

	return s.cards.SoftDeleteInDeck(ctx, cardID, deckID)
}
func (s *DeckCardService) ListMyDecks(ctx context.Context, ownerID int64, limit, offset int) ([]*model.Deck, error) {
	return s.decks.ListByOwner(ctx, ownerID, limit, offset)
}

func (s *DeckCardService) ListPublicDecks(ctx context.Context, limit, offset int) ([]*model.Deck, error) {
	return s.decks.ListPublic(ctx, limit, offset)
}

func (s *DeckCardService) ListCards(ctx context.Context, userID, deckID int64, limit, offset int) ([]*model.Card, error) {
	if _, err := s.ensureAccessibleDeck(ctx, userID, deckID); err != nil {
		return nil, err
	}
	return s.cards.ListByDeckID(ctx, deckID, limit, offset)
}

func (s *DeckCardService) ListFavoriteDecks(ctx context.Context, userID int64, limit, offset int) ([]*model.Deck, error) {
	return s.userDecks.ListFavoritedDecks(ctx, userID, limit, offset)
}

func (s *DeckCardService) ListGoalDecks(ctx context.Context, userID int64) ([]*model.UserDeck, error) {
	return s.userDecks.ListGoalDecks(ctx, userID)
}
