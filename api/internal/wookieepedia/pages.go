package wookieepedia

// Pages maps each SWAPI Starship uid to its Wookieepedia article, chosen by hand: a search picks
// novels, disambiguation pages and Legends articles too often. Canon articles where they exist.
var Pages = map[string]string{
	"2":  "CR90 corvette",                                        // CR90 corvette
	"3":  "Imperial I-class Star Destroyer",                      // Star Destroyer
	"5":  "Sentinel-class landing craft",                         // Sentinel-class landing craft
	"9":  "DS-1 Orbital Battle Station",                          // Death Star
	"10": "Millennium Falcon",                                    // Millennium Falcon
	"11": "BTL Y-wing starfighter",                               // Y-wing
	"12": "T-65 X-wing starfighter",                              // X-wing
	"13": "TIE Advanced x1",                                      // TIE Advanced x1
	"15": "Executor",                                             // Executor
	"17": "GR-75 medium transport",                               // Rebel transport
	"21": "Slave I",                                              // Slave 1
	"22": "Lambda-class T-4a shuttle",                            // Imperial shuttle
	"23": "EF76 Nebulon-B escort frigate",                        // EF76 Nebulon-B escort frigate
	"27": "MC80 Liberty Type Heavy Star Cruiser",                 // Calamari Cruiser
	"28": "RZ-1 A-wing interceptor",                              // A-wing
	"29": "A/SF-01 B-wing starfighter",                           // B-wing
	"31": "Consular-class light cruiser",                         // Republic Cruiser
	"32": "Lucrehulk-class battleship",                           // Droid control ship
	"39": "N-1 starfighter",                                      // Naboo fighter
	"40": "J-type 327 Nubian royal starship",                     // Naboo Royal Starship
	"41": "Scimitar",                                             // Scimitar
	"43": "J-type diplomatic barge",                              // J-type diplomatic barge
	"47": "AA-9 Freighter-Liner",                                 // AA-9 Coruscant freighter
	"48": "Delta-7 Aethersprite-class light interceptor",         // Jedi starfighter
	"49": "H-type Nubian yacht",                                  // H-type Nubian yacht
	"52": "Acclamator-class transgalactic military assault ship", // Republic Assault ship
	"58": "Punworcca 116-class interstellar sloop",               // Solar Sailer
	"59": "Providence-class Dreadnought",                         // Trade Federation cruiser
	"61": "Theta-class T-2c shuttle",                             // Theta-class T-2c shuttle
	"63": "Venator-class Star Destroyer",                         // Republic attack cruiser
	"64": "J-type star skiff",                                    // Naboo star skiff
	"65": "Eta-2 Actis-class light interceptor",                  // Jedi Interceptor
	"66": "Aggressive ReConnaissance-170 starfighter",            // arc-170
	"68": "Munificent-class star frigate",                        // Banking clan frigte
	"74": "Belbullab-22 heavy starfighter",                       // Belbullab-22 starfighter
	"75": "Alpha-3 Nimbus-class V-wing starfighter",              // V-wing
}
