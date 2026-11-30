# Omarchy Backup & Restore (`obr`)

[English README → README.md](README.md)

Mentő- és visszaállító program Omarchy-hoz. Titkosítva menti a beállításaidat, a
programlistádat, a kulcsaidat és a fájljaidat pendrive-ra, külső lemezre vagy a
Synology NAS-ra. Egy friss Omarchy-n ugyanonnan mindent visszarak.

Nem egy óriási archívum: amit újra le lehet tölteni (programok, GitHubos projektek,
flatpak, npm, pipx, uv, cargo, GitHub-kiadások, Hugging Face modellek), azt csak a
nevével menti, és visszaállításkor onnan tölti le. A beállítások, a saját fájlok és a
kulcsok kerülnek tényleges, titkosított mentésbe.

<p align="center">
  <img src="docs/screenshots/02-menu.png" width="49%" alt="Főmenü">
  <img src="docs/screenshots/03-select.png" width="49%" alt="Mit mentsünk?">
</p>

> A program alapból **angol** nyelvű. Az első indításkor megkérdezi a nyelvet: válaszd a **Magyar**-t.
> Később a **Settings / Beállítások** menüben bármikor átállítható.

- [0. rész – A program feltelepítése egy gépre](#0-rész--a-program-feltelepítése-egy-gépre)
- [1. rész – Mentés készítése](#1-rész--mentés-készítése)
- [2. rész – Visszaállítás egy új (friss) Omarchy-ra](#2-rész--visszaállítás-egy-új-friss-omarchy-ra)
- [3. rész – Mentés a Synology NAS-ra](#3-rész--mentés-a-synology-nas-ra)
- [4. rész – Ütemezett (automatikus) mentés](#4-rész--ütemezett-automatikus-mentés)
- [Billentyűk](#billentyűk)
- [Ha valami nem stimmel](#ha-valami-nem-stimmel)

---

## 0. rész – A program feltelepítése egy gépre

**Honnan van meg a program?** Minden mentésnél a program saját magát is odamásolja a
mentés mellé, a lemezen az `omarchy-backup/kit/` mappába. Tehát ahol a mentésed van,
ott a program is megvan. Internetről nem kell letölteni.

| Helyzet | Mit csinálj |
|---|---|
| **Ez a mostani gép** | Semmit, a program már telepítve van. |
| **Új vagy újratelepített gép, és vissza akarod állítani a régi mentést** | Ugorj a [2. részre](#2-rész--visszaállítás-egy-új-friss-omarchy-ra). Ott egy parancs telepíti a programot, és rögtön el is indítja a visszaállítást. |
| **Új gép, és csak a programot akarod feltenni** (például hogy mentést készíts róla) | Kövesd a lenti lépéseket: GitHubról vagy a mentéses lemezről. |

### Telepítés GitHubról (forrásból)

Ha még nincs mentésed, vagy egyszerűen a legfrissebb változatot szeretnéd:

```bash
git clone https://github.com/gaborkis11/omarchy-backup-restore.git ~/Applications/omarchy-backup-restore
cd ~/Applications/omarchy-backup-restore
./install.sh
```

Az `install.sh` mindent megcsinál:
- ha kell, a `mise`-zal feltelepíti a Go-t;
- lefordítja a restic-et és az rclone-t (az első alkalommal ez pár percig tart);
- feltelepíti a programot, beteszi az alkalmazásmenübe, és az ikonját a dockba.

Rendszergazdai jelszó nem kell hozzá.

### Telepítés visszaállítás nélkül (a mentéses lemezről)

1. Dugd be azt a lemezt, amelyen a mentésed van.
2. Nyomd meg a **`Super + Enter`**-t (terminál), másold be ezt a sort, és nyomj Entert:

   ```bash
   bash /run/media/$USER/*/omarchy-backup/kit/install.sh
   ```

3. Kész. A program innentől úgy indítható, mint bármelyik másik app:
   - **a dockban** a narancssárga körkörös nyíl ikonra kattintva (a telepítő magától odateszi), vagy
   - **`Super + Space`**, majd írd be: **Omarchy Backup**, és Enter, vagy
   - terminálban: `obr`.

Ezt a parancsot csak egyszer kell beírni egy gépen, utána mindig az ikonnal indítod.

---

## 1. rész – Mentés készítése

Ha a gépen még nincs fent a program, előbb csináld meg a [0. részt](#0-rész--a-program-feltelepítése-egy-gépre).

### Lépések

1. **Dugd be a mentéshez használt lemezt** (például a `BACKUP` külső lemezt). Az Omarchy magától csatolja.

2. **Kattints a dockban az Omarchy Backup & Restore ikonra.** Megnyílik a főmenü.

3. **Válaszd az `1` Mentés készítése pontot** (`1`, vagy Enter).

4. **Hova mentsen?** Válaszd ki a lemezt, például `Lemez: BACKUP`, és nyomj Entert.
   A program megjegyzi; legközelebb, ha ugyanez a lemez van bedugva, ezt a lépést kihagyja.

5. **Várj pár másodpercet**, amíg felméri a gépet.

6. **Döntésre váró tételek** (csak ha van ilyen): az 1 GB-nál nagyobb mappák (pl. `~/Games`) és az ismeretlen programok adatai. Ezeket sehonnan nem lehet újra letölteni.
   - `Space`: mentse-e most;
   - `m`: mindig mentse, `s`: soha ne mentse (megjegyzi, többet nem kérdez);
   - `n`: tovább.

   <p align="center"><img src="docs/screenshots/12-decide.png" width="70%" alt="Döntésre váró tételek"></p>

7. **Mit mentsünk?** Megjelennek a kategóriák, pipákkal.
   - Az alapbeállítás jó, **nem kell semmit változtatnod**. Minden be van pipálva, kivéve az 1 GB-nál nagyobb mappákat. Az AI-modelleknek csak a neve kerül a mentésbe.
   - Ha bele akarsz nézni: `Enter` kinyit egy kategóriát, alul látod, mi van benne. `Space` ki- vagy bepipál.
   - Ami új az előző mentés óta, mellette **ÚJ** áll.
   - Felül látod, mennyi adat lesz, és mennyi hely van a lemezen.
   - **Ha kész vagy, nyomd meg az `n` gombot** (tovább).

8. **Futó programok:** ha egy olyan program fut, amelynek az adatait mented (például a Chrome), a program szól. Válaszd valamelyiket:
   - zárd be a programot, és nyomd meg: **Bezártam őket, ellenőrizd újra**;
   - vagy **Konzisztens mentés pillanatképből** (futó programok mellett is ép lesz, a gép jelszavát kéri);
   - vagy **Folytatás így is**.

9. **A gép jelszava (sudo):** ha rendszerszintű dolgot is mentesz (wifi, Bluetooth, módosított `/etc` fájlok, pl. az SDDM automatikus bejelentkezés), a terminál
   kéri a **saját bejelentkezési jelszavadat**. Írd be, és nyomj Entert. Gépelés közben nem
   látszik semmi, ez így normális.
   Ha nem akarod megadni, nyomj `Ctrl + C`-t: akkor csak ezek a rendszerszintű tételek maradnak ki.

10. **A mentés jelszava:**
   - **Első alkalommal** kitalálsz egy új jelszót (legalább 8 karakter), és kétszer beírod.
     A *Helyreállító kulcs* sor maradjon `[x] igen`. Nyomj Entert.
   - Megjelenik a **helyreállító kulcsod** (például `K7M2P-QX4RT-…`). **Írd fel papírra, vagy fotózd le, és tedd el.**
     Ha a jelszót elfelejted, ezzel is meg tudod nyitni a mentést. Ez többé nem jelenik meg. Nyomj Entert.
   - **Későbbi mentéseknél** csak a jelszót kell beírnod egyszer.

11. **Mentés:** folyamatjelzőt és hátralévő időt látsz. **Közben ne húzd ki a lemezt.**
    Az első mentés tovább tart, a későbbiek csak a változásokat írják, ezért gyorsabbak.

12. **Kész.** Az összegzés megmutatja, mennyi adat került a mentésbe, mi a legnagyobb, ami **nincs** benne (a teljes lista: `~/.local/state/obr/last-report-<célhely>.txt`), és hány mentés van a célhelyen. A végén a program ellenőrzi, hogy minden, amit csak névvel mentett, letölthető-e még. Válaszd: **Vissza a menübe** vagy **Kilépés**.
    A lemezt ezután kihúzhatod.

> A mentés jelszava nélkül (vagy helyreállító kulcs nélkül) a mentést senki nem tudja
> visszaállítani, te sem. Ez a titkosítás lényege.

---

## 2. rész – Visszaállítás egy új (friss) Omarchy-ra

Ezt akkor csinálod, amikor újratelepíted a gépet, vagy új gépre költözöl.

### A) Előkészítés

1. **Telepítsd az Omarchy-t** a szokásos módon.
   - A felhasználónév és a lemeztitkosítás lehet más, mint a régi gépen, a program ezt kezeli.
2. **Jelentkezz be, és csatlakozz az internetre** (wifi vagy kábel). A programok újratelepítéséhez kell.
3. **Dugd be a mentést tartalmazó lemezt.**

### B) A program elindítása (ezt az egyet kell beírni, csak egyszer)

4. Nyomd meg a **`Super + Enter`**-t, ez megnyit egy terminált.
5. **Másold be ezt a sort, és nyomj Entert:**

   ```bash
   bash /run/media/$USER/*/omarchy-backup/kit/restore.sh
   ```

   Ez a parancs a programot feltelepíti (dock-ikon, alkalmazásmenü), és rögtön elindítja a visszaállítást.
   A parancs a lemezen lévő `LEIRAS.txt` fájlban is benne van; azt bármilyen gépen meg tudod nyitni, és onnan kimásolhatod.

### C) Visszaállítás a programban

6. **Add meg a mentés jelszavát** (vagy a helyreállító kulcsot), és nyomj Entert.
7. **Melyik mentésből?** Megjelenik a mentések listája. A legfelső a legutóbbi. Nyomj Entert.
8. **Előkészítés:** a képernyő megmutatja, melyik gépről és mikor készült a mentés, majd néhány kapcsolót. Az alapbeállítás jó:
   - **Rendszer-pillanatkép: igen.** Ha valami félremegy, a boot menüből visszaállítható.
   - **Rendszerfrissítés: igen.** A programok a legfrissebb verzióval települnek.
   - **Omarchy frissítő lépések:** csak akkor jelenik meg, ha az új Omarchy újabb. Maradjon igen.
   - **Telepítő: <projekt>: igen.** Ha egy GitHubos projektednek van telepítője (például WhisperRocket `install.sh`), letöltés után lefuttatja.

   A kapcsolók között a `Tab` billentyűvel lépsz, a `Space` kapcsol. **Az utolsó sorban nyomj Entert.**
9. **Mit kérsz vissza?** Ugyanaz a pipás lista, mint mentéskor. Az alapbeállítás jó.
   - A **szürke** tételek ezen a gépen nem állíthatók vissza (például NVIDIA-csomag, ha nincs NVIDIA videokártya, vagy a Bluetooth-párosítás más gépen). Mellettük ott az ok.
   - A már telepített programok nincsenek bepipálva (nem kell újra feltenni őket).
   - A **Gépfüggő** tételek (monitorok elrendezése, hang, `/etc` fájlok) csak ugyanazon a gépen vannak bepipálva; más gépen te döntesz.
   - Ha egy GitHubos projektnek (pl. WhisperRocket) vagy egy GitHub-kiadásnak azóta **újabb verziója** van, mellette ott áll. Alapból a legújabb kerül fel; a `v` gombbal válthatsz a mentéskori verzióra.
   - **Nyomd meg az `n` gombot** (tovább).
10. **Indítás:** az összegző képernyőn válaszd az **Indítás** pontot.
11. **A gép jelszava (sudo):** a terminál kéri a bejelentkezési jelszavadat. Előtte a képernyő felsorolja, mihez kell (programok, szolgáltatások, `/etc` fájlok, tűzfal…). Írd be, és nyomj Entert.
12. **Várj.** Látod a lépéseket: programok, kulcsok, beállítások, téma, webappok, fájlok.
    - Ha egy beállításfájlnál az Omarchy azóta változott, és ütközik a te változatoddal, a program
      megkérdezi, melyik maradjon. A `v` gomb megmutatja a különbséget. Ha bizonytalan vagy,
      válaszd: **A saját beállításom marad**.
    - A projektek telepítője közben megnyílik, és látod a kimenetét. A végén nyomj meg egy gombot.
13. **Kész.** Az utolsó lépés bekapcsolja a saját háttérszolgáltatásaidat, a lingert és a crontabot. Az összegzés felsorolja, mi lett visszaállítva, és alul a **Teendőid**-et (belépések: Tailscale, Claude Code, böngészők; Sunshine-párosítás; a mentésben nem szereplő Docker-konténerek; a saját `restore_notes` emlékeztetőid):
    - **Válaszd az Újraindítás most pontot.** A kulcstartó, a csoportok és a szolgáltatások ekkor lépnek teljesen életbe.
    - Újraindítás után a **Tailscale**-be jelentkezz be újra egy terminálban:
      `sudo tailscale up --operator=$USER --accept-routes`
    - Ha más gépre állítottál vissza, a **Bluetooth-eszközöket** (pl. fülhallgató) újra párosítani kell.

Ezután minden ugyanúgy néz ki és működik, mint a régi gépen. A program ikonja is ott lesz a dockban.

### Mi honnan jön vissza?

| Mi | Honnan |
|---|---|
| Telepített programok (Chrome, Spotify, Zed, Tailscale…) | Újra letölti a legfrissebb verziót. A beállításaik a mentésből jönnek. |
| Saját GitHubos projektek (a `~/Applications`, `~/Work` stb. alatt) | Letölti a GitHubról (a legújabbat, vagy kérésre a mentéskorit), a saját fájljaidat (például `config.json`) a mentésből teszi mellé. Ha fel nem töltött munka van benne (másik ág, stash), az egészet menti. |
| flatpak, `npm -g`, `pipx`, `uv tool`, `cargo install` programok | Újra telepíti őket; a mentésben csak a nevük van. |
| GitHub-kiadásból letöltött programok (a katalógus `[[release]]` sorai) | Újra letölti őket a GitHubról. |
| Hugging Face modellek | `hf download`-dal tölti le újra (név és revízió szerint). |
| Monitorok elrendezése, hangeszközök, videokártyás csomagok | Gépfüggő: ugyanazon a gépen visszajön, más gépen felajánlja, de nincs bepipálva. |
| Kézzel letöltött programok (`~/Applications`, `~/.local/bin`) | A mentésből. |
| Webappok, téma, kapcsolók | Az Omarchy saját parancsaival hozza létre újra. |
| Beállítások (Hyprland, a szélre húzás, dock), kulcsok, fájlok | A mentésből. |
| Saját háttérszolgáltatások (`~/.config/systemd/user`), linger, crontab | A fájlok a mentésből; a végén bekapcsolja őket (a crontabhoz csak a hiányzó sorokat adja hozzá). |
| Tűzfalszabályok (ufw), módosított `/etc` fájlok (pl. automatikus bejelentkezés) | A szabályokat `ufw` paranccsal veszi fel újra; az `/etc` fájlokat csak akkor, ha kiválasztod. |
| Ami nincs a mentésben (pl. Docker-konténerek), belépések | A végén egy teendőlista mondja meg, mit kell kézzel megcsinálni. A saját emlékeztetőidet a `~/.config/obr/config.toml` `restore_notes` sorába írhatod. |

---

## 3. rész – Mentés a Synology NAS-ra

### Egyszer kell beállítani a NAS-on (DSM, böngészőben)

1. **Vezérlőpult → Fájlszolgáltatások → FTP** fül → pipáld be: **SFTP szolgáltatás engedélyezése** → Alkalmaz.
2. Legyen egy **megosztott mappa** (például `backup`), amire a felhasználódnak írási joga van.

### A programban

1. Dock-ikon → **Mentés készítése** → **Synology / NAS hozzáadása**.
2. Töltsd ki a mezőket. A `Tab` billentyűvel lépsz, a `←`/`→` választ a *Kapcsolat* sorban.

   | Mező | Mit írj be |
   |---|---|
   | Név | `Synology` |
   | NAS címe | a NAS IP-címe, pl. `192.168.1.10` (vagy a neve, pl. `NAS.local`) |
   | Kapcsolat | `SFTP` |
   | Felhasználó | a DSM-felhasználóneved |
   | Jelszó | a DSM-jelszavad |

3. Az utolsó mezőn nyomj **Entert**. A program kapcsolódik, és megjelennek a NAS megosztott mappái. **Tallózz:**
   - `Enter`: belépés egy mappába;
   - `←` vagy `Backspace`: vissza egy szinttel;
   - `n`: új mappa;
   - a kívánt mappában válaszd a **✓ Ide mentsen** sort.
4. Innen ugyanúgy megy tovább, mint az [1. részben](#1-rész--mentés-készítése) az 5. lépéstől.

**Visszaállítás NAS-ról friss gépen:** a [2. rész](#2-rész--visszaállítás-egy-új-friss-omarchy-ra) B) pontja helyett ezt a három sort írd be a terminálba (a `<NAS címe>`, `<megosztás>` és `<felhasználó>` helyére a sajátodat):

```bash
mkdir -p ~/obr-kit && cd ~/obr-kit
smbclient //<NAS címe>/<megosztás> -U <felhasználó> -c 'prompt; cd omarchy-backup/kit; mget *'
bash restore.sh
```

A programban válaszd a **Synology / NAS hozzáadása** pontot ugyanazokkal az adatokkal, és tallózz el abba a mappába, ahol a mentés van. Visszaállításnál csak olyan mappát enged kiválasztani, amelyben tényleg van mentés. Utána a C) ponttól ugyanúgy megy.

**Helyi mappák** ugyanígy tallózhatók: a célhelyek listájában válaszd a **Mappa tallózása** pontot. Visszaállításnál a ★ jellel jelölt mappákban van mentés.

---

## 4. rész – Ütemezett (automatikus) mentés

1. Dock-ikon → **`4` Ütemezett mentés** → **Bekapcsolás**.
2. Válaszd ki a célhelyet. A NAS ehhez a legkényelmesebb, mert a lemeznek mindig bedugva kellene lennie.
3. Gyakoriság: **naponta 20:00**, **hetente (vasárnap 20:00)** vagy egyéni.
4. Írd be a mentés jelszavát (és NAS esetén a NAS jelszavát).
5. Az utolsó sorban a `Space` billentyűvel fogadd el a jelszó tárolását, majd nyomj Entert.
   Az automatikus mentéshez a gépnek ismernie kell a jelszót, ezért csak a te felhasználód által olvasható fájlban tárolja.

A mentés ettől kezdve magától fut, a végén értesítést kapsz. Ha a gép ki volt kapcsolva, a következő indításkor pótolja.
Kikapcsolás: ugyanitt a **Kikapcsolás** pont.

Egy második, napi időzítő (`obr status --notify`) szól, ha az utolsó mentés nem sikerült, vagy 3 napnál régebbi. Az ütemezett mentés soha nem kérdez: a nagy, új mappák kimaradnak, és az értesítés felsorolja őket.

**Régi mentések törlése:** alapból az **utolsó 3 mentés** marad meg, a régebbieket minden mentés után törli. Így a mentés a gép mostani állapotát tükrözi: amit a gépről törölsz, az pár mentés után a mentésből is kikopik. A **`5` Beállítások** alatt megadhatsz más számot, napi/heti/havi szabályt, vagy azt, hogy minden mentés maradjon.

**További beállítások** a `~/.config/obr/config.toml` fájlban (mind elhagyható):

```toml
large_item_gb = 1            # ennél nagyobb mappákra rákérdez, és alapból kihagyja
remind_after_days = 3        # ennyi nap után figyelmeztet
restore_notes = ["Előbb az adatbázis-konténert állítsd vissza (a saját mentéséből)."]
```

A `restore_notes` sorai minden mentéssel együtt utaznak, és a visszaállítás végén a teendőlistában jelennek meg.

---

## Billentyűk

| Billentyű | Mit csinál |
|---|---|
| `↑` `↓` | Mozgás |
| `1`–`6` | Menüpont kiválasztása |
| `Enter` | Választás. A pipás listában kategória kinyitása |
| `Space` | Pipa be / ki |
| `n` | Tovább (a pipás listákból) |
| `a` | Egy kategória összes tétele be / ki |
| `d` | Részletek panel ki / be |
| `m` / `s` / `c` | Mappa megjelölése: mindig / soha / gyorsítótár (mentéskor) |
| `v` | Legújabb vagy mentéskori verzió (git-projekt, GitHub-kiadás; visszaállításkor) |
| `p` | A mentés jelszavának cseréje a **Mentések kezelése** listában (a mentések maradnak, a helyreállító kulcs is működik) |
| `Tab` | Következő mező (űrlapokon) |
| `Esc` | Vissza |
| `Ctrl + C` | Kilépés |

Terminálból is indítható: `obr` (főmenü), `obr tui backup` (egyből mentés), `obr tui restore` (egyből visszaállítás). Az `obr status` megmondja, mikor volt az utolsó sikeres mentés.

---

## Ha valami nem stimmel

| Probléma | Megoldás |
|---|---|
| „Hibás jelszó” | Próbáld a helyreállító kulccsal. Új jelszót a **Mentések kezelése** → célhely → `p` gombbal adhatsz meg. |
| „A meghajtó nincs csatlakoztatva” | Dugd be a lemezt, várj pár másodpercet, és próbáld újra. |
| „A NAS nem engedett be” | Hibás a DSM-felhasználónév vagy -jelszó, vagy nincs jogod a megosztott mappához. |
| „A NAS nem érhető el” | Be van kapcsolva a NAS? Engedélyezted az SFTP-t a DSM-ben? |
| A visszaállítás után valami nem tetszik | Terminálban: `obr undo`. A felülírt fájlok visszakerülnek. A telepített programok maradnak; ezeket a rendszer-pillanatképből tudod visszaállítani (boot menü → Snapshots). |
| Részletek kellenek | A naplók itt vannak: `~/.local/state/obr/logs/` |

---

## Fejlesztőknek

- Részletes útmutató: [docs/HASZNALAT.md](docs/HASZNALAT.md)
- Visszaállítás részletei: [docs/RESTORE-GUIDE.md](docs/RESTORE-GUIDE.md)
- Felépítés (angolul): [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- Próbák: [docs/spike.md](docs/spike.md)

```bash
make tools      # restic + rclone forrásból → ~/.local/share/obr/bin
make install    # obr telepítése + indítók
make test       # tesztek (egységtesztek + teljes mentés→visszaállítás próba)
```
