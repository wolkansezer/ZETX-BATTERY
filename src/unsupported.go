//go:build windows

package main

import "strings"

// Devices users reported that the program can't read (yet), with the reason. Shown from the menu
// ("Desteklenmeyen cihazlar") so people know before reporting the same device again.

type unsupDev struct {
	name   string
	reason string   // Turkish text, translated with T()
	ids    []string // "VID:PID" of the receiver: seeing one of these means this device is present
}

var unsupportedDevices = []unsupDev{
	{ids: []string{"1A34:F517"}, name: "Havit Fuxi H3 (2.4 GHz)", reason: "Alıcı pil bilgisini dışarı vermiyor; yalnızca yazılım güncelleme kanalı var. Bluetooth ile bağlarsanız Windows'un gösterdiği yüzde okunur."},
	{ids: []string{"10D6:4801"}, name: "Bloody M590 / MR590 / MR710", reason: "Alıcının gönderdiği verilerde pil alanı yok."},
	{ids: []string{"09DA:3886", "09DA:31FF", "1956:3005"}, name: "Bloody R90 Plus, Bloody WS98", reason: "Üretici pil okuma yöntemini yayınlamıyor; çalışan bir yöntem bulunamadı."},
	{ids: []string{"258A:0049", "258A:002A"}, name: "Redragon K530 Pro, Redragon K673", reason: "Alıcı bilinen pil sorgularına yanıt vermiyor."},
	{name: "AULA F65, AULA F75 (3554:FA09)", reason: "Alıcı bilinen pil sorgularına yanıt vermiyor."},
	{ids: []string{"391D:1A23"}, name: "VGN F1 V5 Turbo+", reason: "Alıcı bilinen pil sorgularına yanıt vermiyor."},
	{ids: []string{"1038:1624"}, name: "SteelSeries Apex Pro Mini Wireless", reason: "Bu modelin pil komutu belgelenmemiş."},
	{name: "Logitech G522, PRO X 2 LIGHTSPEED", reason: "Logitech'in yeni kulaklık protokolünü kullanıyor; henüz desteklenmiyor."},
	{ids: []string{"32C2:0018"}, name: "Rampage ZERON", reason: "Üretici pil okuma yöntemini yayınlamıyor; çalışan bir yöntem bulunamadı."},
	{name: "Rampage CLAX", reason: "Alıcının model kodu (VID:PID) henüz bilinmiyor. Rapor gönderirseniz incelenir."},
	{ids: []string{"248A:5C2E"}, name: "AJAZZ AJ139 PRO", reason: "Alıcı farklı bir kanal kullanıyor; yöntem doğrulanamadı."},
	{ids: []string{"093A:822D"}, name: "Glorious Model O 2 Wireless (093A:822D)", reason: "Bu modelin pil komutu belgelenmemiş. Bluetooth ile bağlarsanız Windows'un gösterdiği yüzde okunur."},
	{ids: []string{"258A:010C"}, name: "\"Gaming Keyboard\" (258A:010C)", reason: "Bu modelin pil komutu belgelenmemiş."},
	{ids: []string{"1EA7:0066"}, name: "HXSJ T300 (1EA7:0066)", reason: "Bu modelin pil komutu belgelenmemiş."},
	{name: "Machenike G1 Pro (2.4 GHz)", reason: "Kol kendini Xbox 360 kolu olarak tanıtıyor ve pil seviyesini Windows'a bildirmiyor."},
	{name: "FASHCOLLE G926 (Bluetooth)", reason: "Cihaz pil seviyesini Windows'a bildirmiyor (Windows Ayarlar'da da yüzde görünmüyor)."},
}

var unsupportedNotes = []string{
	"Bluetooth cihazlar yalnızca Windows Ayarlar > Bluetooth ekranında pil yüzdesi görünüyorsa okunabilir.",
	"Üreticinin kendi programı (ATK HUB, G HUB vb.) açıkken bazı alıcılar okunamaz; o programı kapatıp deneyin.",
}

func (a *App) unsupportedDialog() {
	var b strings.Builder
	b.WriteString(T("Aşağıdaki cihazlar denendi ama pil bilgisini okumanın güvenilir bir yolu bulunamadı. Yeni bir yöntem bulunursa güncellemeyle eklenir."))
	b.WriteString("\n\n")
	for _, d := range unsupportedDevices {
		b.WriteString("• " + d.name + "\n    " + T(d.reason) + "\n")
	}
	b.WriteString("\n" + T("Genel notlar") + ":\n")
	for _, n := range unsupportedNotes {
		b.WriteString("• " + T(n) + "\n")
	}
	b.WriteString("\n" + T("Raporlar yalnızca Discord'dan kabul edilir; e-postayla gönderilen raporlar işleme alınmaz.") + "\n")
	b.WriteString("\n" + T("Cihazınız listede yok ve çalışmıyorsa:"))
	pressed := a.simpleDialog(appName+" — "+T("Desteklenmeyen cihazlar"), T("Bu cihazların pilini şimdilik okuyamıyoruz"), b.String(), []dlgButton{
		{101, T("Çalışmayan cihazı bildir\nRapor hazırlanır ve Discord'dan gönderilir.")},
		{102, T("Discord sunucusuna katıl\nSorular ve cihaz bildirimleri için.")},
	})
	switch pressed {
	case 101:
		a.reportDialog()
	case 102:
		shellOpen(discordURL)
	}
}

// presentUnsupported lists the unsupported devices whose receiver is plugged in now.
func presentUnsupported() []unsupDev {
	unknownMu.Lock()
	lines := append(append([]string{}, otherHID...), unknownRecvs...)
	unknownMu.Unlock()
	seen := map[string]bool{}
	for _, l := range lines {
		if len(l) >= 9 {
			seen[strings.ToUpper(l[:9])] = true
		}
	}
	var out []unsupDev
	for _, d := range unsupportedDevices {
		for _, id := range d.ids {
			if seen[id] {
				out = append(out, d)
				break
			}
		}
	}
	return out
}

// unsupportedGate runs before the report window. When a device that can't be read is plugged in,
// it says so instead of letting the user send a report about it. It returns true when the user
// still wants to report another device.
func (a *App) unsupportedGate() bool {
	found := presentUnsupported()
	if len(found) == 0 {
		return true
	}
	var b strings.Builder
	for _, d := range found {
		b.WriteString("• " + d.name + "\n    " + T(d.reason) + "\n")
	}
	b.WriteString("\n" + T("Bu cihaz için rapor göndermeyin: üretici pil bilgisini paylaşmadığı sürece eklenemez. Yeni bir yöntem bulunursa güncellemeyle gelir."))
	pressed := a.simpleDialog(appName+" — "+T("Çalışmayan cihazı bildir"), T("Bu cihaz üretici kaynaklı desteklenmiyor"), b.String(), []dlgButton{
		{101, T("Tamam")},
		{102, T("Listede olmayan başka bir cihaz için rapor göndereceğim")},
	})
	return pressed == 102
}
