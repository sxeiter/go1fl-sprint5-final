package actioninfo

import (
	"log"
)

// DataParser определяет интерфейс для обработки данных активности
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info обрабатывает набор данных и выводит информацию об активности
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("Ошибка парсинга данных '%s': %v", data, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка формирования информации: %v", err)
			continue
		}
		// ВАЖНО: используем println() для добавления \n после строки от ActionInfo()
		println(info)
	}
}
