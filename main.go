package main

import (
	"embed"
	"log"
	"scan2html/backend"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name: "Snap2HTML",
		Services: []application.Service{
			application.NewService(&backend.SnapshotService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Scan2HTML",
		Width:            560,
		Height:           350,
		BackgroundColour: application.NewRGB(46, 46, 46), // #2e2e2e
		EnableFileDrop:   true,
	})

	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		files := event.Context().DroppedFiles()
		app.Event.Emit("files-dropped", map[string]any{"files": files})
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
