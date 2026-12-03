package fortniteapicom

import "time"

// type and rarity have same structure
type CosmeticClassification struct {
	Value        string `json:"value"`
	DisplayValue string `json:"displayValue"`
	BackendValue string `json:"backendValue"`
}
type CosmeticType = CosmeticClassification
type CosmeticRarity = CosmeticClassification

type CosmeticSeries struct {
	Value        string   `json:"value"`
	Image        string   `json:"image"`
	Colors       []string `json:"colors"`
	BackendValue string   `json:"backendValue"`
}

type CosmeticImages struct {
	Small string `json:"small"`
	Large string `json:"large"`
}

type CosmeticWideImages struct {
	Small string `json:"small"`
	Large string `json:"large"`
	Wide  string `json:"wide"`
}

type BRCosmeticSet struct {
	Value        string `json:"value"`
	Text         string `json:"text"`
	BackendValue string `json:"backendValue"`
}

type BRCosmeticIntroduction struct {
	Chapter      string `json:"chapter"`
	Season       string `json:"season"`
	Text         string `json:"text"`
	BackendValue int32  `json:"backendValue"`
}

type BRCosmeticImages struct {
	SmallIcon string              `json:"smallIcon"`
	Icon      string              `json:"icon"`
	Featured  string              `json:"featured"`
	Lego      *CosmeticWideImages `json:"lego"`
	Bean      *CosmeticImages     `json:"bean"`
	Other     map[string]string   `json:"other"`
}

type BRCosmeticVariant struct {
	Channel string                    `json:"channel"`
	Type    string                    `json:"type"`
	Options []BRCosmeticVariantOption `json:"options"`
}

type BRCosmeticVariantOption struct {
	Tag                string `json:"tag"`
	Name               string `json:"name"`
	UnlockRequirements string `json:"unlockRequirements"`
	Image              string `json:"image"`
}

type BRCosmetic struct {
	ID                     string                  `json:"id"`
	Name                   string                  `json:"name"`
	Description            string                  `json:"description"`
	ExclusiveDescription   string                  `json:"exclusiveDescription"`
	UnlockRequirements     string                  `json:"unlockRequirements"`
	CustomExclusiveCallout string                  `json:"customExclusiveCallout"`
	Type                   CosmeticType            `json:"type"`
	Rarity                 CosmeticRarity          `json:"rarity"`
	Series                 *CosmeticSeries         `json:"series"`
	Set                    *BRCosmeticSet          `json:"set"`
	Introduction           *BRCosmeticIntroduction `json:"introduction"`
	Images                 BRCosmeticImages        `json:"images"`
	Variants               []BRCosmeticVariant     `json:"variants"`
	BuiltInEmoteIDs        []string                `json:"builtInEmoteIds"`
	SearchTags             []string                `json:"searchTags"`
	GameplayTags           []string                `json:"gameplayTags"`
	MetaTags               []string                `json:"metaTags"`
	ShowcaseVideo          string                  `json:"showcaseVideo"`
	DynamicPakID           string                  `json:"dynamicPakId"`
	ItemPreviewHeroPath    string                  `json:"itemPreviewHeroPath"`
	DisplayAssetPath       string                  `json:"displayAssetPath"`
	DefinitionPath         string                  `json:"definitionPath"`
	Path                   string                  `json:"path"`
	Added                  time.Time               `json:"added"`
	ShopHistory            []time.Time             `json:"shopHistory"`
}

type TrackCosmeticDifficulty struct {
	Vocals       int32 `json:"vocals"`
	Guitar       int32 `json:"guitar"`
	Bass         int32 `json:"bass"`
	PlasticBass  int32 `json:"plasticBass"`
	Drums        int32 `json:"drums"`
	PlasticDrums int32 `json:"plasticDrums"`
}

type TrackCosmetic struct {
	ID           string                  `json:"id"`
	DevName      string                  `json:"devName"`
	Title        string                  `json:"title"`
	Artist       string                  `json:"artist"`
	Album        string                  `json:"album"`
	ReleaseYear  int32                   `json:"releaseYear"`
	BPM          int32                   `json:"bpm"`
	Duration     int32                   `json:"duration"`
	Difficulty   TrackCosmeticDifficulty `json:"difficulty"`
	GameplayTags []string                `json:"gameplayTags"`
	Genres       []string                `json:"genres"`
	AlbumArt     string                  `json:"albumArt"`
	Added        time.Time               `json:"added"`
	ShopHistory  []time.Time             `json:"shopHistory"`
}

type InstrumentCosmetic struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Description   string          `json:"description"`
	Type          CosmeticType    `json:"type"`
	Rarity        CosmeticRarity  `json:"rarity"`
	Images        CosmeticImages  `json:"images"`
	Series        *CosmeticSeries `json:"series"`
	GameplayTags  []string        `json:"gameplayTags"`
	Path          string          `json:"path"`
	ShowcaseVideo string          `json:"showcaseVideo"`
	Added         time.Time       `json:"added"`
	ShopHistory   []time.Time     `json:"shopHistory"`
}

type CarCosmetic struct {
	ID            string          `json:"id"`
	VehicleID     string          `json:"vehicleId"`
	Name          string          `json:"name"`
	Description   string          `json:"description"`
	Type          CosmeticType    `json:"type"`
	Rarity        CosmeticRarity  `json:"rarity"`
	Images        CosmeticImages  `json:"images"`
	Series        *CosmeticSeries `json:"series"`
	GameplayTags  []string        `json:"gameplayTags"`
	Path          string          `json:"path"`
	ShowcaseVideo string          `json:"showcaseVideo"`
	Added         time.Time       `json:"added"`
	ShopHistory   []time.Time     `json:"shopHistory"`
}

type LegoCosmetic struct {
	ID               string             `json:"id"`
	CosmeticID       string             `json:"cosmeticId"`
	SoundLibraryTags []string           `json:"soundLibraryTags"`
	Images           CosmeticWideImages `json:"images"`
	Path             string             `json:"path"`
	Added            time.Time          `json:"added"`
}

type LegoKitCosmetic struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Type         CosmeticType       `json:"type"`
	Series       *CosmeticSeries    `json:"series"`
	GameplayTags []string           `json:"gameplayTags"`
	Images       CosmeticWideImages `json:"images"`
	Path         string             `json:"path"`
	Added        time.Time          `json:"added"`
	ShopHistory  []time.Time        `json:"shopHistory"`
}

type BeanCosmetic struct {
	ID           string         `json:"id"`
	CosmeticID   string         `json:"cosmeticId"`
	Name         string         `json:"name"`
	Gender       string         `json:"gender"`
	GameplayTags []string       `json:"gameplayTags"`
	Images       CosmeticImages `json:"images"`
	Path         string         `json:"path"`
	Added        time.Time      `json:"added"`
}
