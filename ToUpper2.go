package main

import (
	"strconv"
	"strings"
)

func changemul(s string) string {
	w := strings.Fields(s)

	for i := 0; i < len(w); i++ {
		if strings.HasPrefix(w[i], "(") && !strings.HasSuffix(w[i], ")") {
			mod := w[i] + w[i+1]
			mod = strings.Trim(mod, "()")
			modifier := strings.Split(mod, ",")
			command := modifier[0]
			n, _ := strconv.Atoi(modifier[1])

			for j := i - n; j < i; j++ {
				switch command {
				case "up":
					w[j] = strings.ToUpper(w[j])
				case "low":
					w[j] = strings.ToLower(w[j])
				}
			}
			w = append(w[:i], w[i+2:]...)
		}
	}
	
	return strings.Join(w, " ")
}
