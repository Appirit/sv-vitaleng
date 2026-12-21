module vitaleng

go 1.27.5

require (
	github.com/Appirit/sv-annexe2.git v0.0.0
	github.com/Appirit/sv-apissv9.git v0.0.1
	github.com/Appirit/sv-cryptolibcps.git v0.0.2
	github.com/Appirit/sv-ssvutils.git v0.0.3
)

require github.com/miekg/pkcs11 v1.1.1 // indirect

// Modules locaux : annexe 2 (lecture du JSON a2json) et dictionnaire SESAM-Vitale (ssvutils/dico)
replace (
	github.com/Appirit/sv-annexe2.git => ../annexe2
	github.com/Appirit/sv-apissv9.git => ../apissv9
	github.com/Appirit/sv-cryptolibcps.git => ../cryptolibcps
	github.com/Appirit/sv-ssvutils.git => ../ssvutils
	github.com/Appirit/sv-testdata => ../testdata
)
