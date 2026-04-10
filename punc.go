package main

import (
	"regexp"
	"strings"
)

func punc(punc string) string {
	re := regexp.MustCompile(`\s*([.,;:?!]+)`)
	punc = re.ReplaceAllString(punc, "$1")

	re1 := regexp.MustCompile(`([.,;:?!]+)\s*`)
	punc = re1.ReplaceAllString(punc, "$1 ")

	punc = strings.Join(strings.Fields(punc), " ")

	return punc
}