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
    pyx/               format Pyxvital (pyx/models) -> domaine
  pyx/models/          structures d'échange Pyxvital (branche IN), sans dépendance
  pinentry/            saisie locale du code porteur CPS (fenêtre native, jamais via l'UI web)
  orchestrator/        flux de facturation sans état, ports (interfaces)
  pyxcompat/           session unique conservée entre commandes Pyxvital
  api/                 serveur HTTP local : UI + API, même origine
                         /ui/ fragments HTMX (ui.go, bouchons dans ui_stub.go)
                         /api/ API JSON sans état (handlers.go), données
                               lues scellées par jeton HMAC (seal.go)
                         /PYXVITALSHOW?<cmd> compatibilité Pyxvital (pyxcompat.go)
web/                   UI embarquée
  templates/           gabarits HTMX (page, zones de l'écran, sous-fenêtres)
  static/              htmx.min.js, app.js, style.css
testdata/cnda/         scénarios de non-régression
```

## Règle de dépendance

```
cmd -> api -> orchestrator -> (ports) <- adapter -> apissv8
         |          |
         |    rules, pricing -> annexe2 (../annexe2), domain
         |
         +-> pyxcompat -> domain
```

- `domain` n'importe rien.
- `rules` et `pricing` sont purs : pas d'I/O, pas d'horloge, pas de wrappers.
- `orchestrator` ne connaît que des interfaces (`ports.go`) et ne garde aucun état.
- Seul `pyxcompat` conserve une facture en cours, pour le protocole Pyxvital ; l'API `/api/` est sans état.
- `adapter` est le seul à toucher `apissv8` (module `../apissv8`).
- Seul `cmd/vitaleng` connaît tout le monde.

## Serveur HTTP : état et protocoles

Le serveur écoute sur `127.0.0.1:14000` et sert trois familles de routes,
toutes branchées sur le même orchestrateur.

### Qui garde l'état

L'orchestrateur ne garde aucun état : chaque opération (`ReadCPS`, `ReadVitale`,
`CheckRights`, `Evaluate`, `Submit`) reçoit tout ce dont elle a besoin.

Seule la compatibilité Pyxvital conserve une facture en cours, car le client
existant envoie ses commandes une à une et compte sur le serveur pour s'en
souvenir. L'API JSON n'a pas cette contrainte : elle reste sans état, et c'est
le client qui garde la facture en cours.

`Submit` réévalue toujours la saisie lui-même, sans se fier à une évaluation
antérieure, et refuse de facturer en cas de violation bloquante.

### Compatibilité Pyxvital : `GET /PYXVITALSHOW?<commande>`

Fichiers : `internal/api/pyxcompat.go` (commandes), `internal/pyxcompat/` (session).

- La query brute est la commande : **une lettre**, sans distinction de casse,
  suivie de **données au format libre**. Seule la première lettre est testée ;
  les données sont transmises telles quelles, sans décodage des `%`.
- Commandes reconnues (pour l'instant, chacune renvoie en texte brut la
  commande reçue en entier) :

  | Lettre | Rôle | Remplit dans la session |
  |---|---|---|
  | `p` | lecture CPS | `Situations`, puis `Input.Practitioner` |
  | `v` | lecture Vitale | `Beneficiaries`, puis `Input.Beneficiary` |
  | `a` | facturation | facture `Input` |
  | `?` | état du moteur | (lecture seule) |

  La commande `?` s'appelle `/PYXVITALSHOW??...` : le premier `?` sépare
  l'adresse de la query.
- Query vide ou lettre inconnue : `400`.
- **Session unique**, créée au premier appel avec le paramétrage du poste et
  conservée de requête en requête. Elle porte tout ce qui sert à facturer :

  | Donnée | Champ |
  |---|---|
  | paramétrage du praticien | `Input.Settings` |
  | praticien (CPS) | `Input.Practitioner` |
  | patient | `Input.Beneficiary` |
  | mutuelle | `Input.Beneficiary.AMC` |
  | actes à facturer | `Input.Acts` |
  | ADRi consulté | `RightsChecked` |

- Les commandes sont traitées **une à une** (verrou de la session) : pas deux
  lectures de carte simultanées. L'API JSON n'est pas bloquée pendant ce temps.
- `Store.Reset()` abandonne la session. **À décider :** quand l'appeler (après
  une facturation `a` réussie, par une commande dédiée, à l'insertion d'une
  autre CPS).

### API JSON sans état : `/api/`

Fichiers : `internal/api/handlers.go`, `dto.go`, `seal.go`.

| Route | Requête | Réponse |
|---|---|---|
| `POST /api/cps` | – | `{situations: [{data, token}]}` |
| `POST /api/vitale` | – | `{beneficiaries: [{data, token}]}` |
| `POST /api/rights` | `{beneficiary: token, date}` | `{data, token}` : bénéficiaire enrichi par ADRi, nouveau jeton |
| `POST /api/evaluate` | `{practitioner, beneficiary, date, acts, thirdParty}` | violations, consignes, facture calculée |
| `POST /api/submit` | idem `evaluate` | quittance |

- `practitioner` et `beneficiary` sont des **jetons**, pas des données.
- `date` (`AAAA-MM-JJ`) est la date des soins ; vide = aujourd'hui. Un acte
  sans date prend la date des soins.
- Le paramétrage vient de la configuration du poste ; le client ne peut pas le
  modifier.
- Erreurs, en JSON `{error}` : `400` requête invalide, `403` jeton refusé,
  `422` violation bloquante (`submit`), `502` échec carte, ADRi ou API SV.

#### Jetons scellés

Le client renvoie les données lues par le serveur pour évaluer ou facturer. Le
jeton garantit qu'elles viennent d'une lecture faite par ce serveur et qu'elles
n'ont pas été modifiées depuis.

```
jeton = base64url(charge JSON) "." base64url(HMAC-SHA256(clé, charge))
charge = {k: nature, e: expiration, d: données}
```

- **Seules les données contenues dans le jeton sont utilisées**, jamais une
  copie fournie par le client. Le champ `data` des réponses ne sert qu'à
  l'affichage.
- Nature `ps` (praticien) ou `benef` (bénéficiaire) : un jeton d'une nature est
  refusé pour l'autre.
- Validité : 12 h.
- Clé tirée au hasard au démarrage : **un redémarrage invalide tous les
  jetons**, il faut relire les cartes.
- Le jeton est signé, pas chiffré : le client peut lire son contenu.

### Reste à faire

- DTO dédiés pour praticien et bénéficiaire (les réponses exposent pour
  l'instant les structures du domaine).
- Protection de `/api/` (Origin stricte, jeton de page) : `guard` est vide.
- Brancher l'interface `/ui/`, encore sur ses bouchons (`ui_stub.go`).
