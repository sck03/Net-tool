package application

import (
	"encoding/json"

	"networkworkbench/internal/domain"
	"networkworkbench/internal/ports"
)

func historyPage[T any](repo ports.HistoryRepository, kind, device, cursor string) (domain.Page[T], error) {
	page := domain.Page[T]{Items: []T{}}
	raw, err := repo.History(kind, device, cursor, 30)
	if err != nil {
		return page, err
	}
	for _, body := range raw.Items {
		var item T
		if err := json.Unmarshal(body, &item); err != nil {
			return domain.Page[T]{}, err
		}
		page.Items = append(page.Items, item)
	}
	page.Next = raw.Next
	return page, nil
}
