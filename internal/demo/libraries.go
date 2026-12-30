package demo

// libraryPlace is a library with its GeoJSON geometries in longitude and latitude, round and plan
// being empty when it has none.
type libraryPlace struct {
	name, location, area, round, plan string
}

// libraryPlaces are invented libraries, their areas side by side without overlapping.
func libraryPlaces() []libraryPlace {
	return []libraryPlace{
		{
			name:     "Bibliothèque des Tilleuls",
			location: `{"type":"Point","coordinates":[0.2592,46.5506]}`,
			area: `{"type":"Polygon","coordinates":[[[0.2263,46.5268],[0.2571,46.5224],[0.2934,46.5289],
				[0.2968,46.5537],[0.2857,46.5741],[0.2519,46.5769],[0.2241,46.5612],[0.2263,46.5268]]]}`,
			round: `{"type":"LineString","coordinates":[[0.2592,46.5506],[0.2718,46.5433],[0.2806,46.5521],
				[0.2739,46.5665],[0.2584,46.5698],[0.2437,46.5602]]}`,
			plan: `{"type":"GeometryCollection","geometries":[
				{"type":"Point","coordinates":[0.2592,46.5506]},
				{"type":"LineString","coordinates":[[0.2586,46.5501],[0.2592,46.5506]]},
				{"type":"Polygon","coordinates":[[[0.2589,46.5506],[0.2596,46.5506],[0.2596,46.551],
					[0.2589,46.551],[0.2589,46.5506]]]}]}`,
		},
		{
			name:     "Médiathèque des Trois Chênes",
			location: `{"type":"Point","coordinates":[0.3385,46.5512]}`,
			area: `{"type":"Polygon","coordinates":[
				[[0.3047,46.5251],[0.3412,46.5219],[0.3756,46.5312],[0.3761,46.5619],[0.3538,46.5757],
					[0.3166,46.5731],[0.3028,46.5484],[0.3047,46.5251]],
				[[0.3472,46.5342],[0.3455,46.5436],[0.3598,46.5451],[0.3621,46.5357],[0.3472,46.5342]]]}`,
			round: `{"type":"LineString","coordinates":[[0.3385,46.5512],[0.3264,46.5443],[0.3219,46.5347],
				[0.3342,46.5293]]}`,
		},
		{
			name:     "Bibliothèque du Vieux Lavoir",
			location: `{"type":"Point","coordinates":[0.4187,46.5534]}`,
			area: `{"type":"Polygon","coordinates":[[[0.3842,46.5307],[0.4129,46.5226],[0.4517,46.5263],
				[0.4573,46.5498],[0.4409,46.5554],[0.4481,46.5747],[0.4106,46.5772],[0.3829,46.5583],
				[0.3842,46.5307]]]}`,
		},
		{
			name:     "Médiathèque du Clos-Aubert",
			location: `{"type":"Point","coordinates":[0.5003,46.5497]}`,
			area: `{"type":"Polygon","coordinates":[[[0.4638,46.5233],[0.5079,46.5218],[0.5362,46.5385],
				[0.5327,46.5668],[0.5041,46.5762],[0.4706,46.5694],[0.4624,46.5451],[0.4638,46.5233]]]}`,
			round: `{"type":"MultiLineString","coordinates":[
				[[0.5003,46.5497],[0.5118,46.5441],[0.5224,46.5512]],
				[[0.4911,46.5586],[0.4819,46.5621],[0.4763,46.5529]]]}`,
		},
		{
			name:     "Bibliothèque de la Fontaine-Claire",
			location: `{"type":"Point","coordinates":[0.2486,46.6093]}`,
			area: `{"type":"MultiPolygon","coordinates":[
				[[[0.2274,46.5863],[0.2649,46.5841],[0.2738,46.6087],[0.2587,46.6219],[0.2311,46.6174],
					[0.2274,46.5863]]],
				[[[0.2672,46.6248],[0.2917,46.6223],[0.2971,46.6355],[0.2786,46.6389],[0.2654,46.6341],
					[0.2672,46.6248]]]]}`,
			round: `{"type":"LineString","coordinates":[[0.2486,46.6093],[0.2593,46.6128],[0.2691,46.6272],
				[0.2815,46.6311]]}`,
		},
		{
			name:     "Médiathèque de la Pierre-Levée",
			location: `{"type":"Point","coordinates":[0.3407,46.6118]}`,
			area: `{"type":"Polygon","coordinates":[[[0.3061,46.5862],[0.3384,46.5827],[0.3712,46.5904],
				[0.3768,46.6189],[0.3603,46.6361],[0.3247,46.6372],[0.3033,46.6143],[0.3061,46.5862]]]}`,
			round: `{"type":"LineString","coordinates":[[0.3407,46.6118],[0.3526,46.6052],[0.3619,46.6137],
				[0.3541,46.6268],[0.3368,46.6281]]}`,
			plan: `{"type":"GeometryCollection","geometries":[
				{"type":"Point","coordinates":[0.3407,46.6118]},
				{"type":"LineString","coordinates":[[0.3413,46.6113],[0.3407,46.6118]]},
				{"type":"Polygon","coordinates":[[[0.3403,46.6118],[0.3411,46.6118],[0.3411,46.6123],
					[0.3403,46.6123],[0.3403,46.6118]]]}]}`,
		},
		{
			name:     "Bibliothèque du Moulin Roux",
			location: `{"type":"Point","coordinates":[0.4213,46.6087]}`,
			area: `{"type":"Polygon","coordinates":[[[0.3836,46.5884],[0.4221,46.5819],[0.4558,46.5893],
				[0.4534,46.6082],[0.4579,46.6315],[0.4268,46.6367],[0.3894,46.6298],[0.3836,46.5884]]]}`,
		},
		{
			name:     "Bibliothèque des Hautes-Vignes",
			location: `{"type":"Point","coordinates":[0.4994,46.6131]}`,
			area: `{"type":"Polygon","coordinates":[[[0.4641,46.5871],[0.4927,46.5928],[0.5286,46.5834],
				[0.5371,46.6117],[0.5219,46.6359],[0.4812,46.6348],[0.4628,46.6126],[0.4641,46.5871]]]}`,
			round: `{"type":"LineString","coordinates":[[0.4994,46.6131],[0.5107,46.6048],[0.5232,46.6136],
				[0.5148,46.6257]]}`,
		},
	}
}
