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

| Route | Rôle |
|---|---|
| `POST /api/cps/read` | lit la CPS, hors session |
| `POST /api/vitale/read` | lit la Vitale, hors session |
| `POST /api/vitale/serial` | lit le seul n° de série de la Vitale du lecteur |
| `POST /api/sessions` | ouvre une session de facturation |
| `POST /api/sessions/{id}/cards` | lit CPS et Vitale dans la session |
| `PUT /api/sessions/{id}/selection` | choisit le bénéficiaire et la situation |
| `DELETE /api/sessions/{id}` | ferme la session et oublie ses données |
| `POST /api/debug/pin` | débogage : code porteur de la prochaine demande |
| `POST /api/debug/virtuelle` | débogage : carte Vitale virtuelle |
| `POST /api/quit` | arrête le serveur |

Routes déclarées mais encore vides (elles répondent 200 sans rien faire) : `POST /api/sessions/{id}/rights`, `PUT /api/sessions/{id}/input`, `POST /api/sessions/{id}/submit`.

`POST /api/cps/read` : lit la CPS insérée. Si la carte l'exige, le code porteur est demandé dans une fenêtre du poste.

- 200 : `{"holder": {...}, "situations": [...]}` : titulaire de la carte (groupe 1) et ses situations de facturation (groupe 2).
  `holder.professionCode` vient du groupe 3 ; il est omis si ce groupe n'a pas pu être lu (raison dans le log).
  `holder.serialNum` est le n° de série de la carte, sans zéros à gauche ; omis de même s'il n'a pas pu être lu
- 409 : action attendue sur la carte (absente, bloquée, sans situation de facturation, saisie annulée...), `{"error": "...", "code": "0xF001"}`
- 503 : API SSV non initialisées

`POST /api/vitale/read` : lit la carte Vitale insérée, ou la carte virtuelle (voir `/api/debug/virtuelle`), sans corps.
Le code porteur de la CPS est demandé comme pour `/api/cps/read`.

- 200 : `{"card": {...}, "beneficiaries": [...]}` : carte et assuré (groupe 101), puis les bénéficiaires (groupe 104) avec leurs droits AMO,
  couvertures, mutuelle et complémentaire (groupes 105 à 109). Ce sont les données inscrites sur la carte :
  l'ouverture des droits à une date donnée n'est pas calculée. Les champs sont décrits dans `internal/api/vitale_dto.go`
- 403 : requête venant d'un autre site ; 409 : action attendue sur une carte ; 500 : contenu illisible ; 503 : API SSV non initialisées

`POST /api/vitale/serial` : lit le seul n° de série de la carte Vitale insérée, sans corps ni code porteur.
**La carte virtuelle est ignorée** : les API SSV lisent ici toujours la carte du lecteur. Pour une carte virtuelle, utiliser `card.serialNum` de `/api/vitale/read`.

- 200 : `{"serialNum": "467129354"}`, sans zéros à gauche
- 403 : requête venant d'un autre site ; 409 : carte absente ou illisible ; 503 : API SSV non initialisées

`POST /api/sessions` : ouvre une session de facturation, sans corps. 201 : `{"id": "..."}`.
Une session reste en mémoire, avec les données du patient, jusqu'à sa fermeture ou l'arrêt du serveur.

`POST /api/sessions/{id}/cards` : lit la CPS puis la Vitale et les garde dans la session, sans corps.
Une nouvelle lecture remplace les cartes et la sélection ; si elle échoue, la session est inchangée.

- 200 : `{"cps": {...}, "vitale": {...}, "selection": {...}}` : mêmes contenus que `/api/cps/read` et `/api/vitale/read`, puis la sélection.
  Un bénéficiaire ou une situation unique est choisi d'office
- 404 : session inconnue ; 409, 500, 503 : comme pour les lectures hors session

`PUT /api/sessions/{id}/selection` : corps `{"beneficiary": 2, "situation": 1}`. `beneficiary` est le `rang` du bénéficiaire ;
`situation` est le `situationNum` de la CPS (champ 2.1), et non la position dans la liste. Un champ omis garde le choix précédent.

- 200 : `{"beneficiary": {...}, "situation": {...}}` : choix en cours, `null` s'il n'est pas encore fait
- 400 : corps incorrect ou numéro absent de la carte, la sélection est inchangée ; 404 : session inconnue ; 409 : cartes pas encore lues

`DELETE /api/sessions/{id}` : ferme la session et oublie ses données. 204 : fermée ; 404 : session inconnue.

Toutes les routes `/api/sessions` ci-dessus répondent 403 à une requête venant d'un autre site.

`POST /api/debug/pin` : **débogage uniquement**, corps `{"pin": "1234"}`. Contrairement à `-debugpin`, le code n'est pas présenté tout de suite : il sert à la prochaine
demande de code porteur, puis il est effacé. `{"pin": ""}` l'efface sans l'utiliser.

- 204 : code enregistré ; 400 : format incorrect ; 403 : requête venant d'un autre site

`POST /api/debug/virtuelle` : **débogage uniquement**, corps `{"name": "0115.in"}`. Désigne la carte Vitale virtuelle dans le `sesam.ini` (`data/sesam.ini`) :
la section ci-dessous est créée, ou remplacée si elle existe ; le reste du fichier est conservé. La carte doit exister dans le `RepertoireTravail` du `sesam.ini` (`data/simu`) ;
en cas d'erreur, le `sesam.ini` n'est pas modifié.

```ini
[Testssv]
Numerofichiervitale=1
Nomfichiervitale1=0115.in
```

- 204 : section écrite ; 400 : nom incorrect (nom de fichier simple, sans chemin ni accent) ; 403 : requête venant d'un autre site ; 404 : carte inexistante ; 500 : `sesam.ini` absent ou non modifiable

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
