package main

import "embed"

//go:embed templates/*.html migrations/*.sql static/sidequest.css static/vendor/* static/fonts/* static/cursors/*
var resources embed.FS
