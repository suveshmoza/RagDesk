package fake_test

import (
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/embedding/embedtest"
	"github.com/suveshmoza/ragdesk/backend/internal/embedding/fake"
)

func TestFakeEmbedContract(t *testing.T) {
	c, err := fake.New(fake.Options{Dimensions: 32, Provider: "fake", Model: "hash"})
	if err != nil {
		t.Fatal(err)
	}
	embedtest.Contract(t, c)
}
