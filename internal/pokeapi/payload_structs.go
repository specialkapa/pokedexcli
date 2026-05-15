package pokeapi

// mapPayload represents the structure of the response from the pokeapi.co API
// for location areas partially decoded include only the fields we need.
type mapPayload struct {
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []area `json:"results"`
}

// area represents a location area in the pokeapi.co API response.
type area struct {
	Name string `json:"name"`
	url  string `json:"url"`
}

type explorePayload struct {
	EncounterMethodRates []explorePayloadEncounterMethodRate `json:"encounter_method_rates"`
	GameIndex            int                                 `json:"game_index"`
	Id                   int                                 `json:"id"`
	Location             explorePayloadLocation              `json:"location"`
	Name                 string                              `json:"name"`
	Names                []explorePayloadName                `json:"names"`
	PokemonEncounters    []explorePayloadpokemonEncounter    `json:"pokemon_encounters"`
}

type explorePayloadEncounterMethodRate struct {
	EncounterMethod explorePayloadEncounterMethodRateEncounterMethod `json:"encounter_method"`
	VersionDetails  []explorePayloadEncounterMethodRateVersionDetail `json:"version_details"`
}

type explorePayloadEncounterMethodRateEncounterMethod struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type explorePayloadEncounterMethodRateVersionDetail struct {
	Rate    int                                                   `json:"rate"`
	Version explorePayloadEncounterMethodRateVersionDetailVersion `json:"version"`
}

type explorePayloadEncounterMethodRateVersionDetailVersion struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type explorePayloadLocation struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type explorePayloadName struct {
	Language explorePayloadNameLanguage `json:"language"`
	Name     string                     `json:"name"`
}

type explorePayloadNameLanguage struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type explorePayloadpokemonEncounter struct {
	Pokemon        explorePayloadpokemonEncounterpokemon         `json:"pokemon"`
	VersionDetails []explorePayloadpokemonEncounterVersionDetail `json:"version_details"`
}

type explorePayloadpokemonEncounterpokemon struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type explorePayloadpokemonEncounterVersionDetail struct {
	EncounterDetails []explorePayloadpokemonEncounterVersionDetailEncounterDetail `json:"encounter_details"`
	MaxChance        int                                                          `json:"max_chance"`
	Version          explorePayloadpokemonEncounterVersionDetailVersion           `json:"version"`
}

type explorePayloadpokemonEncounterVersionDetailEncounterDetail struct {
	Chance          int                                                              `json:"chance"`
	ConditionValues []interface{}                                                    `json:"condition_values"`
	MaxLevel        int                                                              `json:"max_level"`
	Method          explorePayloadpokemonEncounterVersionDetailEncounterDetailMethod `json:"method"`
	MinLevel        int                                                              `json:"min_level"`
}

type explorePayloadpokemonEncounterVersionDetailEncounterDetailMethod struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type explorePayloadpokemonEncounterVersionDetailVersion struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Pokemon struct {
	BaseExperience int     `json:"base_experience"`
	Name           string  `json:"name"`
	Height         int     `json:"height"`
	Weight         int     `json:weight"`
	Stats          []Stats `json:"stats"`
	Types          []Types `json:"types"`
}

type Stat struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Stats struct {
	BaseStat int  `json:"base_stat"`
	Effort   int  `json:"effort"`
	Stat     Stat `json:"stat"`
}

type Type struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type Types struct {
	Slot int  `json:"slot"`
	Type Type `json:"type"`
}
