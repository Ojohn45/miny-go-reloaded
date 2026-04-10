package main

import (
	"regexp"
)

func article(art string) string {
	re := regexp.MustCompile(`'\s*(.*?)\s*'`)
	return re.ReplaceAllString(art, "'$1'")
}
