package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info обрабатывает слайс строк с данными и выводит информацию о действиях.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)

		if err != nil {
			log.Printf("error parsing data '%s': %v", data, err)
			continue
		}

		info, err := dp.ActionInfo()

		if err != nil {
			log.Printf("error getting action info: %v", err)
			continue
		}

		fmt.Println(info)
	}
}
