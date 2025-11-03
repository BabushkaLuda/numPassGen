package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func generatePasswordFile(length string, fileName string) {
	n, err := strconv.Atoi(length)
	if err != nil {
		fmt.Printf("Ошибка: %s", err)
		return
	}
	amount := int(math.Pow(10, float64(n)))

	file, err := os.Create(fileName)
	if err != nil {
		fmt.Printf("Ошибка файла: %s", err)
		return
	}
	defer file.Close()

	for num := range amount {
		freeSpace := n - len(strconv.Itoa(num))
		prefix := strings.Repeat("0", freeSpace)
		_, err := fmt.Fprintf(file, "%s%d\n", prefix, num)
		if err != nil {
			fmt.Printf("Ошибка записи в файл: %s", err)
			return
		}
	}
}

func main() {
	flagLength := flag.String("l", "4", "Длина паролей")
	flagFile := flag.String("f", "passwords.txt", "Название файла с паролями")
	flag.Parse()

	fmt.Printf("Генерируем файл:\n\tНазвание (-f): %s\n\tДлина паролей (-l): %s\n", *flagFile, *flagLength)
	generatePasswordFile(*flagLength, *flagFile)
	fmt.Print("Готово!")
}
