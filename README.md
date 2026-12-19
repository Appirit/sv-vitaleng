# moteur-sv

Moteur de facturation SESAM-Vitale, 100 % Go.

## Arborescence

```
cmd/vitaleng/          point d'entrée : seul endroit qui assemble les dépendances
internal/
  config/              configuration du poste et paramètres de facturation
  domain/              modèle métier pur (bénéficiaire, praticien, actes, résultat, facture)
  annex2/              données de l'annexe II : tables datées et versionnées
    tables/            fichiers des tables (embarqués, remplaçables par un répertoire externe)
  rules/               moteur de règles AM : fonction pure, ni I/O ni horloge
    beneficiary/       identification, droits AMO/AMC à la date des soins
    practitioner/      situation de facturation, secteur, mode d'exercice
    acts/              existence des codes à la date, cumuls, incompatibilités
    coverage/          exonérations, tiers payant, parcours de soins
    catalog/           assemblage de toutes les familles de règles
  pricing/             calcul des montants (base, taux, parts AMO/AMC/patient)
  svapi/               wrappers existants (SV, Cryptolib, PC/SC) : à déposer tels quels
  adapter/             traduction wrappers <-> domaine
    card/              lecture Vitale / CPS (goroutine propriétaire du lecteur)
    adri/              téléservice ADRi
    billing/           domaine -> TLV -> API SV (formatage, sécurisation)
    pyx/               format Pyxvital (pyx/models) -> domaine
  pyx/models/          structures d'échange Pyxvital (branche IN), sans dépendance
  orchestrator/        flux de facturation, sessions, ports (interfaces)
  api/                 serveur HTTP local : UI + API, même origine
                         /ui/ fragments HTMX (ui.go, bouchons dans ui_stub.go)
                         /api/ API JSON (handlers.go)
web/                   UI embarquée
  templates/           gabarits HTMX (page, zones de l'écran, sous-fenêtres)
  static/              htmx.min.js, app.js, style.css
testdata/cnda/         scénarios de non-régression
```

## Règle de dépendance

```
cmd -> api -> orchestrator -> (ports) <- adapter -> svapi
                    |
              rules, pricing -> annex2 -> domain
```

- `domain` n'importe rien.
- `rules` et `pricing` sont purs : pas d'I/O, pas d'horloge, pas de wrappers.
- `orchestrator` ne connaît que des interfaces (`ports.go`).
- `adapter` est le seul à toucher `svapi`.
- Seul `cmd/vitaleng` connaît tout le monde.

## Flux

```
Open -> ReadCards -> CheckRights (ADRi) -> UpdateInput* (consignes en temps réel)
     -> Submit (réévaluation faisant autorité -> TLV -> API SV)
```
