package handlers

import (
	"html/template"
	"net/http"
)

var adminHomeTmpl = template.Must(template.ParseFiles("web/templates/admin/home.html"))

func AdminHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	_ = adminHomeTmpl.Execute(w, nil)
}
