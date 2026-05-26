package handlers

import (
	"encoding/json"
	"golang_project/models"
	"golang_project/storage"
	"log"
	"net/http"
	"sort"
	"time"
)

func GetTopHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	aggregated := make(map[string]int)
	for i := 0; i < 5; i++ {

		currentMinute := time.Now().
			Add(-time.Duration(i) * time.Minute).
			Format("2006-01-02-15-04")

		key := "top_queries:" + currentMinute

		results, err := storage.RDB.ZRevRangeWithScores(
			storage.Ctx,
			key,
			0,
			-1,
		).Result()

		if err != nil {
			log.Println(err)
			continue
		}

		for _, item := range results {

			query := item.Member.(string)
			score := int(item.Score)

			aggregated[query] += score
		}
	}

	items := make([]models.TopQuery, 0, len(aggregated))
	for q, s := range aggregated {
		items = append(items, models.TopQuery{
			Query: q,
			Score: s,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Score > items[j].Score
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}
