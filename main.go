package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

func main() {

	for {
		fmt.Println("===============================")
		fmt.Println("=======Аналізатор тексту=======")
		fmt.Println("===============================")
		fmt.Printf("Введіть текст для аналізу:\n")
		fmt.Printf("> ")
		reader := bufio.NewReader(os.Stdin)
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Помилка зчитування:", err)
		}
		textToLower := strings.ToLower(input)
		reg := regexp.MustCompile(`[^\p{L}\s]`)
		cleanedText := reg.ReplaceAllString(textToLower, "")
		// Division into arrays
		textBreakdown := strings.Fields(cleanedText)
		fmt.Println("================Вибір дії================")
		fmt.Println("1. Пошук схожих слів")
		fmt.Println("2. Кількість слів у тексті")
		fmt.Println("3. Пошук схожих слів за першою літерой")
		fmt.Println("4. Вихід, або аналіз іншого тексту")
		var choice int
		fmt.Scanln(&choice)
		switch choice {
		/// Serch word
		case 1:
			fmt.Println("Введіть слово для пошуку:")
			var searchLeters string
			fmt.Printf("> ")
			fmt.Scanln(&searchLeters)

			wordToLower := strings.ToLower(searchLeters)
			wordBreakdown := strings.Fields(wordToLower)
			count := 0
			// Cycle on serch words in text
			for _, itemText := range textBreakdown {
				for _, itemWord := range wordBreakdown {
					if itemWord == itemText {
						count++
					}
				}
			}
			// Check on words
			if count > 0 {

				fmt.Printf("Слово %s зустрічається: %d рази\n", searchLeters, count)
			} else {
				fmt.Println("Нема схожих слів")
			}
			continue

		/// Summa all words
		case 2:
			inexTextBreakdown := len(textBreakdown)
			fmt.Printf("У тексті всього %d слів.\n", inexTextBreakdown)
			fmt.Println("")
			continue

		/// Search first letter by word
		case 3:
			fmt.Printf("Введіть літеру для пошуку першого слова:\n")
			fmt.Printf(">")
			var firstLetter string
			fmt.Scanln(&firstLetter)
			firstLetterBreakdown := strings.ToLower(firstLetter)
			var appWords []string
			// Cycle on search first letter by words in text
			for _, word := range textBreakdown {
				if len(word) > 0 && strings.HasPrefix(word, firstLetterBreakdown) {
					appWords = append(appWords, word)
				}
			}
			// Check on first letter by words
			if len(appWords) > 0 {
				fmt.Println("Перші слова, що починаються на", firstLetter+":", strings.Join(appWords, ", "))
			} else {
				fmt.Println("Немає слів, що починаються на", firstLetter+":")
			}
			continue

		/// End
		case 4:
			fmt.Println("Хочете проаналізувати інший текст? (yes/no):")
			fmt.Printf(">")
			var answerEnd string
			fmt.Scanln(&answerEnd)
			if answerEnd == "yes" || answerEnd == "Yes" || answerEnd == "YES" {
				continue
			} else {
				return
			}
		default:
			return
		}
	}

}
