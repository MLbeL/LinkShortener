package link

import (
	"math/rand"

	"gorm.io/gorm"
)

type Link struct {
	gorm.Model
	URL  string `json:"url"`
	Hash string `json:"hash" gorm:"uniqueIndex"`
}

var letter = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

func NewLink(url string) *Link {
	link := &Link{
		URL: url,
	}
	link.GenerateHash()
	return link
}

func RandStringRunes(n int) string {
	res := make([]rune, n)
	for i := range res {
		res[i] = letter[rand.Intn(len(letter))]
	}
	return string(res)
}

func (link *Link) GenerateHash() {
	link.Hash = RandStringRunes(6)
}
