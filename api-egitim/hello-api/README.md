# Hello API — Fiber v3 ile basit REST örneği

Bu proje, **Go** ve **[Fiber v3](https://github.com/gofiber/fiber)** kullanarak temel HTTP kavramlarını (GET/POST, yol parametresi, sorgu parametresi, JSON yanıtı ve JSON gövdesi) öğrenmek için yazılmış küçük bir API sunucusudur.

## Gereksinimler

- **Go** `1.25.7` veya uyumlu bir sürüm (`go.mod` içinde belirtilen sürüm)
- İnternet erişimi (ilk kez `go mod download` / `go run` sırasında bağımlılıklar indirilir)

## Kurulum

Depoyu veya `hello-api` klasörünü bilgisayarınıza aldıktan sonra:

```bash
cd hello-api
go mod download
```

Bağımlılıklar `go.mod` dosyasında tanımlıdır; ana çatı **[gofiber/fiber v3](https://github.com/gofiber/fiber)** üzerinedir.

## Uygulamayı çalıştırma

```bash
cd hello-api
go run main.go
```

Konsolda `API eğitimi başladı` mesajını görürsünüz. Sunucu varsayılan olarak **`http://127.0.0.1:3000`** adresinde dinler (`main.go` içinde `app.Listen(":3000")`).

Durdurmak için terminalde `Ctrl+C` kullanın.

## API özeti

| Yöntem | Yol | Açıklama |
|--------|-----|----------|
| GET | `/hello` | Düz metin: `Merhaba Api` |
| GET | `/selam` | Düz metin: `Selam Api` |
| GET | `/selam/:isim` | URL’deki `:isim` değerini kullanır |
| GET | `/json` | Sabit bir JSON nesnesi döner |
| GET | `/karsilastir` | Sorgu parametresi `isim` ile kişiselleştirilmiş metin |
| POST | `/kullanici` | JSON gövdesinde `isim` alanını okur ve yanıtlar |

Aşağıda her endpoint için davranış ve örnek istekler yer alır.

---

### `GET /hello`

**Amaç:** En basit GET yanıtı; sunucunun ayakta olduğunu hızlıca doğrulamak için.

**Yanıt:** `200 OK`, gövde düz metin: `Merhaba Api`

```bash
curl -s http://127.0.0.1:3000/hello
```

---

### `GET /selam`

**Amaç:** Sabit bir metin dönen ikinci bir GET örneği.

**Yanıt:** `200 OK`, düz metin: `Selam Api`

```bash
curl -s http://127.0.0.1:3000/selam
```

---

### `GET /selam/:isim`

**Amaç:** **Yol parametresi** (path parameter) kullanımı. `:isim` segmenti `c.Params("isim")` ile okunur.

**Örnek:** `/selam/Ahmet` → gövde: `Selam Ahmet`

```bash
curl -s http://127.0.0.1:3000/selam/Ahmet
```

**Not:** Boşluk veya özel karakterler URL’de kodlanmalıdır (ör. boşluk için `%20`).

---

### `GET /json`

**Amaç:** **JSON yanıtı** (`c.JSON`). İstemciler `Content-Type: application/json` bekler.

**Yanıt örneği:**

```json
{
  "mesaj": "Merhaba Api",
  "durum": "başarılı"
}
```

```bash
curl -s http://127.0.0.1:3000/json
```

---

### `GET /karsilastir?isim=...`

**Amaç:** **Sorgu parametresi** (query string). `isim` değeri `c.Query("isim")` ile alınır.

**Örnek:** `?isim=Zeynep` → gövde: `Selam Zeynep`

```bash
curl -s "http://127.0.0.1:3000/karsilastir?isim=Zeynep"
```

**Not:** Parametre verilmezse `isim` boş string olur; yanıt `Selam ` şeklinde (sonunda boşluk) görünebilir. İsterseniz ileride `isim` boşsa `400` veya varsayılan bir mesaj dönecek şekilde genişletebilirsiniz.

---

### `POST /kullanici`

**Amaç:** İstek **gövdesindeki JSON**’u bir struct’a bağlamak (Fiber v3’te `c.Bind().Body`).

**Beklenen JSON gövdesi:**

```json
{
  "isim": "Ayşe"
}
```

**Başarılı yanıt (`200 OK`):**

```json
{
  "mesaj": "Kullanici alindi",
  "isim": "Ayşe"
}
```

**Hatalı veya okunamayan gövde (`400 Bad Request`):**

```json
{
  "mesaj": "Hatalı istek",
  "hata": "<Fiber/bağlayıcının döndürdüğü hata metni>"
}
```

```bash
curl -s -X POST http://127.0.0.1:3000/kullanici \
  -H "Content-Type: application/json" \
  -d '{"isim":"Ayşe"}'
```

---

## Fiber v3 notu: `BodyParser` yerine `Bind().Body`

Fiber **v2**’de sık kullanılan `c.BodyParser(&struct)` yöntemi, **v3** ile birlikte **`c.Bind().Body(&struct)`** ile değişti. Bu proje v3’e uygun olarak `Bind().Body` kullanır; JSON etiketleri (`json:"isim"`) gövde alanlarını eşleştirmek için kullanılır.

Daha fazla bilgi için Fiber dokümantasyonundaki [Bind](https://docs.gofiber.io/api/bind/) bölümüne bakabilirsiniz.

## Proje yapısı

```
hello-api/
├── main.go      # Uygulama giriş noktası ve tüm route tanımları
├── go.mod       # Mod adı ve Go / bağımlılık sürümleri
├── go.sum       # Bağımlılık bütünlük özeti (go komutları tarafından üretilir)
└── README.md    # Bu dosya
```

## Sorun giderme

### `go get` veya modül indirirken TLS / zaman aşımı

Ağ veya proxy kaynaklı `TLS handshake timeout` gibi hatalar alırsanız:

- İnternet bağlantınızı ve güvenlik duvarını kontrol edin.
- Kurumsal ağdaysanız `HTTPS_PROXY` / `HTTP_PROXY` ortam değişkenlerinin doğru olduğundan emin olun.
- Alternatif olarak `GOPROXY` için farklı bir proxy (ör. `direct` veya kurum içi bir Go proxy) denenebilir; bu ortama özgüdür.

### Port 3000 kullanımda

Başka bir program 3000 portunu kullanıyorsa `main.go` içindeki `app.Listen(":3000")` satırını örneğin `:3001` gibi boş bir porta değiştirin.

## Lisans

Bu depo eğitim amaçlıdır; lisans bilgisi eklenmediyse kurumunuzun veya kendi tercihinize göre bir `LICENSE` dosyası ekleyebilirsiniz.
