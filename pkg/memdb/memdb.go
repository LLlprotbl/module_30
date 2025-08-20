package memdb

import "Project_Calc/module_30/pkg/postgres"

// пользовательский тип данных - реализация БД в памяти.
// заглушка
type DB []postgres.Task

//  выполнение контракта storage.interfeice
func (db DB) Tasks(int, int) (postgres.Task, error) {
	return db, nil
}

func (db DB) NewTask(postgres.Task) (int, error) {
	return 0, nil
}
