# Go Web Scraper (CTI Temel Görevi)

Bu proje, Siber Tehdit İstihbaratı (Cyber Threat Intelligence – CTI) çalışmalarında temel bir yetkinlik olan web üzerinden veri toplama sürecini öğrenmek amacıyla geliştirilmiştir.  
Go (Golang) programlama dili kullanılarak, verilen bir web sitesinin HTML içeriğini çekebilen, sayfa içerisindeki bağlantıları listeleyebilen ve sayfanın ekran görüntüsünü alabilen bir web scraper uygulaması oluşturulmuştur.

## Projenin Amacı

CTI ve OSINT çalışmalarında ilk adım, açık kaynak web verilerini güvenilir bir şekilde toplayabilmektir.  
Bu proje ile amaçlanan:

- Bir web sitesine HTTP isteği gönderebilmek
- Sunucudan dönen HTTP durum kodlarını doğru şekilde yönetmek
- HTML içeriğini yerel dosya sistemine kaydetmek
- Sayfa içindeki bağlantıları (linkleri) çıkarmak
- Sayfanın görsel kanıtını ekran görüntüsü olarak almak

## Kullanılan Teknolojiler

- Go (Golang)
- net/http (HTTP istekleri)
- chromedp (ekran görüntüsü alma)
- golang.org/x/net/html (HTML parse ve link çıkarma)
- Go standart kütüphaneleri (dosya ve dizin işlemleri)

## Programın Çalışma Mantığı

Program aşağıdaki adımları izleyerek çalışmaktadır:

1. Hedef URL, komut satırı argümanı olarak alınır.
2. URL’ye HTTP GET isteği gönderilir ve HTTP durum kodu kontrol edilir.
3. HTTP durum kodu 200 (OK) ise:
   - HTML içeriği alınır ve dosyaya kaydedilir.
   - HTML içeriği parse edilerek sayfa içindeki bağlantılar çıkarılır.
   - Sayfanın tam ekran görüntüsü alınır.
4. HTTP durum kodu 200 dışında ise program güvenli bir şekilde sonlandırılır.

## Dosya ve Klasör Yapısı

Program çalıştırıldığında çıktılar aşağıdaki dizin yapısında oluşturulur:

outputs/
├── html/
│ └── <site_adi>.html
├── links/
│ └── <site_adi>_links.txt
└── screenshots/
└── <site_adi>.png


Dosya adları, hedef sitenin domain ve subdomain bilgileri kullanılarak oluşturulmakta, böylece dosya adı çakışmaları önlenmektedir.

## Kurulum ve Çalıştırma

### Gereksinimler

- Go 1.20 veya üzeri

### Gerekli Paketlerin Kurulması

```bash
go mod tidy
```

### Programın Çalıştırılması
```bash
go run main.go -url https://<site_adı>.com
```


## Testler

Uygulama, çok sayıda web sitesi üzerinde test edilmiştir.
Raporda, gereksiz tekrarların önüne geçmek amacıyla yalnızca 15 farklı siteye ait test sonuçları detaylı olarak sunulmuştur.

HTTP 200, 4xx ve 5xx durum kodları altında programın doğru şekilde çalıştığı gözlemlenmiştir.


## Notlar

Program yalnızca tek bir web sayfası üzerinde çalışacak şekilde tasarlanmıştır.

Sayfa gezinme (pagination) veya dinamik içerik analizi yapılmamaktadır.

Proje, CTI alanında temel veri toplama yetkinliği kazandırmayı hedeflemektedir.


## Lisans

Bu proje eğitim amaçlı olarak geliştirilmiştir.