package articles

import (
	"errors"
	"fmt"
	"strconv"

	//"github.com/intocode/rest-api-wiki/articles"
	"github.com/intocode/rest-api-wiki/database"
)

func Add(title, description string) (*Article, error) {
	records, err := database.LoadRecords()
	if err != nil {
		return nil, fmt.Errorf("ошибка при загрузке статей: %w", err)
	}

	newID := generateID(records)

	article := &Article{
		ID:          newID,
		Title:       title,
		Description: description,
	}

	newRecord := database.Record{
		ID:          article.ID,
		Title:       article.Title,
		Description: article.Description,
	}
	records = append(records, newRecord)

	if err := database.SaveRecords(records); err != nil {
		return nil, fmt.Errorf("ошибка при сохранении статей: %w", err)
	}

	return article, nil
}

func GetAll() ([]ArticleListItem, error) {
	records, err := database.LoadRecords()
	if err != nil {
		return nil, fmt.Errorf("ошибка при загрузке статей: %w", err)
	}

	items := make([]ArticleListItem, 0, len(records))
	for _, record := range records {
		items = append(items, ArticleListItem{
			ID:    record.ID,
			Title: record.Title,
		})
	}

	return items, nil
}

func GetByID(id string) (*Article, error) {
	records, err := database.LoadRecords()
	if err != nil {
		return nil, fmt.Errorf("ошибка при загрузке статей: %w", err)
	}

	for _, record := range records {
		if record.ID == id {
			return &Article{
				ID:          record.ID,
				Title:       record.Title,
				Description: record.Description,
			}, nil
		}
	}

	return nil, errors.New("статья не найдена")
}

func Update(id string, title *string, description *string) (*Article, error) {

	records, err := database.LoadRecords()
	if err != nil {
		return nil, fmt.Errorf("ошибка при загрузке статей: %w", err)
	}
	var article Article
	found := false
	for i, record := range records {
		if record.ID == id {
			if title != nil {
				records[i].Title = *title
			
			}
			if description != nil{
				records[i].Description = *description
				
			}
			article.Title = records[i].Title
			article.Description = records[i].Description
			
			article.ID = id
			
			found = true
			break
		}
		//article.ID = id

		//article.Title = *

	}

	if !found {
		return nil, errors.New("статья не найдена")
	}

	if err := database.SaveRecords(records); err != nil {
		return nil, fmt.Errorf("ошибка при сохранении статей: %w", err)
	}

	return &article, nil
}

func Delete(id string) error {
	records, err := database.LoadRecords()
	if err != nil {
		return fmt.Errorf("ошибка при загрузке статей: %w", err)
	}

	found := false
	var newRecords []database.Record
	for _, record := range records {
		if record.ID != id {
			newRecords = append(newRecords, record)
		} else {
			found = true
		}
	}

	if !found {
		return errors.New("статья не найдена")
	}

	if err := database.SaveRecords(newRecords); err != nil {
		return fmt.Errorf("ошибка при сохранении статей: %w", err)
	}

	return nil
}

func generateID(records []database.Record) string {
	if len(records) == 0 {
		return "1"
	}

	maxID := 0
	for _, record := range records {
		id, err := strconv.Atoi(record.ID)
		if err != nil {
			continue
		}
		if id > maxID {
			maxID = id
		}
	}

	return strconv.Itoa(maxID + 1)
}
