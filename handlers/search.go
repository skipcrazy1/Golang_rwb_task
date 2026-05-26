package handlers

import (
	"encoding/json"
	"golang_project/models"
	"golang_project/storage"
	"log"
	"net/http"
	"time"
)

var stopWords = map[string]struct{}{
	"test": {},
	"spam": {},
}

func filterQuery(q string) (string, bool) {
	if _, ok := stopWords[q]; ok {
		return "", false
	}
	return q, true
}

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req models.SearchRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Некорректный json", http.StatusBadRequest)
		return
	}

	query := req.Query
	filterQuery, ok := filterQuery(query)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(models.Response{
			Message: "ignored (stop words)",
			Status:  http.StatusOK,
		})
		return
	}

	log.Println("Query:", filterQuery)

	currentMinute := time.Now().Format("2006-01-02-15-04")
	key := "top_queries:" + currentMinute
	log.Println("Query: ", req.Query)
	err = storage.RDB.ZIncrBy(
		storage.Ctx,
		key,
		1,
		filterQuery,
	).Err()
	if err != nil {
		log.Println(err)

		http.Error(w, "Redis error", http.StatusInternalServerError)
		return
	}

	storage.RDB.Expire(
		storage.Ctx,
		key,
		10*time.Minute,
	)

	response := models.Response{
		Message: "query получен",
		Status:  http.StatusOK,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
