package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию

	var err error

	for _, data := range dataset {
		err = dp.Parse(data)
		if err != nil {

			log.Println("Parsing error:", err)
			continue
		}
		result, err := dp.ActionInfo()
		if err != nil {

			log.Println("ActionInfo error:", err)
		}

		fmt.Println(result)
	}

}
