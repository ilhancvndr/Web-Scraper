package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"golang.org/x/net/html"
)

func main() {

	url := flag.String("url", "", "Hedef URL")
	flag.Parse()

	if *url == "" {
		fmt.Println("Hata ! Doğru Kullanım : 'go run main.go -url <hedef_url>' ")
		return
	}
	fmt.Println("---------------------------")
	fmt.Println("URL Alındı : ", *url)

	dosyaAdi := dosyaAdiUret(*url)
	ekranGoruntusuAdi := strings.TrimSuffix(dosyaAdi, ".html") + ".png"
	linkAdi := strings.TrimSuffix(dosyaAdi, ".html") + "_links.txt"

	dosyaKaydet := filepath.Join("outputs", "html")
	ekranGoruntusuKaydet := filepath.Join("outputs", "screenshots")
	linkKaydet := filepath.Join("outputs", "links")

	dosyaYolu := filepath.Join(dosyaKaydet, dosyaAdi)
	ekranGoruntusuYolu := filepath.Join(ekranGoruntusuKaydet, ekranGoruntusuAdi)
	linkDosyaYolu := filepath.Join(linkKaydet, linkAdi)

	// Klasörler
	err := os.MkdirAll(dosyaKaydet, 0755)
	if err != nil {
		fmt.Println("Klasör Oluşturulamadı (html): ", err)
		return
	}

	err = os.MkdirAll(ekranGoruntusuKaydet, 0755)
	if err != nil {
		fmt.Println("Klasör Oluşturulamadı (screenshot): ", err)
		return
	}

	err = os.MkdirAll(linkKaydet, 0755)
	if err != nil {
		fmt.Println("Klasör Oluşturulamadı (links): ", err)
		return
	}

	//HTML Al/Kaydet
	body, err := htmlAl(*url, dosyaYolu)
	if err != nil {
		fmt.Println("HTML Hatası:", err)
		return
	}
	fmt.Println("HTML Dosyası Başarıyla Kaydedildi ->", dosyaYolu)
	fmt.Println("---------------------------")

	//Linkleri Al/Kaydet
	fmt.Println("Linkler çıkarılıyor...")
	linkSayisi, err := linkleriAl(body, linkDosyaYolu)
	if err != nil {
		fmt.Println("Link Çıkarılamadı : ", err)
		return
	}
	fmt.Printf("Linkler Başarıyla Kaydedildi -> %s (toplam: %d)", linkDosyaYolu, linkSayisi)
	fmt.Println("\n---------------------------")

	//Ekran Görüntüsü Al/Kaydet
	fmt.Println("Ekran Görüntüsü Alınıyor...")
	err = ekranGoruntusuAl(*url, ekranGoruntusuYolu)
	if err != nil {
		fmt.Println("Screenshot Hatası :", err)
		return
	}
	fmt.Println("Ekran Görüntüsü Başarıyla Kaydedildi ->", ekranGoruntusuYolu)
	fmt.Println("---------------------------")
}

func dosyaAdiUret(rawURL string) string {

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "output.html"
	}

	host := strings.TrimPrefix(parsedURL.Host, "www.")
	if host == "" {
		return "output.html"
	}

	// Dosya adına uygun hale getir:
	// docs.github.com -> docs_github_com
	host = strings.ReplaceAll(host, ".", "_")

	return host + ".html"
}

func htmlAl(hedefURL string, dosyaYolu string) ([]byte, error) {

	client := &http.Client{Timeout: 15 * time.Second}

	request, err := http.NewRequest("GET", hedefURL, nil)
	if err != nil {
		return nil, fmt.Errorf("istek oluşturma hatası: %w", err)
	}

	request.Header.Set("User-Agent", "CTI-Scraper")

	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("bağlantı hatası: %w", err)
	}
	defer response.Body.Close()

	fmt.Println("HTTP Durum :", response.Status)
	fmt.Println("---------------------------")

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTML Dosyası Kaydedilemedi: HTTP kodu %s", response.Status)
	}

	fmt.Println("HTML Dosyası Kaydediliyor...")

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("HTML Okunamadı: %w", err)
	}

	err = os.WriteFile(dosyaYolu, body, 0644)
	if err != nil {
		return nil, fmt.Errorf("dosyaya yazma hatası: %w", err)
	}

	return body, nil
}

func ekranGoruntusuAl(hedefURL string, ekranGoruntuYolu string) error {

	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 35*time.Second)
	defer cancel()

	var buf []byte

	tasks := chromedp.Tasks{
		chromedp.Navigate(hedefURL),
		chromedp.Sleep(3 * time.Second),
		chromedp.FullScreenshot(&buf, 90),
	}

	if err := chromedp.Run(ctx, tasks); err != nil {
		return err
	}

	return os.WriteFile(ekranGoruntuYolu, buf, 0644)
}

func linkleriAl(htmlIcerik []byte, linkDosyaYolu string) (int, error) {

	belge, err := html.Parse(bytes.NewReader(htmlIcerik))
	if err != nil {
		return 0, fmt.Errorf("HTML Parse Hatası : %w", err)
	}

	gorulduMu := make(map[string]bool)
	var linkler []string

	var gez func(*html.Node)
	gez = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, ozellik := range n.Attr {
				if ozellik.Key == "href" {
					deger := strings.TrimSpace(ozellik.Val)
					if deger != "" && !gorulduMu[deger] {
						gorulduMu[deger] = true
						linkler = append(linkler, deger)
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			gez(c)
		}
	}
	gez(belge)

	// Klasör yoksa oluştur
	if err := os.MkdirAll(filepath.Dir(linkDosyaYolu), 0755); err != nil {
		return 0, err
	}

	icerik := strings.Join(linkler, "\n") + "\n"
	if err := os.WriteFile(linkDosyaYolu, []byte(icerik), 0644); err != nil {
		return 0, err
	}

	return len(linkler), nil
}
