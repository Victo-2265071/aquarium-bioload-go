package main

import (
	"bufio"         // Sert à écrire et lire des fichiers externes (sans y aller bit par bit)
	"encoding/json" // Pour lire le JSON
	"fmt"           // Pour formatter en console
	"os"            // Permet d'acceder au document JSON
	"strconv"       // Pour convertir des strings
	"strings"       // Permet de manipuler la valeur des strings comme un tableau
)

type Poisson struct {
	Nom         string  `json:"nom"`
	VolumeMin 	int		`json:"volume_min"`
	ChargeBio 	int     `json:"charge_bio"`
	Temperament string  `json:"temperament"`
	Gregarite  	int     `json:"gregarite"`
	TempMin     int     `json:"temp_min"`
	TempMax     int     `json:"temp_max"`
	Salinite	string  `json:"salinite"`
}

// ***************************************************************
// Permet de charger les données des poissons à partir d'un JSON.
// ***************************************************************
func chargerData(cheminFichier string) ([]Poisson, error) {
	fichier, erreur := os.ReadFile(cheminFichier) 		// Les fonctions retournent toujours une erreur, dans ce cas-ci, elle est supposée être nil.
	if erreur != nil { 									// Si os.ReadFile retourne une erreur, on n'execute pas le reste de la lecture.
		return nil, erreur
	}
	var poissons []Poisson 								// Initialisation d'un tableau (taille non-définie : slice) de struct Poisson.
	erreur = json.Unmarshal(fichier, &poissons) 		// Unmarshal permet de transformer le JSON en objet Go.
	if erreur != nil {
		return nil, erreur
	}
	return poissons, nil 								// Si on s'est rendu jusqu'ici, le tableau de poissons est peuplé et aucune erreur n'est à relever. 
}

// ***************************************************************
// Sert à dessiner la barre de charge biologique
// ***************************************************************
func barreProgression(pourcentage int) {
	
	nbBlocs := func(pourcent int) int {					// Il est possible de faire des fonctions flechées (mais ne nécéssitent pas de flèche en Go!)
		if pourcent > 100 {
			pourcent = 100
		}
		return pourcent / 5
	}(pourcentage)

	barre := strings.Repeat("█", nbBlocs) + strings.Repeat("-", 20-nbBlocs)
	couleur := "\033[32m"								// 31 = rouge, 32 = vert, 33 = jaune, 34 = bleu, 0 = blanc (defaut)
	if pourcentage >= 70 && pourcentage < 90 {
		couleur = "\033[33m"
	} else if pourcentage >= 90 {
		couleur = "\033[31m"
	}
	
	// On peut mettre des paramètres dans des strings un peu comme quand on préparait nos requetes SQL en web
	fmt.Printf("%s[%s] %d%%\033[0m\n", couleur, barre, pourcentage) 
}


// ***************************************************************
// La porte d'entrée du programme
// ***************************************************************
func main() {
	reader := bufio.NewReader(os.Stdin)					// Explications à la page 21 du document d'analyse (Semaine 8)

	poissons, erreur := chargerData("data/poisson.json")
	if erreur != nil {
		fmt.Println("Erreur lors du chargement du cheminFichier JSON:", erreur)
		return
	}

	// *** Volume aquarium ***

	fmt.Print("Entrez le volume de votre aquarium (L): ")
	volStr, _ := reader.ReadString('\n')				// Lit l'entrée de l'utilisateur
	volume, _ := strconv.Atoi(strings.TrimSpace(volStr))// TrimSpace permet d'enlever le \n lu par ReadString. 
	
	fmt.Println(volume);

	// Convertit le String en Int

	// *** Liste des poissons ***

	fmt.Println("\nPoissons disponibles:")
	for i, poisson := range poissons {					// Pour tout les poissons du tableau :
		fmt.Printf("%d) %s (min %dL, charge %dL, tempérament: %s, groupe min: %d, temp: %d-%d°C, salinité: %s)\n",
			i+1, poisson.Nom, poisson.VolumeMin, poisson.ChargeBio, poisson.Temperament, poisson.Gregarite, poisson.TempMin, poisson.TempMax, poisson.Salinite)
	}

	fmt.Println("\nEntrez les numéros des poissons séparés par des virgules (ex: 1,3,3,2):")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)					// Enlève les caractères blancs du string (\n)
	choix := strings.Split(input, ",")

	// ***Déclaration des variables ***

	var chargeTotale int
	var temperatureChoisie string
	valide := true
	tableauPoissons := make(map[int]int)				// Ici, j'utilise un dictionnaire clé-valeur (int-int) pour spécifier le nombre d'occurence de chaque poisson
	TempMinTotal := 0
	TempMaxTotal := 100
	var saliniteChoisie string

	// *** Compter combien de fois chaque poisson est choisi (se fier au document d'analyse pour l'explication, semaine 8) ***

	for _, selection := range choix {
		index, erreur := strconv.Atoi(strings.TrimSpace(selection))
		if erreur == nil && index >= 1 && index <= len(poissons) {
			tableauPoissons[index-1]++
		} else {
			fmt.Println("Choix invalide:", selection)
			valide = false
		}
	}

	// *** Vérifier règles et afficher alertes ***

	fmt.Printf("\033[H\033[2J\n")						// Nettoie l'écran
	fmt.Printf("===================================\n")
	fmt.Printf("\033[33m⚠️  ALERTES ⚠️\033[0m\n")

	for index, quantitePoisson := range tableauPoissons {
		poisson := poissons[index]

		if volume < poisson.VolumeMin {
			fmt.Printf("- Pas assez de volume pour %s (min %dL requis)\n", poisson.Nom, poisson.VolumeMin)
			valide = false
		}

		// Tempérament
		if temperatureChoisie == "" {
			temperatureChoisie = poisson.Temperament
		} else if poisson.Temperament != temperatureChoisie {
			fmt.Printf("- Incompatibilité de tempérament entre %s (%s) et les autres (%s)\n",
				poisson.Nom, poisson.Temperament, temperatureChoisie)
			valide = false
		}

		// Groupe minimum
		if quantitePoisson < poisson.Gregarite {
			fmt.Printf("- %s est grégaire (min %d individus requis, vous avez choisi %d)\n",
				poisson.Nom, poisson.Gregarite, quantitePoisson)
			valide = false
		}

		chargeTotale += poisson.ChargeBio * quantitePoisson

		// Température
		if TempMinTotal < poisson.TempMin {
			TempMinTotal = poisson.TempMin
		}
		if TempMaxTotal > poisson.TempMax {
			TempMaxTotal = poisson.TempMax
		}

		// Salinité
		if saliniteChoisie == "" {
			saliniteChoisie = poisson.Salinite
		} else if poisson.Salinite != saliniteChoisie {
			fmt.Printf("- Incompatibilité de salinité entre %s (eau %s) et les autres poissons (eau %s)\n",
				poisson.Nom, poisson.Salinite, saliniteChoisie)
			valide = false
		}
	}

	if TempMinTotal > TempMaxTotal {
		fmt.Println("- Aucune plage de température commune pour tous les poissons choisis")
		valide = false
	}

	// *** Affichage du résultat ***
	
	pourcentage := int(float64(chargeTotale) / float64(volume) * 100)
	if pourcentage > 100 {
		valide = false
	}

	if valide {
		fmt.Printf("\033[32mAucune alerte soulevée!\033[0m\n")
	}

	fmt.Printf("===================================\n")
	fmt.Printf("\033[34mℹ️  INFORMATIONS ℹ️\033[0m\n")

	fmt.Printf("Charge biologique: %d/%dL\n", chargeTotale, volume)
	barreProgression(pourcentage)

	if TempMinTotal <= TempMaxTotal {
		fmt.Printf("Plage de température légale pour tous les poissons : %d°C - %d°C\n", TempMinTotal, TempMaxTotal)
	}

	fmt.Printf("===================================\n")

	if valide {
		fmt.Printf("\033[32m✅ Cette configuration est valide\033[0m\n")
	} else {
		fmt.Printf("\033[31m❗ Cette configuration est invalide\033[0m\n")
	}
}
