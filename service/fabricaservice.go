package service

import "producaoiot/model"

func CriarFabrica(nome string, status bool) int64 {

	return model.NewFabrica(nome, status)
}

func BuscarFabricas() []model.Fabrica {
	return model.GetAllFabricas()
}
