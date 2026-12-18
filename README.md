# Kobo Home Assistant Dashboard

Questo repository contiene solo il programma. Entità, schermate, immagini e
token sono di chi lo installa e restano fuori da qui: in `dashboard.ini` (non
versionato), nella cartella `standby/` e in una dashboard di Home Assistant.

Pannello touch per Home Assistant su un Kobo Glo (N613). Un programma Go statico
disegna direttamente sul framebuffer e-ink, legge il touch e riceve gli stati in
tempo reale dalla WebSocket API.

Stato: prima versione (luci, condizionatori/termostati, sensori), provata su un
Glo con firmware 4.20.14622: schermo, touch e comandi funzionano.

## Installazione sul Kobo

1. Installa [NickelMenu](https://github.com/pgaskin/NickelMenu).
2. Copia in `.adds/kobodash/`: `dist/kobodash`, `kobo/start.sh`, `kobo/wifi.sh`,
   `kobo/autostart.sh` e `dashboard.ini`.
3. Copia `kobo/nickelmenu` come `.adds/nm/kobodash`.
4. Apri **Dashboard casa** dal menu. **Esci** (due tocchi) riavvia il Kobo.

### Avvio automatico (facoltativo)

Copia `dist/KoboRoot.tgz` in `.kobo/` ed espelli il Kobo: installa una regola
udev che a ogni accensione esegue `autostart.sh`. Controlla prima che in `.kobo/`
non ci sia già un `KoboRoot.tgz` (un aggiornamento in attesa).

- Si attiva creando il file vuoto `.adds/kobodash/autostart`, si disattiva
  cancellandolo.
- La dashboard parte circa 30 secondi dopo l'accensione.
- Dopo **Esci**, o dopo un errore, l'avvio successivo resta nell'interfaccia Kobo.

## Schermate da Home Assistant

Con `dashboard = dashboard-kobo` in `[homeassistant]` le schermate si modificano
dall'interfaccia di Home Assistant, senza cavo:

- ogni **vista** della dashboard è una pagina (al massimo 6), nell'ordine in cui
  appare;
- di ogni **scheda** contano le entità, i nomi e le icone: sensori → grafico,
  luci/interruttori/scene → pulsante, climate → controllo clima,
  cover/binary_sensor → finestra o stato, calendar → calendario;
- i **badge** delle viste diventano le etichette di avviso.

Script, scene e pulsanti diventano pulsanti di avvio (gli script chiedono un
secondo tocco). Per mostrare il tempo rimanente di uno script con un'attesa,
aggiungi alla sua scheda, dall'editor YAML:

```yaml
kobo_timer: input_number.minuti_di_attesa   # oppure un numero di minuti
```

Il conto parte da quando lo script è stato avviato, anche se non dal Kobo.

Per mostrare l'umidità in piccolo accanto a una temperatura, aggiungi alla
scheda del sensore:

```yaml
kobo_humidity: sensor.umidita_stanza
```

Per l'icona della pioggia sulla schermata di blocco (se piove solo oggi; con un
calendario se è prevista domani), indica in cima alla dashboard un'entità meteo:

```yaml
kobo_weather: weather.casa
```

Le modifiche arrivano al Kobo appena salvate. Se la dashboard non si può
leggere, valgono le liste di `dashboard.ini`.

## Schermate

I pulsanti in basso passano tra **Casa** (grafici delle temperature e
calendario), **Luci** e **Clima**. Dopo `return_home` senza tocchi si torna a
Casa. I calendari si elencano nella sezione `[calendar]`.

La pagina Clima mostra anche le finestre di `[windows]`; **Apri** chiede un
secondo tocco di conferma. Le luci usano le icone di Home Assistant (Material
Design Icons, vedi `internal/ui/mdi/LICENSE.txt`).

## Avvisi

Le entità in `[notifications]` compaiono come etichette nell'intestazione solo
quando sono `on` o `open`; quelle che non ci stanno sono contate in "+N".

## Schermata di blocco e risparmio

Con `standby = true` in `[power]`, dopo `idle` senza tocchi compare la schermata
di blocco. Il Kobo non va mai in sospensione e il Wi-Fi resta attivo: il primo
tocco apre la dashboard (senza comandare nulla). Va quindi tenuto alimentato.

La schermata mostra, ritagliata a tutto schermo, l'immagine indicata in
`[standby]` (se è una cartella, le immagini ruotano ogni giorno in ordine di
nome; un nome come `onda@0.12.jpg` sceglie cosa tenere nel ritaglio; PNG o
JPEG, meglio orizzontale e contrastata) con la temperatura interna e quella
esterna.

Sulla schermata di blocco il processore resta fisso alla frequenza minima e torna
al massimo al primo tocco, prima di disegnare, a qualsiasi ora. Senza schermata
di blocco (`standby = false`) il risparmio si comanda con un'entità di Home
Assistant: finché è `on` il processore rallenta. Si indica nella dashboard,
dall'editor YAML, in cima:

```yaml
kobo_saving_when: input_boolean.kobo_risparmio
```

oppure con `saving_when` in `[power]`.

Allo stesso modo `kobo_lock_after: 1m` cambia dalla dashboard il tempo `idle`
dopo cui compare la schermata di blocco.

Mentre è bloccato, il Kobo prepara la dashboard (e la rifà ogni minuto, per
l'orologio): al tocco la mostra subito e poi aggiorna ciò che nel frattempo è
cambiato.
Nel frattempo in alto c'è scritto "Dati in aggiornamento", e i tocchi valgono
già.

## Sensori in Home Assistant

Con MQTT e gli aggiornamenti attivi Home Assistant mostra le nuove versioni tra
gli aggiornamenti, in Impostazioni (`update.kobo_aggiornamento`): "Installa" la
installa subito, anche a schermo in uso. Con `auto = true` il Kobo la installa
comunque da solo quando è bloccato, e sullo schermo non compare il tasto
"Aggiorna".

Con `report = true` il Kobo pubblica batteria, alimentazione, modalità (attivo,
blocco, risparmio), luce dello schermo e, se il dispositivo la fornisce, la
tensione. Pubblica anche, in sola lettura, il governor del processore e la
frequenza di quel momento, e quanto è durato l'ultimo sblocco, oltre alla versione del programma. Se Home Assistant ha l'integrazione **MQTT** compare un dispositivo
**Kobo** (MQTT discovery): i messaggi passano dal servizio `mqtt.publish` con lo
stesso token, quindi sul Kobo non servono le credenziali del broker. Senza
notizie per 15 minuti i sensori risultano non disponibili. Senza MQTT sono
semplici stati, che spariscono al riavvio di Home Assistant fino all'invio
successivo. Il token deve essere di un utente amministratore.

Si aggiornano a ogni cambiamento e almeno ogni minuto, così un'automazione può
caricare il Kobo con una presa comandata.

## Luce dello schermo

Sezione `[frontlight]` di `dashboard.ini`: spenta di giorno; dopo il tramonto al
minimo se le luci indicate sono spente, più forte per qualche secondo dopo un
tocco. Mentre l'entità del risparmio (`saving_when`) è `on` la luce
al minimo resta spenta e si accende solo al tocco. Lo stesso senza
connessione con Home Assistant.

## Aggiornamenti via Wi-Fi

La dashboard controlla l'ultima release su GitHub a ogni sblocco, e comunque
ogni ora. Se ce n'è una più
nuova la installa da sola quando lo schermo è bloccato (o fermo), poi si
riavvia. Con `auto = false` in `[update]` compare invece **Aggiorna** in alto:
due tocchi la installano. `dashboard.ini` non viene mai toccato. Una versione
annullata perché non funzionava non viene reinstallata da sola.

Ogni release è firmata (Ed25519): il Kobo installa solo ciò che è firmato con
la tua chiave privata, che resta in `.keys/` sul PC. Se la nuova versione si
chiude prima di collegarsi a Home Assistant, torna quella precedente.

Le versioni sono numerate `AAAAMMGG.N` (la N-esima del giorno).

```powershell
go run ./tools/release -init    # una volta sola: crea la chiave
.\release.ps1 -Publish          # compila, firma e pubblica
```

La prima installazione di questa funzione richiede ancora il cavo (programma,
`start.sh` e la riga `key` in `[update]`).

## Dati riservati

Il token può stare in `secrets.ini` accanto a `dashboard.ini` (modello in
`secrets.example.ini`): così la configurazione si può condividere o
sostituire senza toccarlo. Gli aggiornamenti via Wi-Fi non toccano nessuno dei
due file.

## Provarla sul PC

Con dati finti:

```powershell
go run ./cmd/kobodash -config dashboard.example.ini -demo -sim 127.0.0.1:8080
```

Poi apri <http://127.0.0.1:8080>: un clic vale come un tocco. Senza `-demo` usa
l'istanza indicata nel file di configurazione e **comanda davvero i dispositivi**.

## Compilare per il Kobo

```powershell
.\build.ps1
```

Serve **Go 1.23**: dalla 1.24 il kernel minimo è Linux 3.2, più recente di quello
del Glo.

## Configurazione

Copia `dashboard.example.ini` in `dashboard.ini` accanto al programma. Il token
resta solo in quel file, escluso da git.

## Struttura

| Cartella | Contenuto |
| --- | --- |
| `cmd/kobodash` | avvio e opzioni |
| `internal/ha` | client WebSocket di Home Assistant |
| `internal/ui` | disposizione e disegno |
| `internal/app` | tocchi, aggiornamenti parziali, comandi |
| `internal/screen` | framebuffer ed EPDC (i.MX508) |
| `internal/touch` | eventi di input |
| `internal/sim` | simulatore nel browser |

`kobo/` contiene lo script di avvio e le voci per NickelMenu. Sul dispositivo
vanno in `.adds/kobodash/` (con il binario e `dashboard.ini`) e `.adds/nm/`.

La batteria viene annotata ogni 10 minuti in `kobodash.log`.

Opzione `-touchtest`: registra gli eventi grezzi del touch, per la calibrazione.
