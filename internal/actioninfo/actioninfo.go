package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	/*
		Перебрать все значения слайса dataset в цикле.
		Распарсить каждое значение с помощью метода Parse().
		Обработать ошибку парсинга. Если она возникает, нужно залогировать ошибку и перейти к следующей итерации цикла.
		Сформировать и вывести строку с информацией об активности с помощью метода ActionInfo(). При возникновении ошибки ее нужно залогировать.
	*/

	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Println(err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}
		fmt.Print(info)

	}
}
