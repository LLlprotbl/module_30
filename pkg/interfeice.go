package storage

import "Project_Calc/module_30/pkg/postgres"

//интерфейс субд, что бы обстрагироваться от какой либо субд
type Interface interface {
	Tasks(int, int) ([]postgres.Task, error)
	NewTask(postgres.Task) (int, error)
}
