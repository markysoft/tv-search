package tvh

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSearchEpgReturnsAllChannels(t *testing.T) {
	client := New("http://192.168.0.233:9981", http.DefaultClient)
	ctx := context.Background()
	matches, err := client.SearchEPG(ctx, "hobbs", "title", "", 5)
	assert.NotEmpty(t, matches)
	assert.NoError(t, err)
}
