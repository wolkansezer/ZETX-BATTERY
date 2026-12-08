//go:build windows

package main

import (
	"strings"
	"sync/atomic"
)

// Multi-language support. Every UI text in the code is written in Turkish and passed through T();
// T returns the translation for the active language (English when a text has no translation in
// the chosen language, the Turkish original as last resort).

type langInfo struct {
	code   string
	native string
	lcids  []string // SAPI voice "Language" attribute values (hex, no leading zeros)
}

var languages = []langInfo{
	{"tr", "Türkçe", []string{"41f"}},
	{"en", "English", []string{"409", "809", "c09", "1009", "4009"}},
	{"de", "Deutsch", []string{"407", "c07", "807"}},
	{"es", "Español", []string{"c0a", "40a", "80a", "2c0a"}},
	{"fr", "Français", []string{"40c", "c0c", "80c", "100c"}},
	{"ru", "Русский", []string{"419"}},
	{"pt", "Português", []string{"416", "816"}},
}

var curLang atomic.Value // string

func lang() string {
	if v, ok := curLang.Load().(string); ok && v != "" {
		return v
	}
	return "tr"
}

// windowsLang maps the Windows display language to one of ours (English when not translated).
func windowsLang() string {
	r, _, _ := kernel32.NewProc("GetUserDefaultUILanguage").Call()
	switch r & 0x3FF { // primary language id
	case 0x1F:
		return "tr"
	case 0x07:
		return "de"
	case 0x0A:
		return "es"
	case 0x0C:
		return "fr"
	case 0x19:
		return "ru"
	case 0x16:
		return "pt"
	}
	return "en"
}

// setLang applies the user's choice ("" = follow Windows).
func setLang(choice string) {
	l := choice
	if l == "" {
		l = windowsLang()
	}
	for _, x := range languages {
		if x.code == l {
			curLang.Store(l)
			return
		}
	}
	curLang.Store("en")
}

func langVoiceIDs() []string {
	for _, x := range languages {
		if x.code == lang() {
			return x.lcids
		}
	}
	return nil
}

var langIndex = map[string]int{"en": 0, "de": 1, "es": 2, "fr": 3, "ru": 4, "pt": 5}

// T translates a Turkish UI text into the active language.
func T(s string) string {
	l := lang()
	if l == "tr" {
		return s
	}
	tr, ok := trTable[s]
	if !ok {
		return s
	}
	if i, ok := langIndex[l]; ok && tr[i] != "" {
		return tr[i]
	}
	if tr[0] != "" {
		return tr[0]
	}
	return s
}

// trName translates the Turkish words the program puts into generic device names
// ("AJAZZ kablosuz mouse" -> "AJAZZ wireless mouse").
func trName(s string) string {
	if lang() == "tr" {
		return s
	}
	for _, w := range []string{"Kablosuz cihaz", "kablosuz klavye", "kablosuz mouse", "kablosuz kulaklık", "Kablosuz", "kablosuz", "Klavye", "klavye", "Kulaklık", "kulaklık", "alıcı", "fare", "Fare"} {
		if strings.Contains(s, w) {
			s = strings.ReplaceAll(s, w, T(w))
		}
	}
	return s
}

// Translations: {English, Deutsch, Español, Français, Русский, Português}
var trTable = map[string][6]string{
	// device kinds and generic names
	"Kulaklık":          {"Headset", "Headset", "Auriculares", "Casque", "Гарнитура", "Headset"},
	"kulaklık":          {"headset", "Headset", "auriculares", "casque", "гарнитура", "headset"},
	"Mouse":             {"Mouse", "Maus", "Ratón", "Souris", "Мышь", "Mouse"},
	"Klavye":            {"Keyboard", "Tastatur", "Teclado", "Clavier", "Клавиатура", "Teclado"},
	"klavye":            {"keyboard", "Tastatur", "teclado", "clavier", "клавиатура", "teclado"},
	"Oyun kolu":         {"Gamepad", "Gamepad", "Mando", "Manette", "Геймпад", "Controle"},
	"Cihaz":             {"Device", "Gerät", "Dispositivo", "Appareil", "Устройство", "Dispositivo"},
	"Kablosuz cihaz":    {"Wireless device", "Drahtloses Gerät", "Dispositivo inalámbrico", "Appareil sans fil", "Беспроводное устройство", "Dispositivo sem fio"},
	"kablosuz klavye":   {"wireless keyboard", "Funktastatur", "teclado inalámbrico", "clavier sans fil", "беспроводная клавиатура", "teclado sem fio"},
	"kablosuz mouse":    {"wireless mouse", "Funkmaus", "ratón inalámbrico", "souris sans fil", "беспроводная мышь", "mouse sem fio"},
	"kablosuz kulaklık": {"wireless headset", "Funk-Headset", "auriculares inalámbricos", "casque sans fil", "беспроводная гарнитура", "headset sem fio"},
	"Kablosuz":          {"Wireless", "Drahtlos", "Inalámbrico", "Sans fil", "Беспроводной", "Sem fio"},
	"kablosuz":          {"wireless", "drahtlos", "inalámbrico", "sans fil", "беспроводной", "sem fio"},
	"alıcı":             {"receiver", "Empfänger", "receptor", "récepteur", "приёмник", "receptor"},
	"fare":              {"mouse", "Maus", "ratón", "souris", "мышь", "mouse"},
	"Fare":              {"Mouse", "Maus", "Ratón", "Souris", "Мышь", "Mouse"},
	"Cihaz yok":         {"No device", "Kein Gerät", "Sin dispositivo", "Aucun appareil", "Нет устройств", "Sem dispositivo"},

	"Tüm monitörlerin görev çubuğunda göster": {"Show on the taskbar of every monitor", "Auf der Taskleiste jedes Monitors anzeigen", "Mostrar en la barra de tareas de todos los monitores", "Afficher sur la barre des tâches de chaque écran", "Показывать на панели задач всех мониторов", "Mostrar na barra de tarefas de todos os monitores"},

	// reports only on Discord, unsupported gate
	"Raporlar yalnızca Discord'dan kabul edilir; e-postayla gönderilen raporlar işleme alınmaz.":                                           {"Reports are only accepted on Discord; reports sent by e-mail are not processed.", "Berichte werden nur über Discord angenommen; per E-Mail gesendete Berichte werden nicht bearbeitet.", "Los informes solo se aceptan en Discord; los enviados por correo no se procesan.", "Les rapports ne sont acceptés que sur Discord ; ceux envoyés par e-mail ne sont pas traités.", "Отчёты принимаются только в Discord; отчёты по почте не обрабатываются.", "Os relatórios só são aceitos no Discord; os enviados por e-mail não são processados."},
	"Çalışmayan cihazı bildir\nRapor hazırlanır ve Discord'dan gönderilir.":                                                                {"Report a device\nA report is prepared and sent on Discord.", "Gerät melden\nEin Bericht wird erstellt und über Discord gesendet.", "Informar de un dispositivo\nSe prepara un informe y se envía por Discord.", "Signaler un appareil\nUn rapport est préparé et envoyé sur Discord.", "Сообщить об устройстве\nГотовится отчёт для отправки в Discord.", "Relatar dispositivo\nUm relatório é preparado e enviado pelo Discord."},
	"Bu cihaz üretici kaynaklı desteklenmiyor":                                                                                             {"This device is not supported because of its maker", "Dieses Gerät wird herstellerbedingt nicht unterstützt", "Este dispositivo no es compatible por causa del fabricante", "Cet appareil n'est pas pris en charge à cause du fabricant", "Устройство не поддерживается по вине производителя", "Este dispositivo não é suportado por causa do fabricante"},
	"Bu cihaz için rapor göndermeyin: üretici pil bilgisini paylaşmadığı sürece eklenemez. Yeni bir yöntem bulunursa güncellemeyle gelir.": {"Please don't send a report for this device: it can't be added unless the maker shares the battery data. If a method is found, it will come in an update.", "Bitte senden Sie für dieses Gerät keinen Bericht: Ohne Akkudaten vom Hersteller kann es nicht hinzugefügt werden. Wird eine Methode gefunden, kommt sie per Update.", "No envíe un informe de este dispositivo: no se puede añadir si el fabricante no comparte los datos de batería. Si se encuentra un método, llegará con una actualización.", "N'envoyez pas de rapport pour cet appareil : il ne peut être ajouté que si le fabricant partage les données de batterie. Si une méthode est trouvée, elle arrivera par mise à jour.", "Не отправляйте отчёт об этом устройстве: его нельзя добавить, пока производитель не раскроет данные о заряде. Если способ найдётся, он появится в обновлении.", "Não envie relatório deste dispositivo: ele não pode ser adicionado se o fabricante não compartilhar os dados de bateria. Se um método for encontrado, virá numa atualização."},
	"Tamam": {"OK", "OK", "Aceptar", "OK", "ОК", "OK"},
	"Listede olmayan başka bir cihaz için rapor göndereceğim":                                        {"I want to report another device that isn't listed", "Ich möchte ein anderes, nicht aufgeführtes Gerät melden", "Quiero informar de otro dispositivo que no está en la lista", "Je veux signaler un autre appareil non listé", "Хочу сообщить о другом устройстве, которого нет в списке", "Quero relatar outro dispositivo que não está na lista"},
	"Discord sunucusuna yapıştırıp cihazınızın marka ve modelini yazın.":                             {"Paste it into the Discord server and write your device's brand and model.", "Fügen Sie ihn auf dem Discord-Server ein und nennen Sie Marke und Modell.", "Péguelo en el servidor de Discord y escriba la marca y el modelo.", "Collez-le sur le serveur Discord et indiquez la marque et le modèle.", "Вставьте его на сервере Discord и укажите марку и модель.", "Cole no servidor do Discord e escreva a marca e o modelo."},
	"Rapor panoya kopyalandı. Discord'a yapıştırabilirsiniz (Ctrl+V).":                               {"Report copied. Paste it into Discord (Ctrl+V).", "Bericht kopiert. Fügen Sie ihn in Discord ein (Strg+V).", "Informe copiado. Péguelo en Discord (Ctrl+V).", "Rapport copié. Collez-le dans Discord (Ctrl+V).", "Отчёт скопирован. Вставьте его в Discord (Ctrl+V).", "Relatório copiado. Cole no Discord (Ctrl+V)."},
	"Ayrıntılı tanılama dosyasını aç\nİstenirse Discord'a eklemek için tanilama.txt dosyası açılır.": {"Open the detailed diagnostic file\nOpens tanilama.txt to attach on Discord if asked.", "Ausführliche Diagnosedatei öffnen\nÖffnet tanilama.txt zum Anhängen in Discord, falls gewünscht.", "Abrir el archivo de diagnóstico\nAbre tanilama.txt para adjuntarlo en Discord si se pide.", "Ouvrir le fichier de diagnostic\nOuvre tanilama.txt à joindre sur Discord si demandé.", "Открыть файл диагностики\nОткрывает tanilama.txt, чтобы приложить в Discord по запросу.", "Abrir o arquivo de diagnóstico\nAbre tanilama.txt para anexar no Discord se pedido."},
	"Kol kendini Xbox 360 kolu olarak tanıtıyor ve pil seviyesini Windows'a bildirmiyor.":            {"The pad presents itself as an Xbox 360 controller and doesn't report its battery to Windows.", "Das Gamepad gibt sich als Xbox-360-Controller aus und meldet den Akkustand nicht an Windows.", "El mando se presenta como mando de Xbox 360 y no informa la batería a Windows.", "La manette se présente comme une manette Xbox 360 et ne signale pas sa batterie à Windows.", "Геймпад выдаёт себя за контроллер Xbox 360 и не сообщает заряд Windows.", "O controle se apresenta como Xbox 360 e não informa a bateria ao Windows."},

	// colors and effects
	"Renk ve efekt": {"Color and effect", "Farbe und Effekt", "Color y efecto", "Couleur et effet", "Цвет и эффект", "Cor e efeito"},
	"Varsayılan":    {"Default", "Standard", "Predeterminado", "Par défaut", "По умолчанию", "Padrão"},
	"Pil seviyesine göre (yeşil / sarı / kırmızı)": {"By battery level (green / yellow / red)", "Nach Akkustand (grün / gelb / rot)", "Según el nivel (verde / amarillo / rojo)", "Selon le niveau (vert / jaune / rouge)", "По уровню заряда (зелёный / жёлтый / красный)", "Pelo nível (verde / amarelo / vermelho)"},
	"RGB renk döngüsü":                             {"RGB color cycle", "RGB-Farbwechsel", "Ciclo de color RGB", "Cycle de couleurs RGB", "RGB-переливание", "Ciclo de cores RGB"},
	"Turuncu":                                      {"Orange", "Orange", "Naranja", "Orange", "Оранжевый", "Laranja"},
	"Kırmızı":                                      {"Red", "Rot", "Rojo", "Rouge", "Красный", "Vermelho"},
	"Yeşil":                                        {"Green", "Grün", "Verde", "Vert", "Зелёный", "Verde"},
	"Mavi":                                         {"Blue", "Blau", "Azul", "Bleu", "Синий", "Azul"},
	"Mor":                                          {"Purple", "Lila", "Morado", "Violet", "Фиолетовый", "Roxo"},
	"Pembe":                                        {"Pink", "Rosa", "Rosa", "Rose", "Розовый", "Rosa"},
	"Sarı":                                         {"Yellow", "Gelb", "Amarillo", "Jaune", "Жёлтый", "Amarelo"},
	"Camgöbeği":                                    {"Cyan", "Cyan", "Cian", "Cyan", "Бирюзовый", "Ciano"},
	"Efekt yok":                                    {"No effect", "Kein Effekt", "Sin efecto", "Aucun effet", "Без эффекта", "Sem efeito"},
	"Nefes (yavaşça yanıp söner)":                  {"Breathing (slow fade)", "Atmen (langsames Pulsieren)", "Respiración (atenuado lento)", "Respiration (fondu lent)", "Дыхание (плавное мерцание)", "Respiração (pulsar lento)"},
	"Yanıp sönme":                                  {"Blinking", "Blinken", "Parpadeo", "Clignotement", "Мигание", "Piscar"},
	"Efekt yalnızca pil düşükken":                  {"Effect only when the battery is low", "Effekt nur bei schwachem Akku", "Efecto solo con batería baja", "Effet seulement si la batterie est faible", "Эффект только при низком заряде", "Efeito só com bateria fraca"},
	"(Gizli simgelerde renkler görünmez)":          {"(Colors don't show in hidden icons mode)", "(Farben erscheinen nicht bei ausgeblendeten Symbolen)", "(Los colores no se ven en iconos ocultos)", "(Les couleurs ne s'affichent pas dans les icônes cachées)", "(В скрытых значках цвета не видны)", "(As cores não aparecem nos ícones ocultos)"},

	// start
	"ZETX BATTERY zaten çalışıyor. Sistem tepsisindeki (saatin yanındaki) pil simgesine sağ tıklayın.": {
		"ZETX BATTERY is already running. Right-click the battery icon in the system tray (next to the clock).",
		"ZETX BATTERY läuft bereits. Klicken Sie mit der rechten Maustaste auf das Batteriesymbol im Infobereich (neben der Uhr).",
		"ZETX BATTERY ya se está ejecutando. Haga clic derecho en el icono de batería de la bandeja del sistema (junto al reloj).",
		"ZETX BATTERY est déjà en cours d'exécution. Faites un clic droit sur l'icône de batterie dans la zone de notification (à côté de l'horloge).",
		"ZETX BATTERY уже запущен. Щёлкните правой кнопкой по значку батареи в области уведомлений (рядом с часами).",
		"O ZETX BATTERY já está em execução. Clique com o botão direito no ícone de bateria na bandeja do sistema (ao lado do relógio)."},
	"ZETX BATTERY çalışıyor": {"ZETX BATTERY is running", "ZETX BATTERY läuft", "ZETX BATTERY está en marcha", "ZETX BATTERY est lancé", "ZETX BATTERY запущен", "ZETX BATTERY está em execução"},
	"Pil yüzdeleri görev çubuğunda, saatin solunda görünür. Ayarlar için tepsideki pil simgesine sağ tıklayın.": {
		"Battery levels appear on the taskbar, left of the clock. Right-click the tray battery icon for settings.",
		"Die Akkustände erscheinen in der Taskleiste links neben der Uhr. Rechtsklick auf das Batteriesymbol öffnet die Einstellungen.",
		"Los porcentajes de batería aparecen en la barra de tareas, a la izquierda del reloj. Haga clic derecho en el icono de batería para los ajustes.",
		"Les niveaux de batterie s'affichent dans la barre des tâches, à gauche de l'horloge. Clic droit sur l'icône de batterie pour les réglages.",
		"Заряд отображается на панели задач слева от часов. Для настроек щёлкните правой кнопкой по значку батареи.",
		"As porcentagens de bateria aparecem na barra de tarefas, à esquerda do relógio. Clique com o botão direito no ícone de bateria para as configurações."},

	// alerts
	"Düşük pil: %s": {"Low battery: %s", "Akku schwach: %s", "Batería baja: %s", "Batterie faible : %s", "Низкий заряд: %s", "Bateria fraca: %s"},
	"deneme":        {"test", "Test", "prueba", "test", "проверка", "teste"},
	"%s şarjı %%%d seviyesine düştü. Lütfen şarja takın.": {
		"%s battery dropped to %d%%. Please plug it in to charge.",
		"%s-Akku ist auf %d%% gesunken. Bitte zum Laden anschließen.",
		"La batería de %s bajó al %d%%. Póngalo a cargar.",
		"La batterie de %s est descendue à %d%%. Veuillez la mettre en charge.",
		"Заряд (%s) упал до %d%%. Подключите зарядку.",
		"A bateria de %s caiu para %d%%. Coloque para carregar."},
	"%s pili yüzde %d. Lütfen şarja takın.": {
		"%s battery is at %d percent. Please plug it in.",
		"%s-Akku bei %d Prozent. Bitte aufladen.",
		"Batería de %s al %d por ciento. Póngalo a cargar.",
		"Batterie de %s à %d pour cent. Veuillez la recharger.",
		"%s: заряд %d процентов. Подключите зарядку.",
		"Bateria de %s em %d por cento. Coloque para carregar."},
	"Pil kritik seviyede!": {"Battery critically low!", "Akku kritisch!", "¡Batería en nivel crítico!", "Batterie critique !", "Критический заряд!", "Bateria em nível crítico!"},
	"%s şarjı %%%d. Cihaz birazdan kapanabilir.": {
		"%s battery at %d%%. The device may turn off soon.",
		"%s-Akku bei %d%%. Das Gerät schaltet sich bald ab.",
		"Batería de %s al %d%%. El dispositivo puede apagarse pronto.",
		"Batterie de %s à %d%%. L'appareil peut bientôt s'éteindre.",
		"%s: заряд %d%%. Устройство скоро может выключиться.",
		"Bateria de %s em %d%%. O dispositivo pode desligar em breve."},
	"Dikkat! %s pili yüzde %d, birazdan kapanabilir.": {
		"Warning! %s battery at %d percent, it may turn off soon.",
		"Achtung! %s-Akku bei %d Prozent, schaltet sich bald ab.",
		"¡Atención! Batería de %s al %d por ciento, puede apagarse pronto.",
		"Attention ! Batterie de %s à %d pour cent, peut bientôt s'éteindre.",
		"Внимание! %s: заряд %d процентов, скоро может выключиться.",
		"Atenção! Bateria de %s em %d por cento, pode desligar em breve."},
	"Şarj tamamlandı": {"Fully charged", "Vollständig geladen", "Carga completa", "Charge terminée", "Зарядка завершена", "Carga completa"},
	"%s tam dolu (%%100). Şarjdan çıkarabilirsiniz.": {
		"%s is fully charged (100%%). You can unplug it.",
		"%s ist voll geladen (100%%). Sie können das Ladekabel abziehen.",
		"%s está completamente cargado (100%%). Puede desconectarlo.",
		"%s est complètement chargé (100%%). Vous pouvez le débrancher.",
		"%s полностью заряжен (100%%). Можно отключить зарядку.",
		"%s está totalmente carregado (100%%). Pode desconectar."},
	"%s şarjı doldu.": {"%s is fully charged.", "%s ist voll geladen.", "%s está cargado.", "%s est chargé.", "%s заряжен.", "%s está carregado."},

	// tray tooltip and menu
	"Kablosuz cihaz bulunamadı": {"No wireless device found", "Kein drahtloses Gerät gefunden", "No se encontró ningún dispositivo inalámbrico", "Aucun appareil sans fil trouvé", "Беспроводные устройства не найдены", "Nenhum dispositivo sem fio encontrado"},
	"Cihazlar taranıyor…":       {"Scanning devices…", "Geräte werden gesucht…", "Buscando dispositivos…", "Recherche des appareils…", "Поиск устройств…", "Procurando dispositivos…"},
	"pil bilgisi yok":           {"no battery info", "keine Akkuinfo", "sin datos de batería", "pas d'info batterie", "нет данных о заряде", "sem dados de bateria"},
	"uykuda":                    {"asleep", "Ruhezustand", "en reposo", "en veille", "спит", "em repouso"},
	"şarj oluyor":               {"charging", "lädt", "cargando", "en charge", "заряжается", "carregando"},
	"★ Yeni sürüm var: v%s — yenilikler ve indir": {
		"★ New version available: v%s — what's new and download",
		"★ Neue Version verfügbar: v%s — Neuerungen und Download",
		"★ Nueva versión disponible: v%s — novedades y descarga",
		"★ Nouvelle version disponible : v%s — nouveautés et téléchargement",
		"★ Доступна новая версия: v%s — что нового и загрузка",
		"★ Nova versão disponível: v%s — novidades e download"},
	"Görev çubuğunda (saatin solunda)":           {"On the taskbar (left of the clock)", "In der Taskleiste (links neben der Uhr)", "En la barra de tareas (a la izquierda del reloj)", "Dans la barre des tâches (à gauche de l'horloge)", "На панели задач (слева от часов)", "Na barra de tarefas (à esquerda do relógio)"},
	"Gizli simgelerde (^ menüsünde)":             {"In hidden icons (^ menu)", "Bei ausgeblendeten Symbolen (^-Menü)", "En iconos ocultos (menú ^)", "Dans les icônes cachées (menu ^)", "В скрытых значках (меню ^)", "Nos ícones ocultos (menu ^)"},
	"Masaüstünde serbest (sürükleyerek taşınır)": {"Free on the desktop (drag to move)", "Frei auf dem Desktop (zum Verschieben ziehen)", "Libre en el escritorio (arrastre para mover)", "Libre sur le bureau (glisser pour déplacer)", "Свободно на рабочем столе (перетаскивается)", "Livre na área de trabalho (arraste para mover)"},
	"Masaüstünde koyu arka plan":                 {"Dark background on the desktop", "Dunkler Hintergrund auf dem Desktop", "Fondo oscuro en el escritorio", "Fond sombre sur le bureau", "Тёмный фон на рабочем столе", "Fundo escuro na área de trabalho"},
	"Nerede görünsün":                            {"Where to show", "Anzeigeort", "Dónde mostrar", "Où afficher", "Где показывать", "Onde mostrar"},
	"normal":                                     {"normal", "normal", "normal", "normal", "обычный", "normal"},
	"Boyut":                                      {"Size", "Größe", "Tamaño", "Taille", "Размер", "Tamanho"},
	"Kapalı":                                     {"Off", "Aus", "Desactivado", "Désactivé", "Выкл.", "Desligado"},
	"%%%d ve altında":                            {"%d%% and below", "%d%% und darunter", "%d%% o menos", "%d%% et moins", "%d%% и ниже", "%d%% ou menos"},
	"Şarj dolunca da haber ver":                  {"Also notify when fully charged", "Auch bei voller Ladung melden", "Avisar también al completar la carga", "Prévenir aussi quand la charge est terminée", "Сообщать и о полной зарядке", "Avisar também quando carregar totalmente"},
	"Ekranın sağ altında kutu göster":            {"Show a box at the bottom right", "Hinweisfenster unten rechts zeigen", "Mostrar un cuadro abajo a la derecha", "Afficher une boîte en bas à droite", "Показывать окно справа внизу", "Mostrar uma caixa no canto inferior direito"},
	"Windows bildirimi de gönder (gizli simgelerdeyken)": {"Also send a Windows notification (in hidden icons mode)", "Auch Windows-Benachrichtigung senden (bei ausgeblendeten Symbolen)", "Enviar también notificación de Windows (en iconos ocultos)", "Envoyer aussi une notification Windows (icônes cachées)", "Также отправлять уведомление Windows (в скрытых значках)", "Enviar também notificação do Windows (nos ícones ocultos)"},
	"Düşük pil uyarısı":                                  {"Low battery alert", "Warnung bei schwachem Akku", "Aviso de batería baja", "Alerte batterie faible", "Предупреждение о низком заряде", "Aviso de bateria fraca"},
	"Uyarı sesi":                                         {"Alert sound", "Warnton", "Sonido de aviso", "Son d'alerte", "Звук предупреждения", "Som de aviso"},
	"Sesli okuma":                                        {"Read aloud", "Vorlesen", "Lectura en voz alta", "Lecture vocale", "Озвучивание", "Leitura em voz alta"},
	"Windows açılınca başlasın":                          {"Start with Windows", "Mit Windows starten", "Iniciar con Windows", "Démarrer avec Windows", "Запускать вместе с Windows", "Iniciar com o Windows"},
	"Gösterilen cihazlar":                                {"Shown devices", "Angezeigte Geräte", "Dispositivos mostrados", "Appareils affichés", "Показываемые устройства", "Dispositivos exibidos"},
	"Yanında saat ve tarih":                              {"Clock and date next to it", "Uhrzeit und Datum daneben", "Hora y fecha al lado", "Heure et date à côté", "Часы и дата рядом", "Hora e data ao lado"},
	"G435 pilini oku (okurken ses ~0,5 sn kesilir)":      {"Read G435 battery (sound drops ~0.5 s while reading)", "G435-Akku lesen (Ton setzt dabei ~0,5 s aus)", "Leer batería del G435 (el sonido se corta ~0,5 s)", "Lire la batterie du G435 (le son coupe ~0,5 s)", "Читать заряд G435 (звук прерывается на ~0,5 с)", "Ler bateria do G435 (o som corta ~0,5 s)"},
	"Uyarıyı dene":                                       {"Test the alert", "Warnung testen", "Probar el aviso", "Tester l'alerte", "Проверить предупреждение", "Testar o aviso"},
	"Şimdi yenile":                                       {"Refresh now", "Jetzt aktualisieren", "Actualizar ahora", "Actualiser maintenant", "Обновить сейчас", "Atualizar agora"},
	"Tanılama raporunu aç":                               {"Open diagnostic log", "Diagnoseprotokoll öffnen", "Abrir registro de diagnóstico", "Ouvrir le journal de diagnostic", "Открыть журнал диагностики", "Abrir registro de diagnóstico"},
	"Çalışmayan cihazı bildir...":                        {"Report a device that doesn't work...", "Nicht funktionierendes Gerät melden...", "Informar de un dispositivo que no funciona...", "Signaler un appareil qui ne fonctionne pas...", "Сообщить о неработающем устройстве...", "Relatar dispositivo que não funciona..."},
	"Desteklenmeyen cihazlar":                            {"Unsupported devices", "Nicht unterstützte Geräte", "Dispositivos no compatibles", "Appareils non pris en charge", "Неподдерживаемые устройства", "Dispositivos não suportados"},
	"Şimdi denetle":                                      {"Check now", "Jetzt prüfen", "Comprobar ahora", "Vérifier maintenant", "Проверить сейчас", "Verificar agora"},
	"Yeni sürüm çıkınca bildir":                          {"Notify about new versions", "Über neue Versionen informieren", "Avisar de nuevas versiones", "Prévenir des nouvelles versions", "Сообщать о новых версиях", "Avisar sobre novas versões"},
	"Bu sürümdeki yenilikler":                            {"What's new in this version", "Neuerungen dieser Version", "Novedades de esta versión", "Nouveautés de cette version", "Что нового в этой версии", "Novidades desta versão"},
	"Güncelleme (v%s)":                                   {"Update (v%s)", "Update (v%s)", "Actualización (v%s)", "Mise à jour (v%s)", "Обновление (v%s)", "Atualização (v%s)"},
	"Hakkında (v%s)":                                     {"About (v%s)", "Über (v%s)", "Acerca de (v%s)", "À propos (v%s)", "О программе (v%s)", "Sobre (v%s)"},
	"Diğer":                                              {"More", "Weitere", "Más", "Plus", "Ещё", "Mais"},
	"Kapat":                                              {"Exit", "Beenden", "Salir", "Quitter", "Выход", "Sair"},
	"Otomatik (Windows dili)":                            {"Automatic (Windows language)", "Automatisch (Windows-Sprache)", "Automático (idioma de Windows)", "Automatique (langue de Windows)", "Автоматически (язык Windows)", "Automático (idioma do Windows)"},

	// about
	"Hakkında": {"About", "Über", "Acerca de", "À propos", "О программе", "Sobre"},
	"Kablosuz kulaklık, mouse ve klavye pil göstergesi.": {
		"Battery indicator for wireless headsets, mice and keyboards.",
		"Akkuanzeige für drahtlose Headsets, Mäuse und Tastaturen.",
		"Indicador de batería para auriculares, ratones y teclados inalámbricos.",
		"Indicateur de batterie pour casques, souris et claviers sans fil.",
		"Индикатор заряда беспроводных гарнитур, мышей и клавиатур.",
		"Indicador de bateria para headsets, mouses e teclados sem fio."},
	"Sahibi":  {"Owner", "Inhaber", "Propietario", "Propriétaire", "Владелец", "Proprietário"},
	"E-posta": {"E-mail", "E-Mail", "Correo", "E-mail", "Эл. почта", "E-mail"},
	"e-posta": {"e-mail", "E-Mail", "correo", "e-mail", "эл. почта", "e-mail"},
	"Desteklenenler (2.4 GHz alıcı / kablo)": {"Supported (2.4 GHz receiver / cable)", "Unterstützt (2,4-GHz-Empfänger / Kabel)", "Compatibles (receptor 2,4 GHz / cable)", "Pris en charge (récepteur 2,4 GHz / câble)", "Поддерживаются (приёмник 2,4 ГГц / кабель)", "Suportados (receptor 2,4 GHz / cabo)"},
	"ve aynı yongaları kullanan diğer markalar; tüm markaların Bluetooth / Bluetooth LE cihazları ve standart HID pil raporu gönderen alıcılar.": {
		"and other brands using the same chips; Bluetooth / Bluetooth LE devices of all brands and receivers that send the standard HID battery report.",
		"und andere Marken mit denselben Chips; Bluetooth-/Bluetooth-LE-Geräte aller Marken und Empfänger mit dem Standard-HID-Akkubericht.",
		"y otras marcas con los mismos chips; dispositivos Bluetooth / Bluetooth LE de todas las marcas y receptores que envían el informe de batería HID estándar.",
		"et les autres marques utilisant les mêmes puces ; appareils Bluetooth / Bluetooth LE de toutes marques et récepteurs envoyant le rapport de batterie HID standard.",
		"и другие бренды на тех же чипах; Bluetooth / Bluetooth LE устройства всех брендов и приёмники со стандартным HID-отчётом о заряде.",
		"e outras marcas que usam os mesmos chips; dispositivos Bluetooth / Bluetooth LE de todas as marcas e receptores que enviam o relatório de bateria HID padrão."},
	"ÇALIŞMAYAN CİHAZ BİLDİR": {"REPORT A DEVICE THAT DOESN'T WORK", "NICHT FUNKTIONIERENDES GERÄT MELDEN", "INFORMAR DE UN DISPOSITIVO QUE NO FUNCIONA", "SIGNALER UN APPAREIL QUI NE FONCTIONNE PAS", "СООБЩИТЬ О НЕРАБОТАЮЩЕМ УСТРОЙСТВЕ", "RELATAR DISPOSITIVO QUE NÃO FUNCIONA"},
	"Mouse, klavye veya kulaklığınız görünmüyorsa ya da yüzdesi yanlışsa bize bildirin, desteğini ekleyelim:": {
		"If your mouse, keyboard or headset doesn't show up or its percentage is wrong, tell us and we'll add support:",
		"Wenn Ihre Maus, Tastatur oder Ihr Headset nicht erscheint oder der Wert falsch ist, melden Sie es uns und wir fügen Unterstützung hinzu:",
		"Si su ratón, teclado o auriculares no aparecen o el porcentaje es incorrecto, avísenos y añadiremos soporte:",
		"Si votre souris, clavier ou casque n'apparaît pas ou si le pourcentage est faux, dites-le-nous et nous ajouterons la prise en charge :",
		"Если ваша мышь, клавиатура или гарнитура не отображается или процент неверный, сообщите нам, и мы добавим поддержку:",
		"Se o seu mouse, teclado ou headset não aparece ou a porcentagem está errada, avise-nos e adicionaremos suporte:"},
	"Çalışmayan cihazı bildir":             {"Report a device", "Gerät melden", "Informar de un dispositivo", "Signaler un appareil", "Сообщить об устройстве", "Relatar dispositivo"},
	"rapor hazır gelir":                    {"the report is prepared for you", "der Bericht wird vorbereitet", "el informe se prepara solo", "le rapport est préparé", "отчёт готовится автоматически", "o relatório já vem pronto"},
	"Discord sunucusu":                     {"Discord server", "Discord-Server", "servidor de Discord", "serveur Discord", "сервер Discord", "servidor do Discord"},
	"veya":                                 {"or", "oder", "o", "ou", "или", "ou"},
	"Desteklenmeyen cihazlar ve nedenleri": {"Unsupported devices and why", "Nicht unterstützte Geräte und Gründe", "Dispositivos no compatibles y motivos", "Appareils non pris en charge et raisons", "Неподдерживаемые устройства и причины", "Dispositivos não suportados e motivos"},

	// update
	"Güncelleme denetlenemedi. İnternet bağlantınızı kontrol edip tekrar deneyin.": {
		"Could not check for updates. Check your internet connection and try again.",
		"Update-Prüfung fehlgeschlagen. Prüfen Sie Ihre Internetverbindung und versuchen Sie es erneut.",
		"No se pudo comprobar la actualización. Revise su conexión a Internet e inténtelo de nuevo.",
		"Impossible de vérifier les mises à jour. Vérifiez votre connexion Internet et réessayez.",
		"Не удалось проверить обновления. Проверьте подключение к интернету и повторите попытку.",
		"Não foi possível verificar atualizações. Verifique sua conexão com a internet e tente novamente."},
	"%s güncel (v%s).":                                {"%s is up to date (v%s).", "%s ist aktuell (v%s).", "%s está actualizado (v%s).", "%s est à jour (v%s).", "%s обновлён (v%s).", "%s está atualizado (v%s)."},
	"Tıklayın: yenilikleri görün ve indirin.":         {"Click: see what's new and download.", "Klicken: Neuerungen ansehen und herunterladen.", "Haga clic: vea las novedades y descargue.", "Cliquez : voir les nouveautés et télécharger.", "Нажмите: что нового и загрузка.", "Clique: veja as novidades e baixe."},
	"Tıklayın: tüm yenilikler ve indirme bağlantısı.": {"Click: all changes and the download link.", "Klicken: alle Neuerungen und Download-Link.", "Haga clic: todas las novedades y el enlace de descarga.", "Cliquez : toutes les nouveautés et le lien de téléchargement.", "Нажмите: все изменения и ссылка на загрузку.", "Clique: todas as novidades e o link de download."},
	"Yeni sürüm: %s v%s":                              {"New version: %s v%s", "Neue Version: %s v%s", "Nueva versión: %s v%s", "Nouvelle version : %s v%s", "Новая версия: %s v%s", "Nova versão: %s v%s"},
	"%s için yeni sürüm yayınlandı.":                  {"A new version of %s is out.", "Eine neue Version von %s ist erschienen.", "Hay una nueva versión de %s.", "Une nouvelle version de %s est disponible.", "Вышла новая версия %s.", "Saiu uma nova versão do %s."},
	"%s v%s kuruldu":                                  {"%s v%s installed", "%s v%s installiert", "%s v%s instalado", "%s v%s installé", "%s v%s установлен", "%s v%s instalado"},
	"Tıklayın: tüm yenilikler.":                       {"Click: all changes.", "Klicken: alle Neuerungen.", "Haga clic: todas las novedades.", "Cliquez : toutes les nouveautés.", "Нажмите: все изменения.", "Clique: todas as novidades."},
	"%s güncellendi.":                                 {"%s has been updated.", "%s wurde aktualisiert.", "%s se ha actualizado.", "%s a été mis à jour.", "%s обновлён.", "%s foi atualizado."},
	"Yenilikler":                                      {"What's new", "Neuerungen", "Novedades", "Nouveautés", "Что нового", "Novidades"},
	"%s v%s yenilikleri":                              {"What's new in %s v%s", "Neuerungen in %s v%s", "Novedades de %s v%s", "Nouveautés de %s v%s", "Что нового в %s v%s", "Novidades do %s v%s"},
	"Yenilikler sürüm sayfasında.":                    {"See the release page for changes.", "Neuerungen stehen auf der Versionsseite.", "Las novedades están en la página de la versión.", "Les nouveautés sont sur la page de la version.", "Изменения — на странице версии.", "As novidades estão na página da versão."},
	"Yenilikler:":                                     {"What's new:", "Neuerungen:", "Novedades:", "Nouveautés :", "Что нового:", "Novidades:"},
	"Kullandığınız sürüm: v%s\nYeni sürüm: v%s":       {"Your version: v%s\nNew version: v%s", "Ihre Version: v%s\nNeue Version: v%s", "Su versión: v%s\nNueva versión: v%s", "Votre version : v%s\nNouvelle version : v%s", "Ваша версия: v%s\nНовая версия: v%s", "Sua versão: v%s\nNova versão: v%s"},
	"Kurulum dosyasını indirip çalıştırın; ayarlarınız korunur.": {"Download and run the setup file; your settings are kept.", "Laden Sie das Setup herunter und starten Sie es; Ihre Einstellungen bleiben erhalten.", "Descargue y ejecute el instalador; sus ajustes se conservan.", "Téléchargez et lancez l'installateur ; vos réglages sont conservés.", "Скачайте и запустите установщик; настройки сохранятся.", "Baixe e execute o instalador; suas configurações são mantidas."},
	"Güncelleme":     {"Update", "Update", "Actualización", "Mise à jour", "Обновление", "Atualização"},
	"%s v%s yayında": {"%s v%s is available", "%s v%s ist verfügbar", "%s v%s está disponible", "%s v%s est disponible", "Доступна %s v%s", "%s v%s está disponível"},
	"Şimdi indir\nKurulum dosyası (ZETX_BATTERY_Kurulum.exe) tarayıcıda indirilir.": {
		"Download now\nThe setup file (ZETX_BATTERY_Kurulum.exe) is downloaded in your browser.",
		"Jetzt herunterladen\nDie Setup-Datei (ZETX_BATTERY_Kurulum.exe) wird im Browser heruntergeladen.",
		"Descargar ahora\nEl instalador (ZETX_BATTERY_Kurulum.exe) se descarga en el navegador.",
		"Télécharger maintenant\nL'installateur (ZETX_BATTERY_Kurulum.exe) est téléchargé dans le navigateur.",
		"Скачать сейчас\nУстановщик (ZETX_BATTERY_Kurulum.exe) скачается в браузере.",
		"Baixar agora\nO instalador (ZETX_BATTERY_Kurulum.exe) é baixado no navegador."},
	"Sürüm sayfasını aç\nGitHub'da yenilikleri ve dosyaları görün.": {
		"Open the release page\nSee the changes and files on GitHub.",
		"Versionsseite öffnen\nNeuerungen und Dateien auf GitHub ansehen.",
		"Abrir la página de la versión\nVea las novedades y archivos en GitHub.",
		"Ouvrir la page de la version\nVoir les nouveautés et fichiers sur GitHub.",
		"Открыть страницу версии\nИзменения и файлы на GitHub.",
		"Abrir a página da versão\nVeja as novidades e arquivos no GitHub."},
	"Daha sonra": {"Later", "Später", "Más tarde", "Plus tard", "Позже", "Mais tarde"},

	// report
	"%s v%s - çalışmayan cihaz bildirimi":                                {"%s v%s - device report", "%s v%s - Gerätemeldung", "%s v%s - informe de dispositivo", "%s v%s - signalement d'appareil", "%s v%s - отчёт об устройстве", "%s v%s - relatório de dispositivo"},
	"Windows %d.%d (derleme %d), %s":                                     {"Windows %d.%d (build %d), %s", "Windows %d.%d (Build %d), %s", "Windows %d.%d (compilación %d), %s", "Windows %d.%d (build %d), %s", "Windows %d.%d (сборка %d), %s", "Windows %d.%d (compilação %d), %s"},
	"Çalışmayan cihaz(lar)ın marka ve modeli: [BURAYA YAZIN]":            {"Brand and model of the device(s) that don't work: [WRITE HERE]", "Marke und Modell der Geräte: [HIER EINTRAGEN]", "Marca y modelo del dispositivo: [ESCRIBA AQUÍ]", "Marque et modèle de l'appareil : [ÉCRIVEZ ICI]", "Марка и модель устройства: [НАПИШИТЕ ЗДЕСЬ]", "Marca e modelo do dispositivo: [ESCREVA AQUI]"},
	"Bağlantı şekli (2.4 GHz alıcı / Bluetooth / kablo): [BURAYA YAZIN]": {"Connection (2.4 GHz receiver / Bluetooth / cable): [WRITE HERE]", "Verbindung (2,4-GHz-Empfänger / Bluetooth / Kabel): [HIER EINTRAGEN]", "Conexión (receptor 2,4 GHz / Bluetooth / cable): [ESCRIBA AQUÍ]", "Connexion (récepteur 2,4 GHz / Bluetooth / câble) : [ÉCRIVEZ ICI]", "Подключение (приёмник 2,4 ГГц / Bluetooth / кабель): [НАПИШИТЕ ЗДЕСЬ]", "Conexão (receptor 2,4 GHz / Bluetooth / cabo): [ESCREVA AQUI]"},
	"Programın gördüğü cihazlar:":                                        {"Devices the program sees:", "Vom Programm erkannte Geräte:", "Dispositivos que ve el programa:", "Appareils détectés par le programme :", "Устройства, которые видит программа:", "Dispositivos que o programa vê:"},
	"(hiç cihaz bulunamadı)":                                             {"(no devices found)", "(keine Geräte gefunden)", "(no se encontraron dispositivos)", "(aucun appareil trouvé)", "(устройства не найдены)", "(nenhum dispositivo encontrado)"},
	"Tanınmayan kablosuz alıcılar (VID:PID):":                            {"Unrecognized wireless receivers (VID:PID):", "Nicht erkannte Funkempfänger (VID:PID):", "Receptores inalámbricos no reconocidos (VID:PID):", "Récepteurs sans fil non reconnus (VID:PID) :", "Нераспознанные беспроводные приёмники (VID:PID):", "Receptores sem fio não reconhecidos (VID:PID):"},
	"(yok)": {"(none)", "(keine)", "(ninguno)", "(aucun)", "(нет)", "(nenhum)"},
	"... ve %d tane daha (tanilama.txt dosyasında)":                                     {"... and %d more (in tanilama.txt)", "... und %d weitere (in tanilama.txt)", "... y %d más (en tanilama.txt)", "... et %d de plus (dans tanilama.txt)", "... и ещё %d (в tanilama.txt)", "... e mais %d (em tanilama.txt)"},
	"Diğer USB cihazları (VID:PID):":                                                    {"Other USB devices (VID:PID):", "Andere USB-Geräte (VID:PID):", "Otros dispositivos USB (VID:PID):", "Autres appareils USB (VID:PID) :", "Другие USB-устройства (VID:PID):", "Outros dispositivos USB (VID:PID):"},
	"Windows'un bildiği Bluetooth cihazları:":                                           {"Bluetooth devices known to Windows:", "Windows bekannte Bluetooth-Geräte:", "Dispositivos Bluetooth conocidos por Windows:", "Appareils Bluetooth connus de Windows :", "Bluetooth-устройства, известные Windows:", "Dispositivos Bluetooth conhecidos pelo Windows:"},
	"(Daha ayrıntılı bilgi için tanilama.txt dosyasını bu e-postaya ekleyebilirsiniz.)": {"(For more detail you can attach the tanilama.txt file to this e-mail.)", "(Für mehr Details können Sie die Datei tanilama.txt anhängen.)", "(Para más detalle puede adjuntar el archivo tanilama.txt a este correo.)", "(Pour plus de détails, joignez le fichier tanilama.txt à cet e-mail.)", "(Для подробностей можно приложить файл tanilama.txt к письму.)", "(Para mais detalhes, anexe o arquivo tanilama.txt a este e-mail.)"},
	"Çalışmayan cihaz":                                                                  {"Device report", "Gerätemeldung", "Informe de dispositivo", "Signalement d'appareil", "Отчёт об устройстве", "Relatório de dispositivo"},
	"Rapor panoya kopyalandı.":                                                          {"Report copied to the clipboard.", "Bericht in die Zwischenablage kopiert.", "Informe copiado al portapapeles.", "Rapport copié dans le presse-papiers.", "Отчёт скопирован в буфер обмена.", "Relatório copiado para a área de transferência."},
	"Discord sunucusuna veya e-postaya yapıştırıp cihazınızın marka ve modelini yazın.": {"Paste it into the Discord server or an e-mail and write your device's brand and model.", "Fügen Sie ihn auf dem Discord-Server oder in eine E-Mail ein und nennen Sie Marke und Modell.", "Péguelo en el servidor de Discord o en un correo y escriba la marca y el modelo.", "Collez-le sur le serveur Discord ou dans un e-mail et indiquez la marque et le modèle.", "Вставьте его на сервере Discord или в письмо и укажите марку и модель.", "Cole no servidor do Discord ou em um e-mail e escreva a marca e o modelo."},
	"Cihazınız görünmüyor ya da yüzdesi yanlış mı?":                                     {"Device not showing up or percentage wrong?", "Gerät nicht sichtbar oder Wert falsch?", "¿Su dispositivo no aparece o el porcentaje es incorrecto?", "Votre appareil n'apparaît pas ou le pourcentage est faux ?", "Устройство не видно или процент неверный?", "Seu dispositivo não aparece ou a porcentagem está errada?"},
	"Cihazın marka ve modelini, programın hazırladığı kısa raporla birlikte bize gönderin; desteğini ekleyelim.":      {"Send us the brand and model together with the short report the program prepares, and we'll add support.", "Senden Sie uns Marke und Modell zusammen mit dem kurzen Bericht des Programms, dann fügen wir Unterstützung hinzu.", "Envíenos la marca y el modelo junto con el breve informe que prepara el programa y añadiremos soporte.", "Envoyez-nous la marque et le modèle avec le court rapport préparé par le programme, et nous ajouterons la prise en charge.", "Отправьте нам марку и модель вместе с кратким отчётом программы, и мы добавим поддержку.", "Envie a marca e o modelo junto com o relatório curto que o programa prepara, e adicionaremos suporte."},
	"Rapor yalnızca Windows sürümünü ve kablosuz alıcıların model kodlarını (VID:PID) içerir, kişisel bilgi içermez.": {"The report only contains the Windows version and the model codes (VID:PID) of wireless receivers, no personal data.", "Der Bericht enthält nur die Windows-Version und die Modellcodes (VID:PID) der Empfänger, keine persönlichen Daten.", "El informe solo contiene la versión de Windows y los códigos de modelo (VID:PID) de los receptores, sin datos personales.", "Le rapport contient seulement la version de Windows et les codes modèle (VID:PID) des récepteurs, aucune donnée personnelle.", "Отчёт содержит только версию Windows и коды моделей приёмников (VID:PID), без личных данных.", "O relatório contém apenas a versão do Windows e os códigos de modelo (VID:PID) dos receptores, sem dados pessoais."},
	"Discord'dan bildir\nRapor panoya kopyalanır ve ZETX Discord sunucusu açılır. Mesaj kutusuna yapıştırıp (Ctrl+V) cihaz modelinizi yazın.": {
		"Report on Discord\nThe report is copied and the ZETX Discord server opens. Paste it (Ctrl+V) and write your device model.",
		"Auf Discord melden\nDer Bericht wird kopiert und der ZETX-Discord-Server geöffnet. Einfügen (Strg+V) und Gerätemodell angeben.",
		"Informar en Discord\nSe copia el informe y se abre el servidor de Discord de ZETX. Péguelo (Ctrl+V) y escriba el modelo.",
		"Signaler sur Discord\nLe rapport est copié et le serveur Discord ZETX s'ouvre. Collez-le (Ctrl+V) et indiquez le modèle.",
		"Сообщить в Discord\nОтчёт копируется, открывается сервер ZETX в Discord. Вставьте (Ctrl+V) и укажите модель.",
		"Relatar no Discord\nO relatório é copiado e o servidor ZETX no Discord abre. Cole (Ctrl+V) e escreva o modelo."},
	"E-posta ile bildir\n%s adresine rapor hazır bir e-posta açılır. Cihaz modelinizi yazıp gönderin.": {
		"Report by e-mail\nAn e-mail to %s opens with the report. Write your device model and send it.",
		"Per E-Mail melden\nEine E-Mail an %s mit dem Bericht wird geöffnet. Gerätemodell eintragen und senden.",
		"Informar por correo\nSe abre un correo a %s con el informe. Escriba el modelo y envíelo.",
		"Signaler par e-mail\nUn e-mail à %s s'ouvre avec le rapport. Indiquez le modèle et envoyez-le.",
		"Сообщить по почте\nОткроется письмо на %s с отчётом. Укажите модель и отправьте.",
		"Relatar por e-mail\nAbre um e-mail para %s com o relatório. Escreva o modelo e envie."},
	"Raporu panoya kopyala\nİstediğiniz yere kendiniz yapıştırın.":                         {"Copy the report\nPaste it wherever you like.", "Bericht kopieren\nFügen Sie ihn selbst ein, wo Sie möchten.", "Copiar el informe\nPéguelo donde quiera.", "Copier le rapport\nCollez-le où vous voulez.", "Скопировать отчёт\nВставьте его куда угодно.", "Copiar o relatório\nCole onde quiser."},
	"Ayrıntılı tanılama dosyasını aç\nE-postaya eklemek için tanilama.txt dosyası açılır.": {"Open the detailed diagnostic file\nOpens tanilama.txt so you can attach it to an e-mail.", "Ausführliche Diagnosedatei öffnen\nÖffnet tanilama.txt zum Anhängen an eine E-Mail.", "Abrir el archivo de diagnóstico\nAbre tanilama.txt para adjuntarlo a un correo.", "Ouvrir le fichier de diagnostic\nOuvre tanilama.txt pour le joindre à un e-mail.", "Открыть файл диагностики\nОткрывает tanilama.txt, чтобы приложить к письму.", "Abrir o arquivo de diagnóstico\nAbre tanilama.txt para anexar a um e-mail."},
	"Rapor panoya kopyalandı. Discord'a veya e-postaya yapıştırabilirsiniz (Ctrl+V).":      {"Report copied. You can paste it into Discord or an e-mail (Ctrl+V).", "Bericht kopiert. Sie können ihn in Discord oder eine E-Mail einfügen (Strg+V).", "Informe copiado. Puede pegarlo en Discord o en un correo (Ctrl+V).", "Rapport copié. Vous pouvez le coller dans Discord ou un e-mail (Ctrl+V).", "Отчёт скопирован. Вставьте его в Discord или письмо (Ctrl+V).", "Relatório copiado. Cole no Discord ou em um e-mail (Ctrl+V)."},

	// unsupported devices
	"Bu cihazların pilini şimdilik okuyamıyoruz": {"We can't read these devices' batteries yet", "Den Akku dieser Geräte können wir noch nicht lesen", "Aún no podemos leer la batería de estos dispositivos", "Nous ne pouvons pas encore lire la batterie de ces appareils", "Заряд этих устройств пока прочитать нельзя", "Ainda não conseguimos ler a bateria destes dispositivos"},
	"Aşağıdaki cihazlar denendi ama pil bilgisini okumanın güvenilir bir yolu bulunamadı. Yeni bir yöntem bulunursa güncellemeyle eklenir.": {
		"These devices were tried, but no reliable way to read their battery was found. If a method is found, it will be added in an update.",
		"Diese Geräte wurden getestet, aber es wurde kein zuverlässiger Weg gefunden, den Akku zu lesen. Wird eine Methode gefunden, kommt sie per Update.",
		"Se probaron estos dispositivos, pero no se encontró una forma fiable de leer su batería. Si se encuentra un método, llegará con una actualización.",
		"Ces appareils ont été testés, mais aucun moyen fiable de lire leur batterie n'a été trouvé. Si une méthode est trouvée, elle arrivera par mise à jour.",
		"Эти устройства проверены, но надёжного способа прочитать заряд не найдено. Если способ появится, он будет добавлен в обновлении.",
		"Estes dispositivos foram testados, mas não foi encontrada uma forma confiável de ler a bateria. Se um método for encontrado, virá numa atualização."},
	"Alıcı pil bilgisini dışarı vermiyor; yalnızca yazılım güncelleme kanalı var. Bluetooth ile bağlarsanız Windows'un gösterdiği yüzde okunur.": {
		"The receiver doesn't expose the battery; it only has a firmware-update channel. Connected over Bluetooth, the percentage Windows shows is read.",
		"Der Empfänger gibt den Akkustand nicht heraus; er hat nur einen Firmware-Update-Kanal. Per Bluetooth verbunden wird der Windows-Wert gelesen.",
		"El receptor no ofrece la batería; solo tiene un canal de actualización de firmware. Conectado por Bluetooth, se lee el porcentaje que muestra Windows.",
		"Le récepteur ne fournit pas la batterie ; il n'a qu'un canal de mise à jour du firmware. En Bluetooth, le pourcentage affiché par Windows est lu.",
		"Приёмник не отдаёт заряд; у него есть только канал обновления прошивки. При подключении по Bluetooth читается процент из Windows.",
		"O receptor não informa a bateria; só tem um canal de atualização de firmware. Conectado via Bluetooth, a porcentagem do Windows é lida."},
	"Alıcının gönderdiği verilerde pil alanı yok.":                                                       {"The receiver's data has no battery field.", "Die Daten des Empfängers enthalten kein Akkufeld.", "Los datos del receptor no tienen campo de batería.", "Les données du récepteur n'ont pas de champ batterie.", "В данных приёмника нет поля заряда.", "Os dados do receptor não têm campo de bateria."},
	"Üretici pil okuma yöntemini yayınlamıyor; çalışan bir yöntem bulunamadı.":                           {"The maker doesn't publish how to read the battery; no working method was found.", "Der Hersteller veröffentlicht die Methode nicht; keine funktionierende Methode gefunden.", "El fabricante no publica cómo leer la batería; no se encontró un método que funcione.", "Le fabricant ne publie pas la méthode ; aucune méthode fonctionnelle trouvée.", "Производитель не публикует способ чтения заряда; рабочий способ не найден.", "O fabricante não publica como ler a bateria; nenhum método funcional foi encontrado."},
	"Alıcı bilinen pil sorgularına yanıt vermiyor.":                                                      {"The receiver doesn't answer known battery queries.", "Der Empfänger antwortet nicht auf bekannte Akkuabfragen.", "El receptor no responde a las consultas de batería conocidas.", "Le récepteur ne répond pas aux requêtes de batterie connues.", "Приёмник не отвечает на известные запросы заряда.", "O receptor não responde às consultas de bateria conhecidas."},
	"Bu modelin pil komutu belgelenmemiş. Bluetooth ile bağlarsanız Windows'un gösterdiği yüzde okunur.": {"This model's battery command is undocumented. Connected over Bluetooth, the percentage Windows shows is read.", "Der Akkubefehl dieses Modells ist nicht dokumentiert. Per Bluetooth verbunden wird der Windows-Wert gelesen.", "El comando de batería de este modelo no está documentado. Conectado por Bluetooth, se lee el porcentaje de Windows.", "La commande batterie de ce modèle n'est pas documentée. En Bluetooth, le pourcentage de Windows est lu.", "Команда заряда этой модели не задокументирована. По Bluetooth читается процент из Windows.", "O comando de bateria deste modelo não está documentado. Via Bluetooth, a porcentagem do Windows é lida."},
	"Bu modelin pil komutu belgelenmemiş.":                                                               {"This model's battery command is undocumented.", "Der Akkubefehl dieses Modells ist nicht dokumentiert.", "El comando de batería de este modelo no está documentado.", "La commande batterie de ce modèle n'est pas documentée.", "Команда чтения заряда этой модели не задокументирована.", "O comando de bateria deste modelo não está documentado."},
	"Logitech'in yeni kulaklık protokolünü kullanıyor; henüz desteklenmiyor.":                            {"Uses Logitech's new headset protocol; not supported yet.", "Nutzt Logitechs neues Headset-Protokoll; noch nicht unterstützt.", "Usa el nuevo protocolo de auriculares de Logitech; aún no compatible.", "Utilise le nouveau protocole de casque de Logitech ; pas encore pris en charge.", "Использует новый протокол гарнитур Logitech; пока не поддерживается.", "Usa o novo protocolo de headset da Logitech; ainda não suportado."},
	"Alıcının model kodu (VID:PID) henüz bilinmiyor. Rapor gönderirseniz incelenir.":                     {"The receiver's model code (VID:PID) is not known yet. Send a report and it will be looked at.", "Der Modellcode (VID:PID) des Empfängers ist noch unbekannt. Senden Sie einen Bericht.", "Aún no se conoce el código (VID:PID) del receptor. Envíe un informe y se revisará.", "Le code modèle (VID:PID) du récepteur est encore inconnu. Envoyez un rapport.", "Код модели приёмника (VID:PID) пока неизвестен. Пришлите отчёт.", "O código (VID:PID) do receptor ainda não é conhecido. Envie um relatório."},
	"Alıcı farklı bir kanal kullanıyor; yöntem doğrulanamadı.":                                           {"The receiver uses a different channel; the method couldn't be verified.", "Der Empfänger nutzt einen anderen Kanal; die Methode ließ sich nicht prüfen.", "El receptor usa otro canal; no se pudo verificar el método.", "Le récepteur utilise un autre canal ; la méthode n'a pas pu être vérifiée.", "Приёмник использует другой канал; способ не удалось проверить.", "O receptor usa outro canal; o método não pôde ser verificado."},
	"Cihaz pil seviyesini Windows'a bildirmiyor (Windows Ayarlar'da da yüzde görünmüyor).":               {"The device doesn't report its battery to Windows (no percentage in Windows Settings either).", "Das Gerät meldet den Akkustand nicht an Windows (auch in den Windows-Einstellungen kein Wert).", "El dispositivo no informa la batería a Windows (tampoco aparece en Configuración).", "L'appareil ne signale pas sa batterie à Windows (aucun pourcentage dans les Paramètres non plus).", "Устройство не сообщает заряд Windows (в Параметрах Windows процента тоже нет).", "O dispositivo não informa a bateria ao Windows (nem aparece nas Configurações)."},
	"Genel notlar": {"General notes", "Allgemeine Hinweise", "Notas generales", "Remarques générales", "Общие замечания", "Notas gerais"},
	"Bluetooth cihazlar yalnızca Windows Ayarlar > Bluetooth ekranında pil yüzdesi görünüyorsa okunabilir.":      {"Bluetooth devices can only be read if Windows Settings > Bluetooth shows a battery percentage.", "Bluetooth-Geräte sind nur lesbar, wenn Windows-Einstellungen > Bluetooth einen Akkuwert zeigt.", "Los dispositivos Bluetooth solo se pueden leer si Configuración > Bluetooth muestra un porcentaje.", "Les appareils Bluetooth ne sont lisibles que si Paramètres > Bluetooth affiche un pourcentage.", "Bluetooth-устройства читаются, только если в Параметры > Bluetooth виден процент заряда.", "Dispositivos Bluetooth só podem ser lidos se Configurações > Bluetooth mostrar a porcentagem."},
	"Üreticinin kendi programı (ATK HUB, G HUB vb.) açıkken bazı alıcılar okunamaz; o programı kapatıp deneyin.": {"Some receivers can't be read while the maker's own app (ATK HUB, G HUB etc.) is open; close it and try again.", "Manche Empfänger sind nicht lesbar, solange die Hersteller-App (ATK HUB, G HUB usw.) läuft; schließen Sie sie.", "Algunos receptores no se leen con la app del fabricante abierta (ATK HUB, G HUB, etc.); ciérrela y pruebe.", "Certains récepteurs ne sont pas lisibles quand le logiciel du fabricant (ATK HUB, G HUB…) est ouvert ; fermez-le.", "Некоторые приёмники не читаются, пока открыта программа производителя (ATK HUB, G HUB и т. п.); закройте её.", "Alguns receptores não são lidos com o app do fabricante aberto (ATK HUB, G HUB etc.); feche-o e tente."},
	"Cihazınız listede yok ve çalışmıyorsa:":                                                                     {"If your device isn't listed and doesn't work:", "Wenn Ihr Gerät nicht aufgeführt ist und nicht funktioniert:", "Si su dispositivo no está en la lista y no funciona:", "Si votre appareil n'est pas listé et ne fonctionne pas :", "Если вашего устройства нет в списке и оно не работает:", "Se o seu dispositivo não está na lista e não funciona:"},
	"Çalışmayan cihazı bildir\nRapor hazırlanır; Discord veya e-posta ile gönderebilirsiniz.":                    {"Report a device\nA report is prepared; send it on Discord or by e-mail.", "Gerät melden\nEin Bericht wird erstellt; per Discord oder E-Mail senden.", "Informar de un dispositivo\nSe prepara un informe; envíelo por Discord o correo.", "Signaler un appareil\nUn rapport est préparé ; envoyez-le sur Discord ou par e-mail.", "Сообщить об устройстве\nГотовится отчёт; отправьте его в Discord или по почте.", "Relatar dispositivo\nUm relatório é preparado; envie pelo Discord ou e-mail."},
	"Discord sunucusuna katıl\nSorular ve cihaz bildirimleri için.":                                              {"Join the Discord server\nFor questions and device reports.", "Dem Discord-Server beitreten\nFür Fragen und Gerätemeldungen.", "Unirse al servidor de Discord\nPara preguntas e informes de dispositivos.", "Rejoindre le serveur Discord\nPour les questions et signalements.", "Присоединиться к серверу Discord\nДля вопросов и отчётов об устройствах.", "Entrar no servidor do Discord\nPara dúvidas e relatórios de dispositivos."},
}

// pctStr writes a percentage the local way ("%15" in Turkish, "15%" elsewhere).
func pctStr(p int) string {
	if lang() == "tr" {
		return "%" + itoa(p)
	}
	return itoa(p) + "%"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
