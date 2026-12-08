<p align="center">
  <img src="images/banner.png" alt="ZETX BATTERY" width="100%">
</p>

<p align="center">
  <b>Kablosuz kulaklık, mouse ve klavyenin pil yüzdelerini Windows görev çubuğunda, saatin hemen yanında gösterir.</b><br>
  Pil azalınca bildirim gönderir. Ücretsizdir.
</p>

<p align="center">
  <a href="https://github.com/wolkansezer/zetx-battery/raw/main/indir/ZETX_BATTERY.zip"><img src="https://img.shields.io/badge/%C4%B0ndir-ZETX%20BATTERY%20v1.0.4-ff7a00?style=for-the-badge&logo=windows" alt="İndir"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-0078D6?style=for-the-badge" alt="Windows 10 | 11">
  <a href="https://discord.gg/kNE7vd8tYJ"><img src="https://img.shields.io/badge/Discord-Destek-5865F2?style=for-the-badge&logo=discord&logoColor=white" alt="Discord"></a>
</p>

<p align="center"><b>🌐 Türkçe · English · Deutsch · Español · Français · Русский · Português</b> — <a href="#english">English description</a></p>

---

## Görev çubuğunda

<p align="center"><img src="images/taskbar.png" alt="Görev çubuğu görünümü" width="100%"></p>

Kulaklık, mouse ve klavye simgeleri ile pil yüzdeleri, Windows saatinin solunda görev çubuğunun bir parçası gibi durur. Aynı türden birden fazla cihaz varsa (örneğin iki klavye) simgenin yanında küçük **1**, **2** numaraları görünür. Oyun veya video tam ekrandayken gösterge kendiliğinden gizlenir.

## Durumlar tek bakışta

<p align="center"><img src="images/durumlar.png" alt="Gösterge durumları" width="100%"></p>

| Görünüm | Anlamı |
|---|---|
| Beyaz yüzde | Normal |
| Kırmızı yüzde | Pil, belirlediğiniz eşiğin altında |
| Yeşil şimşek | Şarj oluyor |
| Soluk | Cihaz uykuda veya kapalı (son bilinen değer) |
| `--` | Cihaz bağlı ama pil bilgisi göndermiyor |

## Bildirimler

<p align="center"><img src="images/bildirim.png" alt="Düşük pil bildirimi" width="70%"></p>

- Pil seçtiğiniz eşiğe (%10, %15, %20 veya %30) düşünce Windows bildirimi gelir.
- %5'te ikinci bir **kritik pil** uyarısı gelir.
- İsterseniz şarj tamamlanınca da bildirim alırsınız.
- Bildirim ekranın sağ altında açılan kendi kutusunda gösterilir; Windows bildirimleri kapalı olsa da görünür.
- Sesli uyarı veya Türkçe sesli okuma seçilebilir. Sesli okuma için Windows'ta Türkçe konuşma sesi yüklü olmalıdır (Ayarlar → Saat ve dil → Konuşma); yoksa uyarı sesi çalar.

## Ayarlar

<p align="center"><img src="images/menu.png" alt="Ayarlar menüsü" width="60%"></p>

Saatin yanındaki pil simgesine **sağ tıklayın**:

- **Cihazlar:** Göstergede görmek istemediğiniz cihazın işaretini kaldırın (örneğin Bluetooth'lu telefon).
- **Görev çubuğunda / Masaüstünde serbest:** Göstergenin yerini seçin.
- **Simge boyutu:** Simgeleri ve yazıları %80 ile %200 arasında büyütüp küçültün.
- **Saat ve tarihi göster:** Saati göstergeye ekler.
- **Bildirimler:** düşük pil eşiği, şarj dolunca bildir; metin olarak ekranda açılır kutu ve/veya Windows bildirimi; ses olarak uyarı sesi veya Türkçe sesli okuma; **Bildirimi test et**
- **Windows ile başlat**, **Şimdi yenile**, **Tanılama raporunu aç**

## Masaüstü modu

<p align="center"><img src="images/masaustu.png" alt="Masaüstü modu" width="100%"></p>

Göstergeyi görev çubuğundan çıkarıp sürükleyerek ekranda istediğiniz yere bırakabilirsiniz. Koyu arka planı açıp kapatabilirsiniz.

## Desteklenen cihazlar

<p align="center"><img src="images/destek.png" alt="Desteklenen cihazlar" width="100%"></p>

| Marka | Cihazlar | Nasıl okunur |
|---|---|---|
| **Logitech** | Lightspeed, Unifying, Bolt alıcıları; G serisi kulaklıklar; USB/Bluetooth Logitech cihazlar | HID++ (G HUB açıksa yüzde doğrudan G HUB'dan) |
| **Logitech G435** | G435 kulaklık, iki alıcı sürümü (046D:0ADF ve 046D:0ACB). Eski alıcıda (0ACB) pil 30 dakikada bir okunur ve okuma anında ses ~0,5 sn kesilir (alıcının yazılım kısıtı); menüden kapatılabilir | Alıcı üzerinden "PA" komutları (pil voltajı) |
| **ZOWIE** | DW / CW serisi kablosuz fareler (U2-DW, EC-DW, S2-DW vb.), alıcı veya kablo | ZOWIE komutu (pil voltajı) |
| **Razer** | Kablosuz fareler ve klavyeler (Viper, DeathAdder, Basilisk, Naga, Orochi, Cobra, Pro Click, BlackWidow V3/V4 Pro vb.), Barracuda X kulaklık | Razer kontrol raporu (OpenRazer protokolü); Barracuda X: Airoha köprüsü |
| **Attack Shark / AJAZZ / Akko** | Rongyuan alıcılı fare ve klavyeler (AJAZZ 2.4G 8K, X68 Pro HE, R3 vb.) | Alıcı durum raporu (F7) |
| **Corsair** | Slipstream kablosuz fare, klavye ve kulaklıklar (Dark Core, Harpoon, Ironclaw, M75, K57, K70/K100 Wireless, HS80, Virtuoso vb.); Void ailesi kulaklıklar | Bragi protokolü / Void komutu |
| **SteelSeries** | Arctis 1/7/9/7+, Arctis Nova 3P/5/7/7P/Pro kulaklıklar; Aerox 3/5/9, Prime, Rival 3/650 fareler | SteelSeries komutları |
| **HyperX** | Cloud II Wireless, Cloud III Wireless, Cloud III S Wireless, Cloud Alpha Wireless, Cloud Alpha 2 Wireless, Cloud Flight | HyperX komutları |
| **Sony** | INZONE H9 II, INZONE H5 | INZONE protokolü |
| **ASUS ROG / TUF** | Kablosuz fareler (Gladius, Keris, Harpe, Spatha, Chakram, Pugio vb.), ROG OMNI alıcısı | ASUS komutu (G-Helper'ın belgelediği) |
| **Glorious, WLmouse** | Model O / O- / D / D- Wireless, WLmouse Beast X serisi ve Sinowealth yongalı fareler | Sinowealth özellik raporu |
| **Fantech, DAREU** | Helios Go XD5, Aria XD7 ve aynı yongalı fareler | Compx özellik raporu |
| **2.4G klavye alıcıları** | "2.4G Wireless Receiver" alıcılı klavyeler: MageGee, AULA, MCHOSE, KZZI, LEOBOG, MARVO, YUNZII vb. | Compx klavye protokolü |
| **Pulsar, ATK / VXE / VGN, Kysona, LAMZU** | X2 V2, X2H, X2A, Xlite V3, VXE R1 serisi, Dragonfly, M600 ve aynı Compx/Nordic yongalı fareler | Compx protokolü (Linux hid-kysona / hid-pulsar) |
| **Tüm markalar** | Bluetooth ve Bluetooth LE ile bağlı kulaklık, mouse, klavye | Windows pil bilgisi / BLE pil servisi |
| **Diğer USB alıcılar** | Pil bilgisini standart HID raporuyla (giriş veya özellik raporu) gönderen cihazlar | Standart HID |

Protokoller [HeadsetControl](https://github.com/Sapd/HeadsetControl), [OpenRazer](https://github.com/openrazer/openrazer), [OpenLinkHub](https://github.com/jurkovic-nikola/OpenLinkHub), [rivalcfg](https://github.com/flozz/rivalcfg), [G-Helper](https://github.com/seerge/g-helper), [OpenRGB](https://gitlab.com/CalcProgrammer1/OpenRGB), [mow](https://github.com/korkje/mow) ve Linux çekirdeğinin hid-kysona sürücüsünün belgelediği komutlara dayanır.

> Not: Her üretici pil bilgisini kendi özel komutuyla verdiği için listede olmayan bir 2.4 GHz alıcının pili görünmeyebilir.

### Çalışmayan cihazı bildir

Cihazınız görünmüyorsa ya da yüzdesi yanlışsa saatin yanındaki pil simgesine sağ tıklayıp **Çalışmayan cihazı bildir...** seçeneğini kullanın (Hakkında penceresinde de bağlantısı var). Program kısa bir rapor hazırlar (Windows sürümü ve kablosuz alıcıların VID:PID kodları; kişisel bilgi içermez):

- **Discord'dan bildir:** rapor panoya kopyalanır ve [ZETX Discord sunucusu](https://discord.gg/kNE7vd8tYJ) açılır, yapıştırıp cihaz modelinizi yazın.
- Raporlar **yalnızca Discord'dan** kabul edilir; e-postayla gönderilen raporlar işleme alınmaz.

### Desteklenmeyen cihazlar

Programda **Diğer → Desteklenmeyen cihazlar** penceresinde de görünen, denenip okunamayan cihazlar:

| Cihaz | Neden |
|---|---|
| Havit Fuxi H3 (2.4 GHz) | Alıcı pil bilgisini vermiyor, yalnızca yazılım güncelleme kanalı var. Bluetooth ile bağlanınca Windows'un yüzdesi okunur. |
| Bloody M590 / MR590 / MR710 | Alıcının gönderdiği verilerde pil alanı yok. |
| Bloody R90 Plus, Bloody WS98 | Üretici yöntemi yayınlamıyor; çalışan bir yöntem bulunamadı. |
| Redragon K530 Pro, Redragon K673 | Alıcı bilinen pil sorgularına yanıt vermiyor. |
| AULA F65, AULA F75 (`3554:FA09`) | Alıcı bilinen pil sorgularına yanıt vermiyor. |
| VGN F1 V5 Turbo+ | Alıcı bilinen pil sorgularına yanıt vermiyor. |
| SteelSeries Apex Pro Mini Wireless | Pil komutu belgelenmemiş. |
| Logitech G522, PRO X 2 LIGHTSPEED | Logitech'in yeni kulaklık protokolü; henüz desteklenmiyor. |
| Rampage ZERON | Üretici yöntemi yayınlamıyor; çalışan bir yöntem bulunamadı. |
| Rampage CLAX | Alıcının VID:PID kodu henüz bilinmiyor (rapor bekleniyor). |
| AJAZZ AJ139 PRO | Alıcı farklı bir kanal kullanıyor; yöntem doğrulanamadı. |
| Glorious Model O 2 Wireless (`093A:822D`) | Pil komutu belgelenmemiş. Bluetooth ile bağlanınca Windows'un yüzdesi okunur. |
| "Gaming Keyboard" (`258A:010C`) | Pil komutu belgelenmemiş. |
| HXSJ T300 (`1EA7:0066`) | Pil komutu belgelenmemiş. |
| Machenike G1 Pro (2.4 GHz) | Kol kendini Xbox 360 kolu olarak tanıtıyor, pil seviyesini Windows'a bildirmiyor. |
| FASHCOLLE G926 (Bluetooth) | Cihaz pil seviyesini Windows'a bildirmiyor. |

Bluetooth cihazlar yalnızca Windows Ayarlar → Bluetooth ekranında yüzde görünüyorsa okunabilir. ATK HUB, G HUB gibi üretici programları açıkken bazı alıcılar okunamaz.

## Kurulum

1. **[ZETX_BATTERY_Kurulum.exe dosyasını indirin](https://github.com/wolkansezer/ZETX-BATTERY/releases/latest/download/ZETX_BATTERY_Kurulum.exe)** ve çalıştırın (tüm sürümler: [Releases](https://github.com/wolkansezer/ZETX-BATTERY/releases)).
2. **Kur**'a tıklayın. Yönetici izni gerekmez; program `%LOCALAPPDATA%\Programs\ZETX BATTERY` klasörüne kurulur, Başlat menüsüne ve masaüstüne kısayol eklenir.
3. Kaldırmak için: **Ayarlar → Uygulamalar → ZETX BATTERY → Kaldır**.

Kurulum istemiyorsanız taşınabilir sürüm: [ZETX_BATTERY.zip](https://github.com/wolkansezer/ZETX-BATTERY/raw/main/indir/ZETX_BATTERY.zip) (zip'i çıkarıp `ZETX BATTERY.exe` dosyasını çalıştırın).

> **SmartScreen uyarısı:** Dosyalar henüz dijital olarak imzalı değil. "Windows bilgisayarınızı korudu" uyarısında **Ek bilgi → Yine de çalıştır** seçin. Kaynak kod açık olduğu için ne yaptığını herkes inceleyebilir. İmzalama için [CODE_SIGNING.md](CODE_SIGNING.md) dosyasına bakın.

Ayarlar şu dosyada tutulur: `%APPDATA%\ZETX BATTERY\settings.json`

## Kaynak koddan derleme

Program Go ile yazıldı; tek dosya, ek kütüphane kurulumu gerektirmez.

```powershell
# Windows: Go 1.24+ kurun (https://go.dev/dl/), sonra:
git clone https://github.com/wolkansezer/ZETX-BATTERY
cd ZETX-BATTERY/src
./build.ps1        # Linux/macOS'ta: ./build.sh
```

Çıktılar `src/dist/` klasörüne yazılır. Kurulum dosyası için Windows'ta [Inno Setup 6](https://jrsoftware.org/isdl.php) kurulu olmalıdır; yoksa yalnızca program ve taşınabilir zip üretilir. Her `main` güncellemesinde GitHub Actions da aynı derlemeyi yapar.

| Dosya | Görevi |
|---|---|
| `main.go`, `render.go` | Pencere, tepsi simgesi, menü, çizim |
| `lgmon.go`, `hidpp.go` | Logitech HID++ (Lightspeed, Unifying, Bolt, G kulaklıklar) |
| `ghub.go` | G HUB açıksa yüzdeleri G HUB'dan okur |
| `steelseries.go` | Marka protokol motoru + SteelSeries cihaz tablosu |
| `vendors.go` | Razer, Corsair, HyperX, Sony INZONE protokolleri |
| `vendors2.go` | ASUS ROG/TUF, Sinowealth (Glorious, WLmouse), Compx (Pulsar, ATK/VXE/VGN, Kysona, LAMZU) protokolleri |
| `g435.go` | Logitech G435 (HID++ kullanmayan iki alıcı sürümü) |
| `update.go` | Güncelleme denetimi ve "Yenilikler" penceresi |
| `report.go` | "Çalışmayan cihazı bildir" penceresi (Discord / e-posta) |
| `bt.go`, `devinfo.go`, `hid.go` | Bluetooth, Bluetooth LE ve standart HID pil bilgisi |
| `setup.iss` | Kurulum programı betiği ([Inno Setup](https://jrsoftware.org/isinfo.php)) |

SteelSeries komut tabloları [HeadsetControl](https://github.com/Sapd/HeadsetControl) ve [rivalcfg](https://github.com/flozz/rivalcfg) projelerinin belgelediği protokollere dayanır.

## Sürüm notları

**v1.7.0**
- **Razer Kraken V3 Pro** (`1532:052C`): alıcının USB seri portu (COM) üzerinden, 9600 baud, istek `01 F3 FF 18 02 20 24`, cevapta seviye ve şarj biti. Razer Synapse açıkken port açılmaz. Kaynak: razer-peripherals-protocol, OmaKraken, [BatteryHub](https://github.com/ferloom/Wireless-Device-Battery-Monitor).
- **SteelSeries Arctis Pro Wireless** (`1038:1290`): `41 AA` bağlantı, `40 AA` seviye 0–4 (HeadsetControl, BatteryHub).
- **ATK / VXE NK NANO alıcı** (`373B:1216`, `1263`, `1264`, `12DC`, `133F`): ATK Dragonfly A9 PLUS, VXE R1 NK; `FF05` koleksiyonunda rapor `08` (BITMOUSE: `07` seviye, `0F` şarj). Kaynak: HaloBattery, mouse-battery, BatteryHub.
- **Rampage FURYZ** (`25A7:FA3F` alıcı, `FA40` kablo): seviye 0–10 (×%10) olarak geliyor, artık doğru çevriliyor; ikisi birden takılıyken tek satır.
- Akko klavyeler (Rongyuan alıcı) artık klavye olarak görünüyor.
- **Desteklenmeyen cihaz uyarısı:** listedeki bir cihazın alıcısı takılıysa "Çalışmayan cihazı bildir" penceresi yerine "Bu cihaz üretici kaynaklı desteklenmiyor" açıklaması çıkar.
- **Raporlar yalnızca Discord'dan:** e-posta ile bildirme seçeneği kaldırıldı; e-postayla gelen raporlar işleme alınmaz.

**v1.6.5**
- Tam ekran oyun / video artık yalnızca kendi monitöründeki çubuğu gizler (ön plandaki tam ekran pencerenin monitörü karşılaştırılır); diğer monitörlerin görev çubuğundaki yüzdeler görünmeye devam eder.

**v1.6.4**
- İkinci monitör düzeltmesi (Windows 11): yeni Windows 11 sürümlerinde ikinci görev çubuğu da ^ okunu ve simgeleri gösteriyor; bunlar pencere olmadan çizildiği için yerleri okunamıyor. Artık ana görev çubuğunun bildirim alanı kadar yer (o çubuğun yüksekliğine göre ölçeklenerek) bırakılıyor, yüzdeler simgelerin üstüne binmiyor.

**v1.6.3**
- **Çoklu monitör:** pil yüzdeleri ikinci ve diğer monitörlerin görev çubuğunda da, o çubuğun saatinin solunda görünür (her `Shell_SecondaryTrayWnd` için ayrı pencere). Windows'ta "Görev çubuğunu tüm ekranlarda göster" açık olmalı. Kapatmak için: **Nerede görünsün → Tüm monitörlerin görev çubuğunda göster**.

**v1.6.2**
- **VGN / VXE / ATK klavyeler (Evision alıcı `320F:5088`, kablo `320F:5055`):** VXE V87, VGN S99, V98 PRO, V98pro V2, N75 PRO, VXE75 (V2), ATK V75X ve "Wireless Gaming Keyboard". `FF1C:0092` koleksiyonunda rapor `04`: istek `04 SL SH 1A VV`, cevapta bayt 8 = seviye, bayt 9 = şarj. Aynı alıcıyı kullanan ama bu soruya cevap vermeyen klavyeler (RAINY 75 PRO, AJAZZ AK966) olduğu için yalnızca bu ürün adları sorgulanır. Protokol: ATK HUB / VGN HUB, [HaloBattery](https://github.com/HeyOkay/HaloBattery) ve [BatteryHub](https://github.com/ferloom/Wireless-Device-Battery-Monitor) belgeleri.

**v1.6.1**
- **Corsair HS80 MAX Wireless** (`1B1C:0A97`) düzeltmesi: Windows'ta alıcının arayüz 4 / `FF42` kanalı çıkış raporu içermiyor (yalnızca dinlenebiliyor), bu yüzden v1.5.1'deki sorgu gönderilemiyordu. Artık bu kanal dinleniyor: kulaklık `03 01 xx 0F xx LL HH` olayıyla pil seviyesini (‰), `03 .. .. 10 .. SS` ile şarj durumunu, `.. 00 .. 36 .. SS` ile bağlantı durumunu kendisi bildiriyor (kaynak: [OpenLinkHub](https://github.com/jurkovic-nikola/OpenLinkHub) hs80maxdongle). Hiçbir şey yazılmadığı için ilk değer, seviye ilk değiştiğinde gelir.

**v1.6.0**
- **Renk ve efekt** menüsü: pil simgeleri ve yüzdeler için varsayılan renk, pil seviyesine göre renk (%50 üstü yeşil, %21–50 sarı, %20 ve altı kırmızı), 8 sabit renk (turuncu, kırmızı, yeşil, mavi, mor, pembe, sarı, camgöbeği) veya **RGB renk döngüsü** (cihazlar arasında akan gökkuşağı).
- **Efektler:** nefes (2,4 saniyede bir yavaşça söner ve yanar) ve yanıp sönme. "Efekt yalnızca pil düşükken" seçilirse yalnızca pili düşük cihaz yanıp söner.
- Animasyon yalnızca RGB veya efekt açıkken çalışır (saniyede 20 kare); tam ekran oyunda çizim durur. Gizli simgeler modunda renkler görünmez.

**v1.5.1**
- **Corsair HS80 MAX Wireless** (`1B1C:0A97`), **VOID WIRELESS V2** (`1B1C:2A08`), **VIRTUOSO MAX WIRELESS** (`1B1C:2A02`): alıcı ve kulaklık uyandırıldıktan sonra Bragi özelliği `0x0F` okunur. Protokol: [HeadsetControl](https://github.com/Sapd/HeadsetControl) (corsair_void_v2w).
- **XInput oyun kolları:** Windows'un `XInputGetBatteryInformation` ile bildirdiği seviye (4 kademe, yaklaşık yüzde). Bluetooth'tan zaten görünen kol varsa tekrar eklenmez.
- Desteklenmeyenler listesine Glorious Model O 2 Wireless ve `258A:010C` "Gaming Keyboard" eklendi.

**v1.5.0**
- **Çoklu dil:** Türkçe, English, Deutsch, Español, Français, Русский, Português. Windows diline göre otomatik seçilir; menüdeki **Dil / Language** ile değiştirilebilir. Kurulum programı da bu dillerde.
- **Desteklenmeyen cihazlar** penceresi (Diğer menüsü, Hakkında ve rapor penceresinden de açılır): okunamayan cihazlar ve nedenleri.
- Sesli okuma seçilen dilin Windows sesini kullanır.
- Yeni Discord davet bağlantısı: [discord.gg/kNE7vd8tYJ](https://discord.gg/kNE7vd8tYJ)

**v1.4.15**
- **"2255" alıcılı fareler** (`A8A5:2255`, kablo `A8A4:2255`): Smailwolf RS6, AJAZZ AJ139 V2 MC, K-Snake X11, Noir M2-NEX, MCHOSE G7 Pro vb.; ayrıca **MCHOSE G3 V2** (`3837:4245`, kablo `3837:418C`). Pil isteği `55 30 A5 …` (iki biçim denenir, yanıt veren hatırlanır). Protokol: [qu1ncky/BatteryTray](https://github.com/qu1ncky/BatteryTray), [ajazz-aj139-macos](https://github.com/werquess/ajazz-aj139-macos) (MIT).

**v1.4.14**
- **Razer BlackShark V3** (`1532:057A`): Synapse'in gönderdiği salt okuma istekleriyle (rapor `02`, komut `21` pil, `2A` şarj). Kulaklık sık sorulunca 2.4 GHz bağlantısını kopardığı için **5 dakikada bir** okunur; yüzde birkaç dakika geriden gelebilir.
- Aynı protokolle **Razer BlackShark V2 HyperSpeed**, **Kraken V4**, **Kraken V4 Pro** ve **Kraken Kitty V3 Pro** (dakikada bir). Protokol: [qu1ncky/BatteryTray](https://github.com/qu1ncky/BatteryTray) (MIT), OpenRazer.

**v1.4.13**
- **MCHOSE V9 Pro** kulaklık (`291D:385D`, C-Media alıcısı), ayrıca aynı isteği kullanan **MCHOSE X9** (`3837:6045`) ve **FIFINE HT6** (`3142:00C3`). Üreticinin M HUB programının sorduğu durum isteği (`55 65 01`) dakikada bir gönderilir; yüzde ve şarj durumu gösterilir. Protokol: [qu1ncky/BatteryTray](https://github.com/qu1ncky/BatteryTray) (MIT).

**v1.4.12**
- **Xenta alıcılı fareler** (`1D57:FA60`, 8K alıcı `1D57:FA65`): Attack Shark R1, X6, X11, X3, V3, X8 serileri, FURYCUBE, Delux, Inphic, MAMBASNAKE. Alıcıya hiçbir şey gönderilmez; farenin yaklaşık 2 saniyede bir kendiliğinden gönderdiği pil raporu dinlenir. R1 / X6 yüzdeyi 10'luk adımlarla bildirir. Protokol: [daeoxide/attackshark-battery-windows](https://github.com/daeoxide/attackshark-battery-windows), [qu1ncky/BatteryTray](https://github.com/qu1ncky/BatteryTray) (MIT).
- "Çalışmayan cihazı bildir" raporuna "Diğer USB cihazları" bölümü eklendi: özel (üreticiye ait) kanalı olmayan alıcılar önceki raporlarda hiç görünmüyordu.

**v1.4.11**
- **Rampage Zenith Pro** (`260D:1114`, `260D:1143`). Program bu fareyi tanıyor ama pil sorusunu yanlış yöntemle (özellik raporu olarak) gönderiyordu; artık Compx çıkış raporuyla soruluyor. Aynı düzeltme **DAREU A950 Wing / A950 Air, CM610 MAX ve AE6 V2** için de geçerli.

**v1.4.10**
- **ATK N9 Ultra / N9 Pro** kulaklıklar (`373B:1204`, `373B:11CB`). Alıcının seri portu üzerinden, ATK HUB'ın yaptığı gibi dakikada bir okunur; ATK HUB açıkken port meşgul olduğu için okunamaz. Protokol: [ibroxiim/atk-n9-mac](https://github.com/ibroxiim/atk-n9-mac), [qu1ncky/BatteryTray](https://github.com/qu1ncky/BatteryTray) (MIT).
- **PixArt 8K alıcısı** (`093A:522C`, Incott fareler vb.): hiçbir şey gönderilmez, farenin kullanılırken kendi gönderdiği pil raporu dinlenir (deneysel). Aynı alıcı kimliğini kullanan bazı markalar bu raporu yalnızca kendi yazılımına gönderir; onlar görünmez.

**v1.4.9**
- "Çalışmayan cihazı bildir" raporu ve tanılama dosyası artık Windows'un bildiği Bluetooth cihazlarını da listeler (ad, bağlı mı, pil bildiriyor mu, tür). Bluetooth ile bağlı olup görünmeyen cihazların nedeni böylece tek rapordan anlaşılır.
- Bilgisayarın kendi Intel bileşeni (`8087:…`) artık "tanınmayan alıcı" olarak listelenmez.

**v1.4.8**
- **MageGee Light75 / Light87, Yunzii B87** ve aynı I-CHIP alıcısını (`056D:C077` "Wireless Receiver") kullanan klavyeler (Ducky OK-M 2.4G, T87 vb.). Alıcı, klavyenin son bağlantısındaki yüzdeyi kendi belleğinden verir; 2 dakikada bir sorulur. Protokol: [jordan-lee-code/yunzii-applet](https://github.com/jordan-lee-code/yunzii-applet) (MIT).

**v1.4.7**
- **Rongyuan alıcılı klavye ve fareler** (Attack Shark, AJAZZ, Akko, Royuan ve aynı alıcıyı kullanan diğer markalar; VID 3151 ve 87 alıcı kimliği: AJAZZ 2.4G 8K `3151:5007`, Attack Shark X68 Pro HE `3151:5026`, Attack Shark R3 `3151:402D` vb.). Alıcıya 30 saniyede bir yalnızca durum sorusu gönderilir; aynı alıcıya bağlı fare ve klavye ayrı ayrı gösterilir. Protokol: [qu1ncky/BatteryTray](https://github.com/qu1ncky/BatteryTray) (MIT).
- **Razer Barracuda X** (2022, `1532:0550` ve `1532:0552` alıcıları). Kulaklık pil voltajını bildirir, yüzde bundan hesaplanır; 5 dakikada bir okunur. Protokol: [mehdibouchami/razer-barracuda-x-battery](https://github.com/mehdibouchami/razer-barracuda-x-battery) (MIT).
- **Göstergenin gidip gelmesi düzeltildi** (ATK X1 vb.): alıcı, fare uyuduğunda veya tek bir paket kaçtığında "kapalı" yanıtı verebiliyor; bilinen yüzde artık alıcı yaklaşık 1 dakika boyunca aynı şeyi söylemeden değişmiyor.
- Sinowealth yongalı **klavyelere** (Redragon K530 Pro `258A:0049` vb.) artık fare pil komutu gönderilmiyor; bu klavyelerin bilinen bir pil sorgusu yok.

**v1.4.6** ([@Selahattintoy](https://github.com/Selahattintoy)'un katkısı, #3)
- Görev çubuğuna tıklayınca göstergenin yaklaşık 1 saniye kaybolması giderildi.
- Sağ tık menüsü yenilendi: Windows'un koyu/açık temasına uyar, göstergeye doğrudan sağ tıklanır, %70 boyut seçeneği.
- Yeni "Gizli simgelerde" görünümü: saatin yanındaki ^ alanında her cihaz için ayrı simge.
- Oyun kolu türü; kapalı Bluetooth LE cihazlarının eski yüzdeyle görünmesi giderildi.

**v1.4.5**
- **Bağlantı sorunu düzeltmesi:** program yanıt vermeyen bir alıcıya 30 saniyede bir yeniden soru gönderiyordu; bazı klavyelerde (ortak "2.4G Wireless Receiver" alıcılı Redragon K673 vb.) bu, ışıkların yanıp sönmesine veya bağlantının kopmasına yol açabiliyordu. Artık bu klavye alıcısına yalnızca bir kez soruluyor, sonra sadece klavyenin kendi gönderdiği pil bildirimi dinleniyor. Yanıt vermeyen diğer alıcılara da giderek seyrekleşen aralıklarla (en çok 15 dakikada bir) soruluyor. Aynı rapor boyutuna sahip bilinmeyen markalı alıcılara artık hiç soru gönderilmiyor.
- **ZOWIE** DW / CW kablosuz fareler (U2-DW, EC-DW, S2-DW vb.). Protokol: [IgnacioBarb/zowie-battery-tray](https://github.com/IgnacioBarb/zowie-battery-tray) (MIT).
- **Gravion** klavyeler (A8A6 alıcısı) için yalnızca dinleyen deneysel destek.
- Güncelleme denetimi 6 saat yerine saatte bir.

**v1.4.4**
- Kurulum programı artık [Inno Setup](https://jrsoftware.org/isinfo.php) ile üretiliyor (önceden projeye özel bir kurulum programıydı). Amaç, antivirüslerin yapay zekâ tabanlı yanlış alarmlarını azaltmak. Eski sürümün üzerine kurulabilir; ayarlar korunur.
- Sürümlere taşınabilir zip (`ZETX_BATTERY_Tasinabilir.zip`) eklendi.

**v1.4.3**
- **Logitech G435** desteği. Bu kulaklık diğer Logitech kulaklıklar gibi HID++ kullanmadığı için görünmüyordu. Yeni alıcı (046D:0ADF) 5 dakikada bir, eski alıcı (046D:0ACB) 30 dakikada bir okunur. Eski alıcıda her okumada ses ve mikrofon yaklaşık yarım saniye kesilir; menüdeki "G435 pilini oku" seçeneğiyle kapatılabilir. Yüzde, pil voltajından tahmin edilir. Protokol: [deddroid/logitech-g435-battery](https://github.com/deddroid/logitech-g435-battery) ve [DsGrilo/G435-Battery-app](https://github.com/DsGrilo/G435-Battery-app) (MIT).

**v1.4.2**
- **Fantech Helios Go XD5** (25A7:FA7B / FA7C) ve aynı yongalı fareler.
- **"2.4G Wireless Receiver"** (3554:FA09) alıcılı klavyeler: MageGee, AULA, MCHOSE, KZZI, LEOBOG, MARVO, YUNZII vb.
- **Güncelleme bildirimi:** yeni sürüm yayınlandığında program bildirim gösterir, yenilikleri ve indirme bağlantısını açar (menü › Güncelleme). Güncellemeden sonra ilk açılışta "Yenilikler" gösterilir. Hiçbir şey kendiliğinden indirilmez veya çalıştırılmaz.

**v1.4.1**
- **HyperX Cloud III S Wireless** (03F0:06BE / 02CC) ve **Cloud III Wireless** kulaklık desteği.
- **VGN** Dragonfly alıcıları (F1 serisi, 4K alıcı): pil bilgisinin geldiği koleksiyon (FF02) önce deneniyor.

**v1.4.0**
- **Bluetooth farelerde Hz düşmesi giderildi:** Bluetooth cihazlara artık sık sık doğrudan istek gönderilmiyor. Pil bilgisi Windows'un zaten tuttuğu değerden okunuyor; cihaza doğrudan soru en fazla 5 dakikada bir gidiyor (önceden Logitech Bluetooth cihazlara 2 saniyede bir, BLE pil servisine her taramada gidiyordu). Bluetooth yeniden bağlanırken oluşan art arda taramalar da sınırlandı.
- Yeni markalar: **ASUS ROG / TUF** kablosuz fareler, **Glorious** Model O/D Wireless, **WLmouse**, **Pulsar**, **ATK / VXE / VGN**, **Kysona**, **LAMZU** ve aynı Compx/Sinowealth yongalarını kullanan diğer 2.4 GHz fareler.
- Standart HID pil bilgisi artık özellik raporlarından ve "Battery System" sayfasından da okunuyor.
- Diğer markaların alıcıları 4 yerine 10 saniyede bir okunuyor (kablosuz bağlantı daha sakin).
- Yeni **Çalışmayan cihazı bildir** penceresi: rapor hazır olarak Discord'a veya e-postayla gönderilebilir.

**v1.3.0**
- Yeni markalar: **Razer** (kablosuz fare ve klavyeler), **Corsair** (Slipstream fare/klavye/kulaklıklar ve Void ailesi), **HyperX** (Cloud II Wireless, Cloud Alpha Wireless, Cloud Alpha 2 Wireless, Cloud Flight), **Sony INZONE** (H9 II, H5).
- Desteklenmeyen bir alıcı bulunduğunda tanılama raporuna cihaz kimliği yazılır.

**v1.2.1**
- Antivirüslerin yanlış alarm vermesine yol açan kalıplar kaldırıldı: PowerShell, gizli komut satırı ve "taskkill" kullanılmıyor; kısayollar, sesli okuma ve program kapatma Windows'un kendi işlevleriyle yapılıyor.
- Exe dosyalarına simge, sürüm bilgisi ve yayıncı bilgisi eklendi (GitHub Actions derlemesi).

**v1.2.0**
- Yeni bildirim sistemi: Windows bildirim ayarlarından bağımsız, ekranın sağ altında açılan bildirim kutusu.
- Sesli bildirim: uyarı sesi veya Türkçe sesli okuma ("Mouse pili yüzde 15").
- Menü → **Bildirimler**: metin (açılır kutu / Windows bildirimi) ve ses (kapalı / uyarı sesi / sesli okuma) seçimi.

**v1.1.0**
- SteelSeries desteği: Arctis 1 / 7 / 9 / 7+, Arctis Nova 3P / 5 / 7 / 7P / Pro kulaklıklar; Aerox 3 / 5 / 9, Prime, Rival 3 / 650 kablosuz fareler.
- Simge boyutu ayarı: menü → **Simge boyutu** (%80–%200); masaüstü modunda fare tekerleğiyle büyütüp küçültme.
- Kurulum programı ve Uygulamalar listesinden kaldırma.
- Kaynak kod açık (MIT lisansı).

**v1.0.4**
- G HUB açıksa pil yüzdeleri doğrudan G HUB'dan okunur; iki programda aynı değer görünür.
- G HUB kapalıyken G733 ve benzeri kulaklıklar için yeni voltaj tablosu.
- Tanılama raporu artık eski kayıtları da tutar.

**v1.0.3**
- Pil yüzdesi artık cihazın en hassas bilgisinden okunur (gerçek yüzde, yoksa voltaj, en son kaba seviye); G HUB'daki değere yaklaşır.
- Kulaklıklarda voltaj dalgalanması yumuşatıldı; ses çalarken yüzde zıplamaz.
- Şarj sırasında cihazın "uykuda" veya hatalı görünmesi düzeltildi.
- Tanılama raporuna ham pil değerleri eklendi.

**v1.0.2**
- Logitech cihazların pil yüzdesi artık 2 saniyede bir güncellenir (önceden 60 saniye).
- Şarj kablosu takılınca veya çıkarılınca şimşek simgesi anında değişir; takılı kalma hatası düzeltildi.
- Alıcı, kablo veya Bluetooth cihaz takılıp çıkarılınca tarama hemen yenilenir.
- Mouse şarj kablosuyla takılıyken alıcıdaki "uykuda" kopyası gizlenir.

**v1.0.1**
- Logitech alıcılarında mouse'un görünmemesi hatası düzeltildi.
- Uykudaki Logitech cihazlar da soluk olarak gösterilir.
- Pil bilgisi vermeyen bağlı Bluetooth klavye, mouse ve kulaklıklar `--` ile gösterilir.
- Menüye **Tanılama raporunu aç** eklendi.

**v1.0.0**
- İlk sürüm.

## English

**ZETX BATTERY** shows the battery level of wireless headsets, mice and keyboards on the Windows taskbar, right next to the clock, and warns you when it gets low. Free and open source (MIT).

- Languages: English, Türkçe, Deutsch, Español, Français, Русский, Português (follows the Windows language; change it from the **Dil / Language** menu).
- Supports 2.4 GHz receivers and cables of Logitech, Razer, Corsair, SteelSeries, HyperX, Sony INZONE, ASUS ROG / TUF, Glorious, Pulsar, ATK / VXE / VGN, LAMZU, Attack Shark, AJAZZ, DAREU, MCHOSE and others, plus Bluetooth devices that report their battery to Windows.
- **Download:** [latest release](https://github.com/wolkansezer/ZETX-BATTERY/releases/latest) → `ZETX_BATTERY_Kurulum.exe`.
- Device not working? Right-click the tray icon → **Report a device that doesn't work...**, and send the report on [Discord](https://discord.gg/kNE7vd8tYJ). Devices that can't be read are listed under **More → Unsupported devices** (see the table above).

## İletişim

- **Sahibi:** Volkan Sezer
- **Discord:** [discord.gg/kNE7vd8tYJ](https://discord.gg/kNE7vd8tYJ)
- **Instagram:** [@zetxtv](https://instagram.com/zetxtv)
- **E-posta:** [volkan.sezer@outlook.com.tr](mailto:volkan.sezer@outlook.com.tr)
