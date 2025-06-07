package api

import (
	"testing"

	"1337bo4rd/internal/core/port"
)

func TestNewRickAndMortyImplementsAvatarProvider(t *testing.T) {
	var ap port.AvatarProvider = NewRickAndMorty()
	if ap == nil {
		t.Fatal("NewRickAndMorty returned nil")
	}
}
