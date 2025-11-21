package passwords

var allowedSites = map[string]struct{}{
	"instagram":  {},
	"facebook":   {},
	"twitter":    {},
	"snapchat":   {},
	"github":     {},
	"google":     {},
	"tiktok":     {},
	"letterboxd": {},
	"netflix":    {},
	"apple":      {},
	"hbo":        {},
}

func IsAllowedSite(site string) bool {
	_, ok := allowedSites[site]
	return ok
}

func AllowedSites() []string {
	sites := []string{}
	for k, _ := range allowedSites {
		sites = append(sites, k)
	}
	return sites
}
