package util

import "strings"

func cleanInput(text string) []string {
	text = strings.ToLower(strings.Trim(text, " "))
	arr := strings.Split(text, " ")
	var newArr []string

	for _, str := range arr {
		if str == "" {
			continue
		}
		newArr = append(newArr, str)
	}

	return newArr
}
