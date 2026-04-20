package main

import (
	"regexp"
)

func article(art string) string {
	re := regexp.MustCompile(`'\s*(.*?)\s*'`)
	art = re.ReplaceAllString(art, "'$1'")

	re1 := regexp.MustCompile(`"\s*(.*?)\s*"`)
	art = re1.ReplaceAllString(art, ` "$1" `)

	return art
}
