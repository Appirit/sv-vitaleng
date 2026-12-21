# moteur-sv

Moteur de facturation SESAM-Vitale, 100 % Go.

## Arborescence

```
cmd/vitaleng/          point d'entrée : seul endroit qui assemble les dépendances
internal/
  config/              configuration du poste et paramètres de facturation
  domain/              modèle métier pur (bénéficiaire, praticien, actes, résultat, facture)
  (annexe II : module ../annexe2, github.com/Appirit/sv-annexe2.git)
  rules/               moteur de règles AM : fonction pure, ni I/O ni horloge
    beneficiary/       identification, droits AMO/AMC à la date des soins
    practitioner/      situation de facturation, secteur, mode d'exercice
    acts/              existence des codes à la date, cumuls, incompatibilités
    coverage/          exonérations, tiers payant, parcours de soins
    catalog/           assemblage de toutes les familles de règles
  pricing/             calcul des montants (base, taux, parts AMO/AMC/patient)
  adapter/             traduction wrappers <-> domaine
    card/              lecture Vitale / CPS (goroutine propriétaire du lecteur)
    adri/              téléservice ADRi
    billing/           domaine -> TLV -> API SV (formatage, sécurisation)
    ssv/               cycle de vie des API SSV
    cryptolib/         cycle de vie de la Cryptolib CPS (démarrée après les API SSV)
    initflag/          état d'initialisation : jamais initialisé / erreur / initialisé
    pyx/               format Pyxvital (pyx/models) -> domaine
  pyx/models/          structures d'échange Pyxvital (branche IN), sans dépendance
  pinentry/            saisie locale du code porteur CPS (fenêtre native, jamais via l'UI web)
  orchestrator/        flux de facturation, sessions, ports (interfaces)
  api/                 serveur HTTP local : UI + API, même origine
                         /ui/ fragments HTMX (ui.go, bouchons dans ui_stub.go)
                         /api/ API JSON (handlers.go)
web/                   UI embarquée
  templates/           gabarits HTMX (page, zones de l'écran, sous-fenêtres)
  static/              htmx.min.js, app.js, style.css
testdata/cnda/         scénarios de non-régression
```

## Lancement

```
vitaleng [-cwd dossier] [-nossv] [-batch fichier.bat] [-debugpin code]
```

- `-cwd` : dossier de travail, contenant `lib` et `data` (`sesam.ini`, tables).
  Par défaut `../../../testdata` s'il existe, sinon le dossier de lancement.
- `-nossv` : ne pas initialiser les API SSV au démarrage (elles restent « jamais initialisé »).
- `-batch` (par défaut `start/run-default.bat`, `-batch ""` pour aucun) : lance ce batch dès l'initialisation terminée, le serveur étant déjà à l'écoute.
  Son chemin est relatif au dossier de travail (`-cwd`), où il s'exécute aussi ; il n'est pas lancé si l'initialisation des API SSV échoue.

- `-debugpin` : **débogage uniquement**, avec une CPS de test. Ce code porteur est présenté une seule fois à la CPS
  dès l'initialisation de la Cryptolib, puis effacé ; les API SSV le réutilisent, sans saisie. La fenêtre de saisie s'ouvre
  à la lecture si la carte était absente au démarrage, si elle a été retirée depuis, ou si le code a été refusé (voir le log). Il reste visible dans la ligne de commande du processus.

## API JSON

`POST /api/cps/read` : lit la CPS insérée. Si la carte l'exige, le code porteur est demandé dans une fenêtre du poste.

- 200 : `{"holder": {...}, "situations": [...]}` : titulaire de la carte (groupe 1) et ses situations de facturation (groupe 2).
  `holder.professionCode` vient du groupe 3 ; il est omis si ce groupe n'a pas pu être lu (raison dans le log).
  `holder.serialNum` est le n° de série de la carte, sans zéros à gauche ; omis de même s'il n'a pas pu être lu
- 409 : action attendue sur la carte (absente, bloquée, sans situation de facturation, saisie annulée...), `{"error": "...", "code": "0xF001"}`
- 503 : API SSV non initialisées

`POST /api/debug/pin` : **débogage uniquement**, corps `{"pin": "1234"}`. Contrairement à `-debugpin`, le code n'est pas présenté tout de suite : il sert à la prochaine
demande de code porteur, puis il est effacé. `{"pin": ""}` l'efface sans l'utiliser.

- 204 : code enregistré ; 400 : format incorrect ; 403 : requête venant d'un autre site

`POST /api/quit` : arrête le serveur, sans corps. Les demandes en attente sont annulées (fenêtre de code porteur comprise),
les requêtes en cours se terminent, puis la Cryptolib CPS et les API SSV sont déchargées ; le processus sort avec le code 0.

- 204 : arrêt en cours ; 403 : requête venant d'un autre site

## Règle de dépendance

```
cmd -> api -> orchestrator -> (ports) <- adapter -> apissv9
                    |
              rules, pricing -> annexe2 (../annexe2), domain
```

- `domain` n'importe rien.
- `rules` et `pricing` sont purs : pas d'I/O, pas d'horloge, pas de wrappers.
- `orchestrator` ne connaît que des interfaces (`ports.go`).
- `adapter` est le seul à toucher `apissv9` (module `../apissv8`) et `cryptolibcps`.
- Seul `cmd/vitaleng` connaît tout le monde.

## Flux

```
Open -> ReadCards -> CheckRights (ADRi) -> UpdateInput* (consignes en temps réel)
     -> Submit (réévaluation faisant autorité -> TLV -> API SV)
```
