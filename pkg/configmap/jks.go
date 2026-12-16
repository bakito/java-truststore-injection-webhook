package configmap

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"strings"
	"time"

	"github.com/pavlo-v-chernykh/keystore-go/v4"
)

func exportCerts(pems []*pem.Block, jksPassword string, t time.Time) ([]byte, error) {
	// ordered aliases keep the generated truststore reproducible
	ks := keystore.New(keystore.WithOrderedAliases())

	for i, p := range pems {
		err := ks.SetTrustedCertificateEntry(alias(p.Bytes, i), keystore.TrustedCertificateEntry{
			CreationTime: t,
			Certificate: keystore.Certificate{
				Content: p.Bytes,
				Type:    "X.509",
			},
		})
		if err != nil {
			return nil, err
		}
	}

	var buf bytes.Buffer
	if err := ks.Store(&buf, []byte(jksPassword)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func alias(cert []byte, i int) string {
	c, err := x509.ParseCertificate(cert)
	if err != nil || c.Subject.CommonName == "" {
		return fmt.Sprintf("truststore-injector_%d", i)
	}
	// inspired by: https://github.com/kaikramer/keystore-explorer/blob/79600e0e5cb5799dfc700df0989c5ba04f3d1db1/kse/src/org/kse/crypto/x509/X509CertUtil.java#L651

	if c.Issuer.CommonName == "" || c.Subject.CommonName == c.Issuer.CommonName {
		return strings.ToLower(fmt.Sprintf("%s %d", c.Subject.CommonName, i))
	}
	return strings.ToLower(fmt.Sprintf("%s (%s) %d", c.Subject.CommonName, c.Issuer.CommonName, i))
}
