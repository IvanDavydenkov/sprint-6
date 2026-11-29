package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	assets "github.com/Yandex-Practicum/go1fl-sprint6-final"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

const (
	ContentType = "Content-Type"
	Html        = "text/html; charset=utf-8"
	TextPlain   = "text/plain; charset=utf-8"
)

func GetForm(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set(ContentType, Html)
	w.Write(assets.IndexHTML)
}

func UploadForm(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(64)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	file, meta, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	result, err := service.FormatMorse(string(data))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set(ContentType, TextPlain)

	currentTime := time.Now().UTC().String()
	fileName := fmt.Sprintf("%s%s", currentTime, filepath.Ext(meta.Filename))
	err = os.WriteFile(fileName, []byte(result), 0755)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(result))
}
