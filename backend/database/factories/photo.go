package factories

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/factory"

	"app/models"
)

var Photo = factory.New(func(*factory.Faker) models.Photo {
	sum := sha256.Sum256([]byte(rand.Text()))

	return models.Photo{SHA256: hex.EncodeToString(sum[:])}
})
