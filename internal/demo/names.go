package demo

// Every name here is invented: none is that of a real person or work.

func genreNames() []string {
	return []string{"Roman", "Policier", "Science-fiction", "Fantasy", "Poésie", "Théâtre",
		"Aventure", "Histoire", "Biographie", "Jeunesse", "Essai", "Nouvelles"}
}

func firstNames() []string {
	return []string{"Alice", "Bastien", "Céleste", "Damien", "Élodie", "Fabien", "Gaëlle", "Hugo", "Inès",
		"Jules", "Karine", "Loïc", "Margaux", "Nathan", "Océane", "Pierrick", "Romane", "Sacha", "Tiphaine", "Yanis"}
}

func authorNames() []string {
	return []string{"Vauclerin", "Morvanne", "Brumevent", "Cailloudor", "Ferrelune", "Grisepierre", "Hautelande",
		"Ivernaux", "Joncquille", "Lormeval", "Maubrissac", "Noirétang", "Orvallon", "Pluvinel", "Quercelaine",
		"Roncevive", "Sablonnier", "Tournebise", "Ubertane", "Valmirel", "Aubrelis", "Belmorin", "Clairgoutte",
		"Dorveaux", "Estrevan", "Fontaubert", "Givrelin", "Houlmont", "Isambray", "Jalvaire", "Kervadec",
		"Lisandre", "Montclaveau", "Nivergne", "Ombrelle", "Prévallon", "Rivesaline", "Solanges", "Trémazan", "Verlune"}
}

func readerNames() []string {
	return []string{"Alcouffe", "Besnardeau", "Charvillat", "Delmasure", "Estivalet", "Flamenchon", "Gaudrille",
		"Herbignac", "Jaubertin", "Lacombrade", "Marzolin", "Nogaret", "Oudinelle", "Pasquereau", "Quillivic",
		"Rabouillet", "Sergentine", "Tavernole", "Urbanek", "Vexillard", "Arzelier", "Bouvignies", "Corneloup",
		"Dutremble", "Ecrevisse", "Fombelle", "Gassiolet", "Hirondel", "Lantoine", "Mouchardie"}
}

func countries() []string {
	return []string{"France", "Belgique", "Suisse", "Canada", "Sénégal", "Maroc", "Luxembourg", "Haïti"}
}

// titleHeads and titleTails make one title of each pair.
func titleHeads() []string {
	return []string{"Le Jardin", "La Maison", "Le Secret", "La Route", "Le Chant", "La Nuit", "Le Carnet",
		"La Promesse", "Le Voyage", "La Mémoire", "Le Silence", "La Clé", "Le Dernier Hiver", "La Carte", "Le Phare"}
}

func titleTails() []string {
	return []string{"des brumes", "du vieux port", "aux mille lanternes", "de la falaise", "des oiseaux bleus",
		"du septième étage", "sans retour", "de l'horloger", "des marées", "sous la neige"}
}

func summaries() []string {
	return []string{
		"Une enquête patiente dans un village où chacun se tait.",
		"Deux amis traversent le pays à la recherche d'une lettre perdue.",
		"Une famille rouvre la maison fermée depuis vingt ans.",
		"Un récit d'apprentissage, entre la mer et les ateliers.",
		"Une ville étrange dont les rues changent chaque nuit.",
		"Des vies ordinaires racontées avec douceur et humour.",
	}
}
