package central

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/TejendraSinghBhandari/loksewa/pkg/logger"
	"go.uber.org/zap"
)

type JWK struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	Kid string `json:"kid"`
	X   string `json:"x"`
}

type JWKS struct {
	Keys []JWK `json:"keys"`
}

type JWKSProvider struct {
	mu              sync.RWMutex
	keys            map[string]ed25519.PublicKey
	defaultKey      ed25519.PublicKey
	url             string
	client          *http.Client
	refreshInterval time.Duration
	stopCh          chan struct{}
	once            sync.Once
}

func NewJWKSProvider(url string, refreshInterval time.Duration) *JWKSProvider {
	return &JWKSProvider{
		keys:            make(map[string]ed25519.PublicKey),
		url:             url,
		refreshInterval: refreshInterval,
		client: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
		stopCh: make(chan struct{}),
	}
}

func (p *JWKSProvider) Start(ctx context.Context) {
	p.once.Do(func() {
		if err := p.fetchJWKS(ctx); err != nil {
			logger.Get().Warn(ctx, "initial JWKS fetch failed, will retry in background", zap.Error(err))
		}
		go p.refreshLoop(ctx)
	})
}

func (p *JWKSProvider) Stop() {
	close(p.stopCh)
}

func (p *JWKSProvider) refreshLoop(ctx context.Context) {
	ticker := time.NewTicker(p.refreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := p.fetchJWKS(ctx); err != nil {
				logger.Get().Error(ctx, "failed to refresh JWKS", zap.Error(err))
			}
		case <-p.stopCh:
			return
		}
	}
}

func (p *JWKSProvider) fetchJWKS(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.url, nil)
	if err != nil {
		return fmt.Errorf("jwks: create request: %w", err)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("jwks: fetch failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return fmt.Errorf("jwks: read body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("\n\n\n\n\n\n key fetch failed: %s", err.Error())
		return fmt.Errorf("jwks: unexpected status %d: %s", resp.StatusCode, string(body))
	}
	fmt.Printf("\n\n\n\n\n\n key fetch valid: %s", body)

	var jwks JWKS
	if err := json.Unmarshal(body, &jwks); err != nil {
		return fmt.Errorf("jwks: parse json: %w", err)
	}

	keys := make(map[string]ed25519.PublicKey, len(jwks.Keys))
	var defaultKey ed25519.PublicKey

	fmt.Printf("\n\n\n\n\n\n key fetch valid: %v", jwks)

	for _, jwk := range jwks.Keys {
		if jwk.Kty != "OKP" || jwk.Crv != "Ed25519" {
			continue
		}

		pub, err := base64.RawURLEncoding.DecodeString(jwk.X)
		if err != nil {
			logger.Get().Warn(ctx, "jwks: failed to decode key x", zap.String("kid", jwk.Kid), zap.Error(err))
			continue
		}
		if len(pub) != ed25519.PublicKeySize {
			logger.Get().Warn(ctx, "jwks: unexpected key length", zap.String("kid", jwk.Kid), zap.Int("len", len(pub)))
			continue
		}

		edPub := ed25519.PublicKey(pub)
		if jwk.Kid != "" {
			keys[jwk.Kid] = edPub
		}
		if defaultKey == nil {
			defaultKey = edPub
		}
	}

	if len(keys) == 0 && defaultKey == nil {
		return fmt.Errorf("jwks: no valid Ed25519 keys found")
	}

	p.mu.Lock()
	p.keys = keys
	p.defaultKey = defaultKey
	p.mu.Unlock()

	logger.Get().Info(ctx, "JWKS updated", zap.Int("key_count", len(keys)))
	return nil
}

func (p *JWKSProvider) GetKey(kid string) (ed25519.PublicKey, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if kid != "" {
		if key, ok := p.keys[kid]; ok {
			return key, nil
		}
	}

	if p.defaultKey != nil {
		return p.defaultKey, nil
	}

	return nil, fmt.Errorf("jwks: no key found for kid %q", kid)
}
