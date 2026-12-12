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

L'elenco completo delle frequenze e dei governor non è ancora stato letto dal
dispositivo. Dalla versione 20261212.1 il Kobo lo pubblica in
`sensor.kobo_processore`: quando arriva, riportarlo qui. 144 MHz non è mai
stato letto.

## I governor

Il governor è la regola, la frequenza è la velocità che ne risulta.

- `performance`: fisso al massimo.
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

- 2,8 s dal tocco alla dashboard (`sensor.kobo_sblocco`), a 1000 MHz.
- Fino a circa 10 s quando il processore restava a 166 MHz anche in uso.
- Al tocco non si scarica nulla: stati, grafici e calendario sono già in memoria.
- Si disegna solo la pagina mostrata; le altre quando si toccano. Caricarle a
  passi non accorcia quindi lo sblocco.
- Non ancora misurato: quanto del tempo va nel disegno e quanto
  nell'aggiornamento completo del pannello e-ink.

## Aggiornamento dello schermo e-ink

| Modo | Onda | Usato per |
|---|---|---|
| veloce, parziale | DU, solo bianco e nero | il riquadro appena toccato |
| qualità, parziale | GC16, 16 grigi, senza lampeggio | i riquadri che cambiano |
| completo, con lampeggio | GC16 su tutto lo schermo | sblocco, cambio pagina, pulizia periodica |

Lo sblocco usa quello completo e aspetta che il pannello abbia finito
(`internal/screen/fb_linux.go`). Uno sblocco in DU seguito da una pulizia
mostrerebbe subito solo bianco e nero, poi lampeggerebbe comunque: finirebbe
più tardi, e il guadagno percepito dipende da quanto pesa il pannello, che non
è misurato.

## Batteria

- Il consumo alle diverse frequenze non è stato misurato.
- La carica si legge da `sensor.kobo_batteria`; `sensor.kobo_alimentazione`
  dice se è collegato. La tensione che il Glo dichiara non è una tensione vera e
  non viene pubblicata.

## Errori già fatti, da non ripetere

- Dare per presente `ondemand`: la modalità normale finiva su `userspace`, fermo
  a 166 MHz.
- Usare `conservative` per risparmiare: teneva la frequenza a cui era salito.
- Lasciare che il risparmio valesse anche dopo un tocco: la dashboard restava
  lenta.
