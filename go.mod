module vitaleng

go 1.27.5

require (
	github.com/Appirit/sv-annexe2.git v0.0.0
	github.com/Appirit/sv-apissv8.git v0.0.0
	github.com/Appirit/sv-ssvutils.git v0.0.3
)

// Modules locaux : annexe 2 (lecture du JSON a2json) et dictionnaire SESAM-Vitale (ssvutils/dico)
replace (
	github.com/Appirit/sv-annexe2.git => ../annexe2
	github.com/Appirit/sv-apissv8.git => ../apissv8
	github.com/Appirit/sv-cryptolibcps.git => ../cryptolibcps
	github.com/Appirit/sv-ssvutils.git => ../ssvutils
	github.com/Appirit/sv-testdata => ../testdata
)
