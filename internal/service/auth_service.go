package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"micrososft_msal/internal/config"
	"net/url"
	"strings"
	"sync"

	"github.com/AzureAD/microsoft-authentication-library-for-go/apps/confidential"
)

type AuthService interface {
	GetLoginURL() (string, error)
	HandleCallback(code, state string) (map[string]interface{}, error)
	ValidateState(state string) bool
}

type authService struct {
	config             *config.Config
	confidentialClient confidential.Client
	stateStore         map[string]bool
	stateMutex         sync.RWMutex
}

func NewAuthService(cfg *config.Config) (AuthService, error) {
	cred, err := confidential.NewCredFromSecret(cfg.AzureAD.ClientSecret)
	if err != nil {
		return nil, err
	}

	authority := "https://login.microsoftonline.com/common"
	client, err := confidential.New(authority, cfg.AzureAD.ClientID, cred)
	if err != nil {
		return nil, err
	}

	return &authService{
		config:             cfg,
		confidentialClient: client,
		stateStore:         make(map[string]bool),
	}, nil
}

func (s *authService) GetLoginURL() (string, error) {
	state := s.generateState()

	baseURL := "https://login.microsoftonline.com/common/oauth2/v2.0/authorize"

	params := url.Values{}
	params.Add("client_id", s.config.AzureAD.ClientID)
	params.Add("response_type", "code")
	params.Add("redirect_uri", s.config.AzureAD.RedirectURI)
	params.Add("response_mode", "query")
	params.Add("scope", "openid profile email")
	params.Add("state", state)
	params.Add("prompt", "select_account")

	return baseURL + "?" + params.Encode(), nil
}

func (s *authService) HandleCallback(code, state string) (map[string]interface{}, error) {
	if !s.ValidateState(state) {
		return nil, errors.New("invalid state parameter")
	}

	result, err := s.confidentialClient.AcquireTokenByAuthCode(
		context.Background(),
		code,
		s.config.AzureAD.RedirectURI,
		[]string{"openid", "profile", "email"},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to acquire token: %w", err)
	}

	claims, err := parseIDToken(result.IDToken.RawToken)
	if err != nil {
		return nil, fmt.Errorf("failed to parse ID token: %w", err)
	}

	return claims, nil
}

func (s *authService) ValidateState(state string) bool {
	s.stateMutex.RLock()
	valid := s.stateStore[state]
	s.stateMutex.RUnlock()

	if valid {
		s.stateMutex.Lock()
		delete(s.stateStore, state)
		s.stateMutex.Unlock()
	}

	return valid
}

func (s *authService) generateState() string {
	b := make([]byte, 32)
	rand.Read(b)

	state := base64.URLEncoding.EncodeToString(b)

	s.stateMutex.Lock()
	s.stateStore[state] = true
	s.stateMutex.Unlock()

	return state
}

func parseIDToken(token string) (map[string]interface{}, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid token format")
	}

	payload := parts[1]

	if l := len(payload) % 4; l > 0 {
		payload += strings.Repeat("=", 4-l)
	}

	decoded, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to decode token: %w", err)
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(decoded, &claims); err != nil {
		return nil, fmt.Errorf("failed to unmarshal claims: %w", err)
	}

	return claims, nil
}
