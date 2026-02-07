package personaldata

import "fmt"

type Personal struct {
	/*
		Name — имя пользователя;
		Weight— вес пользователя;
		Height — рост пользователя.
	*/
	Name   string
	Weight float64
	Height float64
}

func (p Personal) Print() {
	/*
		Реализация вывода в виде:
			Имя: <Имя_пользователя>
			Вес: <Вес_пользователя>
			Рост: <Рост_пользователя>
	*/
	fmt.Printf("Имя: %s\nВес: %.2f кг.\nРост: %.2f м.\n", p.Name, p.Weight, p.Height)
}
