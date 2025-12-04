package main

import "strings"

func cleanInput(text string) []string {
	if len(text) == 0 {
		return []string{}
	}
	withoutNewline := strings.Split(text, "\n")
	withoutTabs := []string{}
	for _, line := range withoutNewline {
		trimed := strings.Split(line, "\t")
		withoutTabs = append(withoutTabs, trimed...)
	}
	trimmed := []string{}
	for _, segment := range withoutTabs {
		trimmed = append(trimmed, strings.TrimSpace(segment))
	}
	words := []string{}
	for _, word := range trimmed {
		if word != "" {
			splitWords := strings.Fields(word)
			words = append(words, splitWords...)
		}
	}

	for i := range len(words) {
		words[i] = strings.ToLower(words[i])
	}
	return words
}
