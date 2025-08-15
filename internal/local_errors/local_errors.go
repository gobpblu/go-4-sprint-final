package local_errors

import "errors"

var(
	ErrIncorrectData = errors.New("неверный формат данных")
	ErrZeroOrNegativeSteps = errors.New("количество шагов должно быть больше 0")
	ErrZeroOrNegativeDuration = errors.New("длительность должна быть больше 0")
	ErrIncorrectInfo = errors.New("неизвестный тип тренировки")
)