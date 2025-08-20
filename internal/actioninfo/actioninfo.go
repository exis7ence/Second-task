package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("parse error for data: %v", err)
			continue
		}

		stringOutput, err := dp.ActionInfo()
		if err != nil {
			log.Printf("action info error for data: %v", err)
			continue
		}

		fmt.Println(stringOutput)
	}
}
