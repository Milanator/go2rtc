# go2rtc PTZ – sledovanie a ovládanie Xiaomi kamier

Zostava go2rtc na spustenie dvojklikom. Po spustení načíta `go2rtc.yaml` z priečinka, kde leží program,
a v prehliadači otvorí stránku `ptz.html` s mriežkou kamier a ovládaním pohybu.

## 1. Zostavenie

Potrebuješ [Go](https://go.dev/dl/). V koreni repozitára spusti:

```bash
make build_ptz
```

Vzniknú dva súbory:

| Súbor                          | Systém                               |
|--------------------------------|--------------------------------------|
| `go2rtc_ptz_windows_amd64.exe` | Windows (64-bit)                     |
| `go2rtc_ptz_mac`               | macOS (Apple Silicon aj Intel)       |

## 2. Priečinok na spustenie

Do jedného priečinka daj program a config:

```
go2rtc-ptz/
├── go2rtc_ptz_mac            (alebo go2rtc_ptz_windows_amd64.exe)
└── go2rtc.yaml
```

Ak `go2rtc.yaml` ešte nemáš, nevadí – vytvorí sa pri prihlásení do Mi účtu (krok 4).

## 3. Spustenie

- **Windows:** dvojklik na `go2rtc_ptz_windows_amd64.exe`. Firewall sa spýta na prístup k sieti – povoľ
  **súkromnú sieť**, inak sa kamery nepripoja.
- **macOS:** dvojklik na `go2rtc_ptz_mac`. Otvorí sa Terminál s logom.
  Ak macOS napíše, že aplikáciu nemôže overiť: pravý klik → **Otvoriť** → **Otvoriť**
  (stačí raz). Pri otázke na prichádzajúce spojenia klikni **Povoliť**.

Prehliadač sa otvorí sám na `http://localhost:1984/ptz.html`.
**Okno s logom nechaj otvorené** – jeho zatvorením sa go2rtc vypne.

## 4. Pridanie kamier (len prvýkrát)

1. Otvor `http://localhost:1984/add.html` → sekcia **Xiaomi**.
2. Prihlás sa do Mi účtu (môže prísť overovací kód alebo captcha). Token sa sám uloží do `go2rtc.yaml`.
3. Vyber región a klikni **load devices** – zobrazí sa tabuľka kamier s `url`.
4. Otvor `http://localhost:1984/config.html` a pod `streams:` pridaj riadok `"Meno": <url z tabuľky>`
   pre každú kameru (vzor nižšie).
5. Klikni **Save & Restart** a obnov `ptz.html`.

Výsledný `go2rtc.yaml` vyzerá takto:

```yaml
xiaomi:
  "1234567890": V1:***   # token, zapíše ho prihlásenie v kroku 2

streams:
  "Vstup": xiaomi://1234567890:de@192.168.1.123?did=9876543210&model=xiaomi.camera.c201
```

> `go2rtc.yaml` obsahuje prístupový token k Mi účtu. Neposielaj ho nikomu a nedávaj do gitu
> (je v `.gitignore`).

## 5. Používanie `ptz.html`

- **Výber kamier:** zaškrtávacie políčka hore. Výber sa uloží do URL – stránku si môžeš dať do záložiek.
- **Rozloženie:** mriežka sa prispôsobí počtu kamier a veľkosti okna, bez scrollovania
  (2 vedľa seba, 3–4 ako 2×2, 5–6 ako 3×2, …).
- **Zväčšenie:** tlačidlo ⤢ pri mene kamery ju zobrazí cez celú plochu, `Esc` vráti mriežku.
- **Pohyb:** šípky na dlaždici (podržaním sa kamera otáča ďalej) alebo šípky na klávesnici –
  tie ovládajú kameru s modrým rámom (vyberieš kliknutím).
- Ak kamera ide opačným smerom, prehoď čísla v `OPS` v `www/ptz.html` a zostav znova.

## Riešenie problémov

| Problém                              | Príčina / riešenie                                                         |
|--------------------------------------|----------------------------------------------------------------------------|
| Žiadne kamery v zozname              | `go2rtc.yaml` nie je vedľa programu alebo nemá `streams` – pozri krok 4. Log na začiatku vypíše `config path=…`. |
| Čierny obraz, kamera sa nepripojí    | Kamera a počítač musia byť v rovnakej sieti; povoľ go2rtc vo firewalle.   |
| Šípky hlásia `409`                   | Stream ešte nebeží – počkaj, kým sa zobrazí obraz, a klikni znova.        |
| Port 1984 je obsadený                | Už beží iná inštancia go2rtc – zatvor ju.                                  |
| Pohyb nefunguje na niektorej kamere  | Model nemá motor alebo nepoužíva protokol `xiaomi/miss`.                   |
