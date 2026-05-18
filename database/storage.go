package database

// Record описывает одну запись статьи в "базе данных".
// В рамках этой задачи база данных — это просто хранилище в памяти.
type Record struct {
	ID          string
	Title       string
	Description string
}

// records — глобальное in-memory хранилище.
// Данные живут только пока запущено приложение.
var records []Record




// SaveRecords сохраняет переданный срез записей в память.
// На этом этапе мы не используем файловую систему или настоящую БД.
func SaveRecords(newRecords []Record) error {
	// Копируем срез, чтобы снаружи не могли случайно изменить внутреннее состояние.
	records = make([]Record, len(newRecords))
	copy(records, newRecords)
	return nil
}// RECORDS = NEWRECORDS

// LoadRecords возвращает копию текущего списка записей из памяти.
func LoadRecords() ([]Record, error) {
	result := make([]Record, len(records))
	copy(result, records)
	return result, nil
}// RESULT = RECORDS
