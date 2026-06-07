package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func GetFile(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func PostFileHTML(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(1 << 1); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	file, headFile, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		// В условии сказано, что везде ставить InternalServerError, хотя BadRequest подошёл бы лучше, разве нет?
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	changeData, err := service.CheckMorze(string(data))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(headFile.Filename)
	saveName := headFile.Filename

	if err := os.WriteFile("converted_"+saveName+ext, []byte(changeData), 0755); err != nil {
		http.Error(w, err.Error()+"\nCan`t save file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(changeData))
}
