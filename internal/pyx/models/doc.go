// Package models : structures d'échange Pyxvital / Sesam-Vitale (format fil, branche IN).
// Ne dépend pas du domaine ; la traduction vers domain se fait dans internal/adapter/pyx.
//
// in_gen.go provient de definition_depuis_pyxFields (cmd/genmodels) mais ses tags
// JSON courts (acts, fac, trt...) ne correspondent pas à ce que produit le générateur
// sur les pyxFields.json disponibles : ne pas le régénérer sans vérifier le diff.
package models
