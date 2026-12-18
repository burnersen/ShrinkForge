// ShrinkForge (https://github.com/burnersen/ShrinkForge)
// Copyright (C) 2026 burnersen
// SPDX-License-Identifier: GPL-3.0-only

package kern

import "testing"

func TestVorlaufInFlags(t *testing.T) {
	faelle := map[string]bool{
		"K__\n___\n___\n":      false, // normal: Schlüsselbild, dann gewöhnliche Bilder
		"KD_\n_D_\n_D_\nK__\n": true,  // versteckter Vorlauf (gemessen 26.09.2026)
		"":                     false,
		"K_C\n___\n":           false, // beschädigt ist nicht verworfen
	}
	for ausgabe, erwartet := range faelle {
		if bekommen := vorlaufInFlags(ausgabe); bekommen != erwartet {
			t.Errorf("%q: %v erwartet, bekommen %v", ausgabe, erwartet, bekommen)
		}
	}
}
