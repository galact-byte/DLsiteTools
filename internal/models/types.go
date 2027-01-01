package models

type DlsiteListQuery struct {
	Kind     string `json:"kind"`
	Site     string `json:"site"`
	Term     string `json:"term"`
	Order    string `json:"order"`
	Page     int    `json:"page"`
	Date     string `json:"date"`
	Category string `json:"category"`
	Mode     string `json:"mode"`
	Season   string `json:"season"`
}

type DlsiteAnnounceSeason struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

type DlsiteCalDay struct {
	Date     string `json:"date"`
	Day      int    `json:"day"`
	HasItems bool   `json:"hasItems"`
}

type DlsiteItem struct {
	WorkNo   string `json:"workNo"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Image    string `json:"image"`
	Maker    string `json:"maker"`
	MakerID  string `json:"makerId"`
	Price    string `json:"price"`
	Original string `json:"original"`
	Discount string `json:"discount"`
	Rating   string `json:"rating"`
	DLCount  string `json:"dlCount"`
	Release  string `json:"release"`
	WorkType string `json:"workType"`
	Age      string `json:"age"`
	Rank     int    `json:"rank"`
	OnSale   bool   `json:"onSale"`
	Site     string `json:"site"`
}

type DlsiteListResult struct {
	Kind         string                 `json:"kind"`
	Site         string                 `json:"site"`
	Term         string                 `json:"term"`
	Order        string                 `json:"order"`
	Page         int                    `json:"page"`
	Pages        int                    `json:"pages"`
	Date         string                 `json:"date"`
	Category     string                 `json:"category"`
	Mode         string                 `json:"mode"`
	Season       string                 `json:"season"`
	Month        string                 `json:"month"`
	Seasons      []DlsiteAnnounceSeason `json:"seasons"`
	PrevDate     string                 `json:"prevDate"`
	NextDate     string                 `json:"nextDate"`
	Total        int                    `json:"total"`
	Days         []DlsiteCalDay         `json:"days"`
	Items        []DlsiteItem           `json:"items"`
	CachedAt     string                 `json:"cachedAt"`
	FromCache    bool                   `json:"fromCache"`
	CacheExpired bool                   `json:"cacheExpired"`
	Warning      string                 `json:"warning"`
}

type DlsiteProductResult struct {
	WorkNo       string   `json:"workNo"`
	Name         string   `json:"name"`
	URL          string   `json:"url"`
	Image        string   `json:"image"`
	Samples      []string `json:"samples"`
	Maker        string   `json:"maker"`
	MakerID      string   `json:"makerId"`
	Price        string   `json:"price"`
	Original     string   `json:"original"`
	Discount     string   `json:"discount"`
	Rating       string   `json:"rating"`
	RateCount    string   `json:"rateCount"`
	DLCount      string   `json:"dlCount"`
	Release      string   `json:"release"`
	WorkType     string   `json:"workType"`
	Age          string   `json:"age"`
	Site         string   `json:"site"`
	Intro        string   `json:"intro"`
	Genres       []string `json:"genres"`
	VoiceBy      []string `json:"voiceBy"`
	IllustBy     []string `json:"illustBy"`
	ScenarioBy   []string `json:"scenarioBy"`
	OnSale       bool     `json:"onSale"`
	CachedAt     string   `json:"cachedAt"`
	FromCache    bool     `json:"fromCache"`
	CacheExpired bool     `json:"cacheExpired"`
	Warning      string   `json:"warning"`
}

type NetworkSettingsDTO struct {
	Enabled    bool   `json:"enabled"`
	Mode       string `json:"mode"`
	ProxyURL   string `json:"proxyUrl"`
	ProxyLabel string `json:"proxyLabel"`
	TimeoutSec int    `json:"timeoutSec"`
}

type ProxyTestResult struct {
	OK      bool   `json:"ok"`
	Proxy   string `json:"proxy"`
	Message string `json:"message"`
}

type UpdateInfo struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
	Notes     string `json:"notes"`
	URL       string `json:"url"`
}
