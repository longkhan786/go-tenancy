package resolvers

import (
	"errors"
	"net/http"
	"strings"
)

type DomainResolver struct {
	CentralDomain string
}

func NewDomainResolver(centralDomain string) *DomainResolver {
	return &DomainResolver{
		CentralDomain: centralDomain,
	}
}

func (d *DomainResolver) Resolve(r *http.Request) (string, error) {

	host := r.Host
	if strings.Contains(host, ":") {
		host = strings.Split(host, ":")[0]
	}

	if d.CentralDomain == "" {
		return host, nil
	}

	if strings.HasSuffix(host, "."+d.CentralDomain) {
		subdomain := strings.TrimSuffix(host, "."+d.CentralDomain)
		return subdomain, nil
	}

	if host == d.CentralDomain {
		return "", errors.New("central domain requested")
	}

	return host, nil
}
