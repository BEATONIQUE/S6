package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HandleMain(w http.ResponseWriter, r *http.Request) {
	html, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, "failed to read html", http.StatusInternalServerError)
		log.Print("failed to read html")
		return
	}
	w.Header().Set("Content-type", "text/html; charset=utf-8")
	w.Write(html)
}

func HandleUpload(w http.ResponseWriter, r *http.Request) {

	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "failed to parse multipart form", http.StatusInternalServerError)
		log.Print("failed to parse multipart form")
		return
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		log.Print("failed to read file")
		return
	}

	convertedString, err := service.AnalyzeAndConvert(string(content))
	if err != nil {
		http.Error(w, "failed to convert string", http.StatusInternalServerError)
		log.Print(err)
		return
	}

	time := time.Now().UTC()
	name := fmt.Sprintf("%s.%s", time.Format("2006-01-02_15-04-05"), filepath.Ext(header.Filename))

	output, err := os.Create(name)
	if err != nil {
		http.Error(w, "failed to create output file", http.StatusInternalServerError)
		log.Print("failed to create output file")
		return
	}
	defer output.Close()

	_, err = output.WriteString(convertedString)
	if err != nil {
		log.Print("failed to write in file")
		return
	}

	_, err = io.WriteString(w, convertedString)
	if err != nil {
		http.Error(w, "failed to write response", http.StatusInternalServerError)
		log.Print("failed to write response")
		return
	}
}
