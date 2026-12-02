package draw_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"yule/backend/internal/draw"
)

func sampleFamily() []draw.Participant {
	return []draw.Participant{
		{ID: "p1", Name: "Pau"},
		{ID: "p2", Name: "Mònica"},
		{ID: "p3", Name: "Jordi (Avi)"},
		{ID: "p4", Name: "Carme"},
		{ID: "p5", Name: "Marc"},
		{ID: "p6", Name: "Laia"},
	}
}

// TestEngine_Draw_Derangement valida que ningú es regala mai a si mateix en 1.000 sortejos consecutius.
func TestEngine_Draw_Derangement(t *testing.T) {
	family := sampleFamily()
	engine := draw.NewEngine()

	for i := 0; i < 1000; i++ {
		res, err := engine.Draw(family, nil)
		if err != nil {
			t.Fatalf("Iteració %d: error inesperat: %v", i, err)
		}

		if len(res) != len(family) {
			t.Fatalf("Iteració %d: esperava %d assignacions, n'he rebut %d", i, len(family), len(res))
		}

		for _, pair := range res {
			if pair.GiverID == pair.ReceiverID {
				t.Fatalf("ERROR CRÍTIC: Auto-assignació detectada a la iteració %d per al membre %s", i, pair.GiverID)
			}
		}
	}
}

// TestEngine_Draw_Incompatibilities valida que les regles d'exclusió es compleixen al 100% en 1.000 sortejos.
func TestEngine_Draw_Incompatibilities(t *testing.T) {
	family := sampleFamily()
	rules := []draw.IncompatibilityRule{
		// Parella Jordi <-> Mònica (mútua)
		{GiverID: "p3", ReceiverID: "p2"},
		{GiverID: "p2", ReceiverID: "p3"},
		// Exclusió unidireccional Pau -> Carme
		{GiverID: "p1", ReceiverID: "p4"},
	}

	engine := draw.NewEngine()

	for i := 0; i < 1000; i++ {
		res, err := engine.Draw(family, rules)
		if err != nil {
			t.Fatalf("Iteració %d: no ha trobat solució: %v", i, err)
		}

		for _, pair := range res {
			if pair.GiverID == pair.ReceiverID {
				t.Fatalf("Iteració %d: auto-assignació trobada per a %s", i, pair.GiverID)
			}

			// Validar Jordi -> Mònica
			if pair.GiverID == "p3" && pair.ReceiverID == "p2" {
				t.Fatalf("Iteració %d: violació de regla! Jordi ha estat assignat a regalar a Mònica", i)
			}
			// Validar Mònica -> Jordi
			if pair.GiverID == "p2" && pair.ReceiverID == "p3" {
				t.Fatalf("Iteració %d: violació de regla! Mònica ha estat assignada a regalar a Jordi", i)
			}
			// Validar Pau -> Carme
			if pair.GiverID == "p1" && pair.ReceiverID == "p4" {
				t.Fatalf("Iteració %d: violació de regla! Pau ha estat assignat a regalar a Carme", i)
			}
		}
	}
}

// TestEngine_Draw_Bijective comprova que cada participant regala exactament a 1 i rep exactament d'1.
func TestEngine_Draw_Bijective(t *testing.T) {
	family := sampleFamily()
	engine := draw.NewEngine()

	res, err := engine.Draw(family, nil)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	giverCount := make(map[string]int)
	receiverCount := make(map[string]int)

	for _, pair := range res {
		giverCount[pair.GiverID]++
		receiverCount[pair.ReceiverID]++
	}

	for _, p := range family {
		if giverCount[p.ID] != 1 {
			t.Errorf("Membre %s té %d donacions (ha de ser exactament 1)", p.ID, giverCount[p.ID])
		}
		if receiverCount[p.ID] != 1 {
			t.Errorf("Membre %s rep %d regals (ha de ser exactament 1)", p.ID, receiverCount[p.ID])
		}
	}
}

// TestEngine_Draw_RandomnessDistribution comprova que les assignacions són diverses i no repetitives.
func TestEngine_Draw_RandomnessDistribution(t *testing.T) {
	family := sampleFamily()
	engine := draw.NewEngine()

	// Comptem quantes vegades p1 regala a cada altre membre en 500 sortejos
	counts := make(map[string]int)
	totalDraws := 500

	for i := 0; i < totalDraws; i++ {
		res, err := engine.Draw(family, nil)
		if err != nil {
			t.Fatalf("Error en sorteig: %v", err)
		}

		for _, pair := range res {
			if pair.GiverID == "p1" {
				counts[pair.ReceiverID]++
			}
		}
	}

	// Com que hi ha 5 possibles receptors (p2, p3, p4, p5, p6), cadascun hauria de rebre ~20% (100 cops)
	for _, p := range family {
		if p.ID == "p1" {
			continue
		}
		c := counts[p.ID]
		if c == 0 {
			t.Errorf("Distribució sospitosa: p1 mai ha regalat a %s en %d intents", p.ID, totalDraws)
		}
	}
}

// TestEngine_CheckViability_Deadlock valida que es detecta correctament un cas impossible.
func TestEngine_CheckViability_Deadlock(t *testing.T) {
	family := []draw.Participant{
		{ID: "p1", Name: "Pau"},
		{ID: "p2", Name: "Mònica"},
		{ID: "p3", Name: "Jordi"},
	}

	// Si Pau no pot regalar a Mònica ni a Jordi, Pau no té cap receptor possible
	impossibleRules := []draw.IncompatibilityRule{
		{GiverID: "p1", ReceiverID: "p2"},
		{GiverID: "p1", ReceiverID: "p3"},
	}

	engine := draw.NewEngine()
	viable, reason := engine.CheckViability(family, impossibleRules)

	if viable {
		t.Fatalf("S'esperava viable=false per a regles impossibles, però ha retornat true!")
	}
	if reason == "" {
		t.Fatalf("S'esperava un motiu d'inviabilitat explicatiu")
	}

	// I l'execució directa de Draw també ha de retornar error
	_, err := engine.Draw(family, impossibleRules)
	if err == nil {
		t.Fatalf("Draw hauria de retornar error quan és inviable!")
	}
}

// TestEngine_TooFewParticipants comprova que menys de 3 participants no es permet.
func TestEngine_TooFewParticipants(t *testing.T) {
	twoPeople := []draw.Participant{
		{ID: "p1", Name: "Pau"},
		{ID: "p2", Name: "Mònica"},
	}

	engine := draw.NewEngine()
	viable, _ := engine.CheckViability(twoPeople, nil)
	if viable {
		t.Errorf("2 persones no haurien de ser viables per a un amic invisible")
	}

	_, err := engine.Draw(twoPeople, nil)
	if err != draw.ErrTooFewParticipants {
		t.Errorf("Esperava ErrTooFewParticipants, obtingut: %v", err)
	}
}

// TestValidateAssignments_CatchesAllViolations comprova que ValidateAssignments rebutja qualsevol trencament de la bijecció.
func TestValidateAssignments_CatchesAllViolations(t *testing.T) {
	participants := []draw.Participant{
		{ID: "p1", Name: "Anna"},
		{ID: "p2", Name: "Bernat"},
		{ID: "p3", Name: "Clara"},
		{ID: "p4", Name: "David"},
	}
	rules := []draw.IncompatibilityRule{
		{GiverID: "p1", ReceiverID: "p2"},
	}

	// 1. Cas vàlid: tothom dona 1 i rep 1
	valid := []draw.AssignmentResult{
		{GiverID: "p1", ReceiverID: "p3"},
		{GiverID: "p2", ReceiverID: "p4"},
		{GiverID: "p3", ReceiverID: "p2"},
		{GiverID: "p4", ReceiverID: "p1"},
	}
	if err := draw.ValidateAssignments(participants, rules, valid); err != nil {
		t.Fatalf("Un resultat vàlid no hauria de fallar: %v", err)
	}

	// 2. Falta un participant (només 3 assignacions per a 4 membres)
	missingMember := []draw.AssignmentResult{
		{GiverID: "p1", ReceiverID: "p3"},
		{GiverID: "p2", ReceiverID: "p1"},
		{GiverID: "p3", ReceiverID: "p2"},
	}
	if err := draw.ValidateAssignments(participants, rules, missingMember); !errors.Is(err, draw.ErrInvalidAssignment) {
		t.Errorf("Hauria de fallar per membre omès, obtingut: %v", err)
	}

	// 3. Un membre no és receptor (p4 no rep regal, p1 en rep 2)
	missingReceiver := []draw.AssignmentResult{
		{GiverID: "p1", ReceiverID: "p3"},
		{GiverID: "p2", ReceiverID: "p1"},
		{GiverID: "p3", ReceiverID: "p2"},
		{GiverID: "p4", ReceiverID: "p1"},
	}
	if err := draw.ValidateAssignments(participants, rules, missingReceiver); !errors.Is(err, draw.ErrInvalidAssignment) {
		t.Errorf("Hauria de fallar quan un membre no és receptor, obtingut: %v", err)
	}

	// 4. Un membre no és donant (p4 no regala, p1 regala 2 cops)
	missingGiver := []draw.AssignmentResult{
		{GiverID: "p1", ReceiverID: "p3"},
		{GiverID: "p1", ReceiverID: "p4"},
		{GiverID: "p2", ReceiverID: "p1"},
		{GiverID: "p3", ReceiverID: "p2"},
	}
	if err := draw.ValidateAssignments(participants, rules, missingGiver); !errors.Is(err, draw.ErrInvalidAssignment) {
		t.Errorf("Hauria de fallar quan un membre no és donant, obtingut: %v", err)
	}

	// 5. Auto-assignació
	selfGift := []draw.AssignmentResult{
		{GiverID: "p1", ReceiverID: "p3"},
		{GiverID: "p2", ReceiverID: "p2"},
		{GiverID: "p3", ReceiverID: "p4"},
		{GiverID: "p4", ReceiverID: "p1"},
	}
	if err := draw.ValidateAssignments(participants, rules, selfGift); !errors.Is(err, draw.ErrInvalidAssignment) {
		t.Errorf("Hauria de fallar per auto-assignació, obtingut: %v", err)
	}

	// 6. Violació d'incompatibilitat (p1 -> p2)
	ruleBroken := []draw.AssignmentResult{
		{GiverID: "p1", ReceiverID: "p2"},
		{GiverID: "p2", ReceiverID: "p3"},
		{GiverID: "p3", ReceiverID: "p4"},
		{GiverID: "p4", ReceiverID: "p1"},
	}
	if err := draw.ValidateAssignments(participants, rules, ruleBroken); !errors.Is(err, draw.ErrInvalidAssignment) {
		t.Errorf("Hauria de fallar per violació d'incompatibilitat, obtingut: %v", err)
	}

	// 7. Participants duplicats a l'entrada
	dupParticipants := append([]draw.Participant{}, participants...)
	dupParticipants = append(dupParticipants, draw.Participant{ID: "p1", Name: "Anna duplicada"})
	engine := draw.NewEngine()
	if _, err := engine.Draw(dupParticipants, nil); !errors.Is(err, draw.ErrDuplicateParticipant) {
		t.Errorf("Draw hauria de rebutjar participants duplicats, obtingut: %v", err)
	}
}

// TestEngine_Draw_AllMembersGiverAndReceiver_VariousSizes verifica bijecció completa en diferents mides de família i regles complexes.
func TestEngine_Draw_AllMembersGiverAndReceiver_VariousSizes(t *testing.T) {
	engine := draw.NewEngine()

	for _, size := range []int{3, 4, 5, 6, 7, 8, 10, 12} {
		participants := make([]draw.Participant, size)
		for i := 0; i < size; i++ {
			participants[i] = draw.Participant{
				ID:   fmt.Sprintf("user-%d", i),
				Name: fmt.Sprintf("Familiar %d", i),
			}
		}

		// Afegir parelles mútuament incompatibles (0<->1, 2<->3, etc.) sempre que sigui viable (size >= 4)
		var rules []draw.IncompatibilityRule
		if size >= 4 {
			for i := 0; i+1 < size; i += 2 {
				rules = append(rules,
					draw.IncompatibilityRule{GiverID: participants[i].ID, ReceiverID: participants[i+1].ID},
					draw.IncompatibilityRule{GiverID: participants[i+1].ID, ReceiverID: participants[i].ID},
				)
			}
		}

		for iter := 0; iter < 200; iter++ {
			res, err := engine.Draw(participants, rules)
			if err != nil {
				t.Fatalf("Mida %d, iteració %d: error inesperat: %v", size, iter, err)
			}
			if err := draw.ValidateAssignments(participants, rules, res); err != nil {
				t.Fatalf("Mida %d, iteració %d: bijecció trencada: %v", size, iter, err)
			}
		}
	}
}

// TestEngine_Draw_ConcurrentSafety valida que crides simultànies al motor no causen data races ni corrompen el sorteig.
func TestEngine_Draw_ConcurrentSafety(t *testing.T) {
	family := sampleFamily()
	rules := []draw.IncompatibilityRule{
		{GiverID: "p1", ReceiverID: "p2"},
		{GiverID: "p2", ReceiverID: "p1"},
		{GiverID: "p3", ReceiverID: "p4"},
		{GiverID: "p4", ReceiverID: "p3"},
	}
	engine := draw.NewEngine()

	var wg sync.WaitGroup
	errCh := make(chan error, 20*50)

	for g := 0; g < 20; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				res, err := engine.Draw(family, rules)
				if err != nil {
					errCh <- err
					return
				}
				if err := draw.ValidateAssignments(family, rules, res); err != nil {
					errCh <- err
					return
				}
			}
		}()
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("Error en execució concurrent: %v", err)
	}
}
