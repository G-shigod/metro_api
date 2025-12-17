package models

type Metro struct {
	Station    string `json:"station"`
	ToBaurzhan string `json:"to_baurzhan"`
	ToRayimbek string `json:"to_rayimbek"`
}

type Request struct {
	Station string `json:"station"`
}

type Response struct {
	Station    string `json:"station"`
	ToBaurzhan string `json:"to_baurzhan"`
	ToRayimbek string `json:"to_rayimbek"`
}

var StationCodes = map[string]string{
	"Raiymbek Batyr":         "RMBK",
	"Zhibek Zholy":           "JZHY",
	"Almaly":                 "ALM",
	"Abay":                   "ABAY",
	"Baikonur":               "BAIK",
	"Mukhtar Auezov Theater": "TAU",
	"Alatau":                 "ALA",
	"Sairan":                 "SAIR",
	"Moscow":                 "MSK",
	"Saryarka":               "SA",
	"Baurzhan Momyshuly":     "BMMY",
}
