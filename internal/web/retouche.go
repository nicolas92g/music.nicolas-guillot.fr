package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"partitions/internal/auth"
	"partitions/internal/ia"
)

// Retouche par l'IA dans l'éditeur : une consigne courte appliquée à la
// chanson ouverte, rendue en JSON pour être montrée en différences avant
// d'être acceptée ou refusée (editor/retouche.js).

const (
	retouchMaxBytes  = 64 << 10 // texte envoyé : bien au-delà d'une chanson
	retouchMaxInstr  = 500      // caractères de la consigne
	retouchTimeout   = 120 * time.Second
	retouchParallels = 2 // retouches simultanées
	// Images jointes (photos réduites par le navigateur à 2000 pixels).
	retouchMaxImages     = 4
	retouchMaxImageBytes = 8 << 20
	retouchMaxRequest    = 20 << 20 // demande entière, images comprises
	retouchMemory        = 8 << 20  // au-delà, les images passent par le disque
	retouchUpload        = 2 * time.Minute
)

// retouchModel est un modèle proposé dans le choix de l'éditeur.
type retouchModel struct {
	ID, Name, Note string
}

// retouchModels : les modèles de la retouche, avec leur coût indicatif pour
// une chanson typique (2 000 jetons lus, 400 produits : seules les lignes
// modifiées sont rendues), d'après les prix à jour.
func (s *Server) retouchModels() []retouchModel {
	if !s.iaEnabled() {
		return nil
	}
	prices := map[string]ia.Model{}
	for _, m := range s.iaModels.List() {
		prices[m.ID] = m
	}
	out := make([]retouchModel, 0, len(ia.RetouchModels))
	for _, id := range ia.RetouchModels {
		m := prices[id]
		// « GPT Sol (dernière version) (environ 1 centime…) » : nom court.
		rm := retouchModel{ID: id, Name: strings.TrimSuffix(m.Name, " (dernière version)")}
		if id == ia.FreeModel {
			rm.Name, rm.Note = "Gratuit", "gratuit, plus lent ; le texte peut être conservé par le fournisseur"
		} else if m.Input >= 0 && m.Output >= 0 {
			cents := (2000*m.Input + 400*m.Output) / 1e6 * 100
			rm.Note = fmt.Sprintf("environ %s centime par retouche", strings.Replace(strconv.FormatFloat(cents, 'g', 1, 64), ".", ",", 1))
		}
		if rm.Name == "" {
			rm.Name = id
		}
		out = append(out, rm)
	}
	return out
}

type retouchReply struct {
	Text      string   `json:"texte,omitempty"`
	Message   string   `json:"message,omitempty"`
	Problems  []string `json:"problemes,omitempty"`
	Cost      string   `json:"cout,omitempty"`
	Error     string   `json:"erreur,omitempty"`
	Saturated bool     `json:"sature,omitempty"`
}

func (s *Server) handleRetouch(w http.ResponseWriter, r *http.Request) {
	fail := func(status int, msg string) { writeJSON(w, status, retouchReply{Error: msg}) }
	csrf, ok := s.session(r)
	if !ok {
		http.Error(w, "Connexion requise.", http.StatusForbidden)
		return
	}
	// Les photos d'un téléphone peuvent mettre du temps à arriver.
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(retouchUpload))
	r.Body = http.MaxBytesReader(w, r.Body, retouchMaxRequest)
	err := r.ParseMultipartForm(retouchMemory)
	if errors.Is(err, http.ErrNotMultipart) {
		err = r.ParseForm()
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			fail(http.StatusRequestEntityTooLarge, fmt.Sprintf("Demande trop volumineuse : %d Mio au maximum, images comprises.", retouchMaxRequest>>20))
			return
		}
		fail(http.StatusBadRequest, "Requête invalide.")
		return
	}
	if !auth.SameToken(r.PostFormValue("csrf"), csrf) {
		http.Error(w, "Jeton de formulaire invalide : rechargez la page.", http.StatusForbidden)
		return
	}
	if !s.iaEnabled() {
		fail(http.StatusNotFound, "Retouche par IA indisponible : aucune clé d'IA n'est configurée.")
		return
	}
	images, msg := retouchImages(r)
	if msg != "" {
		fail(http.StatusBadRequest, msg)
		return
	}
	text := r.PostFormValue("texte")
	instr := strings.TrimSpace(r.PostFormValue("consigne"))
	model := r.PostFormValue("modele")
	line, _ := strconv.Atoi(r.PostFormValue("ligne"))
	switch {
	case len(text) > retouchMaxBytes:
		fail(http.StatusRequestEntityTooLarge, fmt.Sprintf("Chanson trop longue pour une retouche (%d Kio au maximum).", retouchMaxBytes>>10))
		return
	case strings.TrimSpace(text) == "":
		fail(http.StatusBadRequest, "La chanson est vide.")
		return
	case !ia.RetouchInstructionOK(instr, retouchMaxInstr) && !(instr == "" && len(images) > 0):
		fail(http.StatusBadRequest, fmt.Sprintf("Écrivez une consigne (%d caractères au plus).", retouchMaxInstr))
		return
	case !slices.Contains(ia.RetouchModels, model):
		fail(http.StatusBadRequest, "Modèle non proposé pour la retouche.")
		return
	}
	select {
	case s.retouchSlots <- struct{}{}:
		defer func() { <-s.retouchSlots }()
	default:
		fail(http.StatusTooManyRequests, "Une retouche est déjà en cours : attendez qu'elle se termine.")
		return
	}
	// Le modèle gratuit peut être lent : cette route seule repousse le délai
	// d'écriture du serveur.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(retouchTimeout + 15*time.Second))
	ctx, cancel := context.WithTimeout(r.Context(), retouchTimeout)
	defer cancel()

	start := time.Now()
	res, err := ia.Retouch(ctx, s.retoucher, ia.RetouchRequest{Text: text, Instruction: instr, Line: line, Model: model, Images: images})
	if err != nil {
		var ae *ia.APIError
		switch {
		case r.Context().Err() != nil:
			s.log.Info("retouche par IA annulée", "modele", model, "duree", time.Since(start).Round(time.Millisecond))
			return // le navigateur est parti
		case errors.Is(err, context.DeadlineExceeded):
			s.log.Warn("retouche par IA trop longue", "modele", model)
			fail(http.StatusGatewayTimeout, "La retouche a pris trop de temps. Réessayez, ou choisissez un autre modèle.")
		case errors.Is(err, ia.ErrIncomplete):
			s.log.Warn("retouche par IA incomplète", "modele", model, "duree", time.Since(start).Round(time.Millisecond))
			fail(http.StatusBadGateway, "La réponse de l'IA est incomplète : une grande partie de la chanson manque. Réessayez, ou choisissez DeepSeek.")
		case errors.As(err, &ae):
			s.log.Warn("retouche par IA en échec", "modele", model, "statut", ae.Status, "detail", ae.Detail)
			writeJSON(w, http.StatusBadGateway, retouchReply{Error: ae.Message,
				Saturated: model == ia.FreeModel && ae.Status == http.StatusTooManyRequests})
		default:
			s.log.Warn("retouche par IA en échec", "modele", model, "erreur", err.Error())
			fail(http.StatusBadGateway, "Le service d'IA ne répond pas. Réessayez dans un instant.")
		}
		return
	}
	s.log.Info("retouche par IA", "modele", model, "duree", res.Duration.Round(time.Millisecond),
		"jetons", res.Tokens, "cout", res.Cost, "images", len(images), "issue", res.Outcome())
	writeJSON(w, http.StatusOK, retouchReply{Text: res.Text, Message: res.Message, Problems: res.Problems, Cost: retouchCost(res.Cost, model)})
}

// retouchImages lit les images jointes (champ « images »). Seules les
// images JPEG, PNG, WebP et GIF sont acceptées, d'après leur contenu.
func retouchImages(r *http.Request) ([]ia.Source, string) {
	if r.MultipartForm == nil {
		return nil, ""
	}
	files := r.MultipartForm.File["images"]
	if len(files) > retouchMaxImages {
		return nil, fmt.Sprintf("Trop d'images : %d au maximum.", retouchMaxImages)
	}
	var out []ia.Source
	for i, fh := range files {
		if fh.Size > retouchMaxImageBytes {
			return nil, fmt.Sprintf("Image %d trop lourde : %d Mio au maximum.", i+1, retouchMaxImageBytes>>20)
		}
		f, err := fh.Open()
		if err != nil {
			return nil, "Image illisible."
		}
		data, err := io.ReadAll(io.LimitReader(f, retouchMaxImageBytes+1))
		f.Close()
		if err != nil || len(data) == 0 {
			return nil, "Image illisible."
		}
		mime := http.DetectContentType(data)
		switch mime {
		case "image/jpeg", "image/png", "image/webp", "image/gif":
		default:
			return nil, fmt.Sprintf("Le fichier %d n'est pas une image (JPEG, PNG, WebP ou GIF).", i+1)
		}
		out = append(out, ia.Source{Name: fmt.Sprintf("image-%d", i+1), MIME: mime, Data: data})
	}
	return out, ""
}

// retouchCost : coût affiché d'une retouche.
func retouchCost(d float64, model string) string {
	if d == 0 || model == ia.FreeModel {
		return "gratuit"
	}
	return strings.Replace(fmt.Sprintf("%.4f $", d), ".", ",", 1)
}
