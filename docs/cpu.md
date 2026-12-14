# Processore, prestazioni e batteria (Kobo Glo N613)

Da leggere prima di ogni lavoro su prestazioni, frequenza del processore o
batteria. Va aggiornato quando una misura lo smentisce o lo completa.

## Il processore

Freescale i.MX507 (un core Cortex-A8), kernel Kobo.

| Frequenza | Stato |
|---|---|
| 1000 MHz | massimo, letto con `performance` |
| 500 MHz | livello intermedio, letto con `conservative` e `userspace` |
| 166 MHz | la più bassa mai letta |

Governor offerti (`sensor.kobo_processore`): `conservative`, `powersave`,
`userspace`, `performance`. Il kernel non dichiara l'elenco delle frequenze.
144 MHz non è mai stato letto.

## I governor

Il governor è la regola, la frequenza è la velocità che ne risulta.

- `performance`: fisso al massimo.
- `powersave`: fisso al minimo; è quello usato a schermo bloccato.
- `conservative`: sale quando c'è lavoro, ma scende solo quando il processore è
  quasi del tutto fermo. Con un minimo di attività resta dov'è arrivato: si è
  visto fermo a 500 MHz per quasi 24 ore con lo schermo bloccato.
- `userspace`: non cambia mai la frequenza da solo, resta quella che trova.
- `ondemand`: su questo Kobo non c'è.

## Cosa fa la dashboard

| Momento | Processore |
|---|---|
| Schermo bloccato | fisso al minimo: `powersave`, altrimenti `userspace` alla frequenza minima, altrimenti `conservative` |
| Primo tocco e uso | al massimo: `performance`, altrimenti `userspace` alla frequenza massima |
| Entità `saving_when` a `on` | conta solo senza schermata di blocco (`standby = false`) |

Il cambio avviene prima di disegnare (`internal/app/standby.go`,
`internal/kobo/saving.go`). Il Kobo non va mai in sospensione e il Wi-Fi resta
attivo.

## Tempo di sblocco

Il Kobo prepara la dashboard mentre è bloccato e la rifà ogni minuto
(`internal/app/ready.go`): al tocco la mostra, scrive "Dati in aggiornamento"
e la corregge subito dopo, servendo prima gli eventuali tocchi.

| Versione | Schermata visibile | Dati aggiornati | Disegno di una pagina |
|---|---|---|---|
| 20261208.1, senza preparazione | 2,8 s | 2,8 s | circa 2,2 s |
| 20261212.3, preparata | 0,61 s | circa 2,8 s | 2,18 s |
| 20261212.5, disegno veloce | 0,62 s | 1,35 s | 0,30 s |

Misure a 1000 MHz, dal tocco. Dei 0,6 s circa 0,1 sono la copia dell'immagine e
0,5 il pannello. I tocchi valgono 0,25 s dopo che la schermata è comparsa.

Il disegno era lento perché ogni riquadro calcolava la distanza dal bordo per
tutti i suoi pixel: ora solo per il contorno (`internal/ui/shapes.go`), e le
aree piene si riempiono direttamente. Sul processore del Kobo i calcoli in
virgola mobile e `image/draw` sulle immagini grigie costano molto.

Al tocco non si scarica nulla e si disegna solo la pagina mostrata: caricare le
pagine a passi non accorcia lo sblocco.

## Aggiornamento dello schermo e-ink

| Modo | Onda | Usato per |
|---|---|---|
| veloce, parziale | DU, solo bianco e nero | il riquadro appena toccato |
| qualità, parziale | GC16, 16 grigi, senza lampeggio | i riquadri che cambiano |
| completo, con lampeggio | GC16 su tutto lo schermo | sblocco, cambio pagina, pulizia periodica |

Lo sblocco usa quello completo e aspetta che il pannello abbia finito
(`internal/screen/fb_linux.go`), circa 0,5 s. Uno sblocco in DU seguito da una
pulizia mostrerebbe prima solo bianco e nero e poi lampeggerebbe comunque.

## Batteria

- Il consumo alle diverse frequenze non è stato misurato.
- A schermo bloccato, una volta al minuto il processore va al massimo per circa
  0,3 s per preparare la dashboard.
- La carica si legge da `sensor.kobo_batteria`; `sensor.kobo_alimentazione`
  dice se è collegato. La tensione che il Glo dichiara non è una tensione vera e
  non viene pubblicata.

- Senza alimentazione la batteria non dura un giorno intero: partita dal 72%,
  dopo al più 24 ore senza presa il Kobo era spento (13-14 dicembre 2026).

## Errori già fatti, da non ripetere

- Dare per presente `ondemand`: la modalità normale finiva su `userspace`, fermo
  a 166 MHz.
- Usare `conservative` per risparmiare: teneva la frequenza a cui era salito.
- Lasciare che il risparmio valesse anche dopo un tocco: la dashboard restava
  lenta.
