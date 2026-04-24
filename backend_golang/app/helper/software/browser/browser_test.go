package browser

import (
	"context"
	"fmt"
	"testing"
)

func TestBrowser(t *testing.T) {
	ctx := context.Background()

	url, _ := NewBrowser(ctx).GetWebsocketUrl()
	fmt.Println(url)
}
