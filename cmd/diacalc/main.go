package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"diacalc/internal/app"
	"diacalc/internal/domain"
	"diacalc/internal/service"
	"diacalc/internal/storage"
)

//go:embed web/*
var webFiles embed.FS

func main() {
	dbPath := filepath.Join("data", "diacalc.db")
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatal(err)
	}

	db, err := storage.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	productRepo := storage.NewProductRepo(db)
	dishRepo := storage.NewDishRepo(db)
	settingsRepo := storage.NewSettingsRepo(db)
	mealRepo := storage.NewMealRepo(db)
	svc := service.New(productRepo, dishRepo, settingsRepo, mealRepo)
	if err := seedProducts(svc); err != nil {
		log.Fatal(err)
	}

	staticRoot, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}
	server := app.NewServer(svc, http.FileServer(http.FS(staticRoot)))
	addr := "127.0.0.1:4787"
	url := "http://" + addr

	go func() {
		time.Sleep(400 * time.Millisecond)
		_ = openBrowser(url)
	}()

	fmt.Println("DiaCalc is running:", url)
	fmt.Println("SQLite database:", dbPath)
	log.Fatal(http.ListenAndServe(addr, server.Routes()))
}

func seedProducts(svc *service.Service) error {
	products, err := svc.Products.List("")
	if err != nil {
		return err
	}
	if len(products) > 0 {
		return nil
	}
	kcalPasta := 350.0
	kcalChicken := 165.0
	seeds := []domain.Product{
		{Name: "Макароны", Brand: "Макфа", Category: "Крупы и паста", CarbsPer100g: 70, ProteinPer100g: 12, FatPer100g: 1.5, KcalPer100g: &kcalPasta},
		{Name: "Куриная грудка", Category: "Мясо", CarbsPer100g: 0, ProteinPer100g: 31, FatPer100g: 3.6, KcalPer100g: &kcalChicken},
		{Name: "Гречка", Category: "Крупы и паста", CarbsPer100g: 57, ProteinPer100g: 12.6, FatPer100g: 3.3},
		{Name: "Яблоко", Category: "Фрукты", CarbsPer100g: 11.3, ProteinPer100g: 0.4, FatPer100g: 0.4},
	}
	for _, product := range seeds {
		if _, err := svc.SaveProduct(product); err != nil {
			return err
		}
	}
	return nil
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}
