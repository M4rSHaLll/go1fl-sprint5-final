package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {

	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println("Ошибка при парсинге данных:", err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println("Ошибка при получении информации о действии:", err)
			continue
		}
		fmt.Println(info)
	}
}
