//go:build windows

package main

import "strings"

// Devices users reported that the program can't read (yet), with the reason. Shown from the menu
// ("Desteklenmeyen cihazlar") so people know before reporting the same device again.

type unsupDev struct {
	name   string
	reason string // Turkish text, translated with T()
}

var unsupportedDevices = []unsupDev{
	{"Havit Fuxi H3 (2.4 GHz)", "Alıcı pil bilgisini dışarı vermiyor; yalnızca yazılım güncelleme kanalı var. Bluetooth ile bağlarsanız Windows'un gösterdiği yüzde okunur."},
	{"Bloody M590 / MR590 / MR710", "Alıcının gönderdiği verilerde pil alanı yok."},
	{"Bloody R90 Plus, Bloody WS98", "Üretici pil okuma yöntemini yayınlamıyor; çalışan bir yöntem bulunamadı."},
	{"Redragon K530 Pro, Redragon K673", "Alıcı bilinen pil sorgularına yanıt vermiyor."},
	{"AULA F65, AULA F75 (3554:FA09)", "Alıcı bilinen pil sorgularına yanıt vermiyor."},
	{"VGN F1 V5 Turbo+", "Alıcı bilinen pil sorgularına yanıt vermiyor."},
	{"SteelSeries Apex Pro Mini Wireless", "Bu modelin pil komutu belgelenmemiş."},
	{"Logitech G522, PRO X 2 LIGHTSPEED", "Logitech'in yeni kulaklık protokolünü kullanıyor; henüz desteklenmiyor."},
	{"Rampage ZERON", "Üretici pil okuma yöntemini yayınlamıyor; çalışan bir yöntem bulunamadı."},
	{"Rampage CLAX", "Alıcının model kodu (VID:PID) henüz bilinmiyor. Rapor gönderirseniz incelenir."},
	{"AJAZZ AJ139 PRO", "Alıcı farklı bir kanal kullanıyor; yöntem doğrulanamadı."},
	{"Glorious Model O 2 Wireless (093A:822D)", "Bu modelin pil komutu belgelenmemiş. Bluetooth ile bağlarsanız Windows'un gösterdiği yüzde okunur."},
	{"\"Gaming Keyboard\" (258A:010C)", "Bu modelin pil komutu belgelenmemiş."},
	{"FASHCOLLE G926 (Bluetooth)", "Cihaz pil seviyesini Windows'a bildirmiyor (Windows Ayarlar'da da yüzde görünmüyor)."},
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
	b.WriteString("\n" + T("Cihazınız listede yok ve çalışmıyorsa:"))
	pressed := a.simpleDialog(appName+" — "+T("Desteklenmeyen cihazlar"), T("Bu cihazların pilini şimdilik okuyamıyoruz"), b.String(), []dlgButton{
		{101, T("Çalışmayan cihazı bildir\nRapor hazırlanır; Discord veya e-posta ile gönderebilirsiniz.")},
		{102, T("Discord sunucusuna katıl\nSorular ve cihaz bildirimleri için.")},
	})
	switch pressed {
	case 101:
		a.reportDialog()
	case 102:
		shellOpen(discordURL)
	}
}
