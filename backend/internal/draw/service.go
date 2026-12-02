package draw

import (
	"errors"
	"log"
	"os"
	"time"
	"yule/backend/internal/edition"
	"yule/backend/internal/mailer"
	"yule/backend/internal/wishlist"
)

var (
	ErrDrawNotReady = errors.New("el sorteig d'aquesta edició encara no s'ha realitzat")
)

type Mailer interface {
	SendDrawNotification(toEmail, giverName, receiverName, editionName string, budgetLimit float64, appURL string, items []mailer.EmailWishlistItem) error
	IsConfigured() bool
}

type Service struct {
	repo           *Repository
	editionService *edition.Service
	engine         *Engine
	mailer         Mailer
}

func NewService(repo *Repository, editionService *edition.Service, engine *Engine, mailer Mailer) *Service {
	return &Service{
		repo:           repo,
		editionService: editionService,
		engine:         engine,
		mailer:         mailer,
	}
}

// ExecuteDraw executa el sorteig automàtic, desa les parelles a la BBDD i envia correus.
func (s *Service) ExecuteDraw() (*DrawExecutionResponse, error) {
	currentEd, err := s.editionService.GetCurrentEdition()
	if err != nil {
		return nil, err
	}

	participants, emails, err := s.repo.GetActiveParticipantsWithEmail(currentEd.ID)
	if err != nil {
		return nil, err
	}

	if len(participants) < 3 {
		return nil, ErrTooFewParticipants
	}

	rules, err := s.repo.GetIncompatibilityRules(currentEd.ID)
	if err != nil {
		return nil, err
	}

	// Executar el motor de sorteig
	results, err := s.engine.Draw(participants, rules)
	if err != nil {
		return nil, err
	}

	// Doble verificació estricta abans de persistir: cada participant actiu ha de ser donant i receptor exactament 1 cop
	if err := ValidateAssignments(participants, rules, results); err != nil {
		log.Printf("❌ [SORTEIG AVORTAT] Fallada en la verificació de bijecció: %v", err)
		return nil, err
	}

	// Desem el resultat en una transacció (que també verifica la bijecció a PostgreSQL abans del COMMIT)
	drawnAt, err := s.repo.SaveAssignmentsTransactional(currentEd.ID, results)
	if err != nil {
		return nil, err
	}

	// Enviem les notificacions per correu a cadascun
	dispatched := s.dispatchNotifications(currentEd, participants, emails, results)

	return &DrawExecutionResponse{
		Status:            "drawn",
		DrawnAt:           drawnAt,
		ParticipantsCount: len(participants),
		EmailsDispatched:  dispatched,
	}, nil
}

// NotifyAssignments envia o reenvia els correus del sorteig actual sense refer les parelles.
func (s *Service) NotifyAssignments() (int, error) {
	currentEd, err := s.editionService.GetCurrentEdition()
	if err != nil {
		return 0, err
	}

	if currentEd.Status != "drawn" {
		return 0, ErrDrawNotReady
	}

	assignments, err := s.repo.GetEditionAssignments(currentEd.ID)
	if err != nil {
		return 0, err
	}

	// Carreguem tots els usuaris per assegurar noms i correus fins i tot si algun membre s'ha desactivat posteriorment
	allUsers, emails, err := s.repo.GetAllUsersWithEmail()
	if err != nil {
		return 0, err
	}

	dispatched := s.dispatchNotifications(currentEd, allUsers, emails, assignments)
	return dispatched, nil
}

type emailDispatchJob struct {
	toEmail      string
	giverName    string
	receiverName string
	wishes       []mailer.EmailWishlistItem
}

func (s *Service) dispatchNotifications(currentEd *edition.Edition, participants []Participant, emails map[string]string, pairs []AssignmentResult) int {
	nameByID := make(map[string]string)
	for _, p := range participants {
		nameByID[p.ID] = p.Name
	}

	baseURL := os.Getenv("APP_BASE_URL")
	if baseURL == "" {
		baseURL = "https://yule.ericzapater.cat"
	}

	wishlists, err := s.repo.GetEditionWishlists(currentEd.ID)
	if err != nil {
		log.Printf("⚠️ No s'han pogut carregar les llistes de desitjos per als correus: %v", err)
		wishlists = make(map[string][]wishlist.WishlistItem)
	}

	log.Printf("\n📨 [NOTIFICACIONS SORTEIG] Edició %s celebrada amb èxit (%d assignacions):", currentEd.Name, len(pairs))
	var jobs []emailDispatchJob
	for _, pair := range pairs {
		giverName := nameByID[pair.GiverID]
		giverEmail := emails[pair.GiverID]
		receiverName := nameByID[pair.ReceiverID]

		receiverWishes := wishlists[pair.ReceiverID]
		var emailWishes []mailer.EmailWishlistItem
		for _, w := range receiverWishes {
			emailWishes = append(emailWishes, mailer.EmailWishlistItem{
				Title:          w.Title,
				PriceEstimated: w.PriceEstimated,
				URL:            w.URL,
				ImageURL:       w.ImageURL,
				Notes:          w.Notes,
			})
		}

		log.Printf("  • A %s (%s): T'ha tocat fer el regal a %s! 🎁 (Té %d desitjos a la llista)", giverName, giverEmail, receiverName, len(emailWishes))

		if s.mailer != nil && s.mailer.IsConfigured() && giverEmail != "" {
			jobs = append(jobs, emailDispatchJob{
				toEmail:      giverEmail,
				giverName:    giverName,
				receiverName: receiverName,
				wishes:       emailWishes,
			})
		} else {
			if s.mailer == nil || !s.mailer.IsConfigured() {
				log.Printf("ℹ️ [SENSE SMTP] El servidor no té SMTP configurat. El correu per a %s no s'ha enviat.", giverEmail)
			}
		}
	}

	if len(jobs) > 0 {
		editionName := currentEd.Name
		budgetLimit := currentEd.BudgetLimit
		// Enviament seqüencial en segon pla per evitar bloquejos per límit de connexions concurrents al servidor SMTP
		go func(queue []emailDispatchJob) {
			sent := 0
			failed := 0
			for i, job := range queue {
				if i > 0 {
					time.Sleep(350 * time.Millisecond)
				}
				log.Printf("🚀 [%d/%d] Enviant correu de sorteig a %s (%s) amb %d desitjos...", i+1, len(queue), job.giverName, job.toEmail, len(job.wishes))
				if err := s.mailer.SendDrawNotification(job.toEmail, job.giverName, job.receiverName, editionName, budgetLimit, baseURL, job.wishes); err != nil {
					failed++
					log.Printf("❌ ERROR enviant correu de sorteig a %s: %v", job.toEmail, err)
				} else {
					sent++
					log.Printf("✅ Correu de sorteig enviat amb èxit a %s", job.toEmail)
				}
			}
			log.Printf("📬 [RESUM ENVIAMENT SORTEIG] Enviats: %d/%d, Errors: %d", sent, len(queue), failed)
		}(jobs)
	}

	return len(jobs)
}

// GetMyAssignment retorna el destinatari secret i la seva llista de desitjos per a l'usuari connectat.
func (s *Service) GetMyAssignment(userID string) (*AssignmentResponse, error) {
	currentEd, err := s.editionService.GetCurrentEdition()
	if err != nil {
		return nil, err
	}

	recipient, wishlist, err := s.repo.GetMyAssignment(currentEd.ID, userID)
	if err != nil {
		return nil, err
	}
	if recipient == nil {
		return nil, ErrDrawNotReady
	}

	if wishlist == nil {
		wishlist = []AssignedWishlistItem{}
	}

	return &AssignmentResponse{
		Recipient:   *recipient,
		BudgetLimit: currentEd.BudgetLimit,
		Wishlist:    wishlist,
	}, nil
}

// MarkItemPurchased actualitza si el regalador ha marcat un article com a comprat/pensat.
func (s *Service) MarkItemPurchased(userID, itemID string, isPurchased bool) error {
	return s.repo.MarkItemPurchased(userID, itemID, isPurchased)
}

// ResetDraw elimina els resultats del sorteig actiu i torna a obrir les llistes de desitjos.
func (s *Service) ResetDraw() error {
	currentEd, err := s.editionService.GetCurrentEdition()
	if err != nil {
		return err
	}
	return s.repo.ResetAssignmentsTransactional(currentEd.ID)
}

// SimulateDraw executa una simulació del sorteig en memòria sense persistir a la BBDD ni enviar correus.
func (s *Service) SimulateDraw() (*DrawSimulationResponse, error) {
	currentEd, err := s.editionService.GetCurrentEdition()
	if err != nil {
		return nil, err
	}

	participants, _, err := s.repo.GetActiveParticipantsWithEmail(currentEd.ID)
	if err != nil {
		return nil, err
	}

	rules, err := s.repo.GetIncompatibilityRules(currentEd.ID)
	if err != nil {
		return nil, err
	}

	if len(participants) < 3 {
		return &DrawSimulationResponse{
			Viable:            false,
			Message:           "Cal un mínim de 3 participants actius per fer la simulació",
			ParticipantsCount: len(participants),
			RulesCount:        len(rules),
			Pairings:          []SimulatedPair{},
		}, nil
	}

	viable, reason := s.engine.CheckViability(participants, rules)
	if !viable {
		return &DrawSimulationResponse{
			Viable:            false,
			Message:           reason,
			ParticipantsCount: len(participants),
			RulesCount:        len(rules),
			Pairings:          []SimulatedPair{},
		}, nil
	}

	results, err := s.engine.Draw(participants, rules)
	if err != nil {
		return &DrawSimulationResponse{
			Viable:            false,
			Message:           "No s'ha pogut trobar una solució viable: " + err.Error(),
			ParticipantsCount: len(participants),
			RulesCount:        len(rules),
			Pairings:          []SimulatedPair{},
		}, nil
	}

	if err := ValidateAssignments(participants, rules, results); err != nil {
		return &DrawSimulationResponse{
			Viable:            false,
			Message:           "Error de validació de bijecció: " + err.Error(),
			ParticipantsCount: len(participants),
			RulesCount:        len(rules),
			Pairings:          []SimulatedPair{},
		}, nil
	}

	nameByID := make(map[string]string)
	for _, p := range participants {
		nameByID[p.ID] = p.Name
	}

	pairings := make([]SimulatedPair, len(results))
	for i, r := range results {
		pairings[i] = SimulatedPair{
			GiverID:      r.GiverID,
			GiverName:    nameByID[r.GiverID],
			ReceiverID:   r.ReceiverID,
			ReceiverName: nameByID[r.ReceiverID],
		}
	}

	return &DrawSimulationResponse{
		Viable:            true,
		Message:           "Simulació completada amb èxit! Totes les restriccions s'han respectat al 100%.",
		ParticipantsCount: len(participants),
		RulesCount:        len(rules),
		Pairings:          pairings,
	}, nil
}


