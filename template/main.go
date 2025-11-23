package main

import "fmt"


func ServerInit() {
	http.HandleFunc("/",c.CharacterHandler)
	http.HandleFunc("/albums/damso", c.DisplayDamso)
	http.HandleFunc("/track/laylow", c.DisplayLaylow)
	
	rootDoc, _ := os.Getwd()
	fs := http.FileServer(http.Dir(rootDoc + "/template/assets/"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
