package pki

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	CAValidity   = 5 * 365 * 24 * time.Hour
	LeafValidity = 397 * 24 * time.Hour
)

type Bundle struct {
	Cert *x509.Certificate
	Key  *ecdsa.PrivateKey
}

func NewCA(subject pkix.Name) (*Bundle, error) {
	return issue(nil, &x509.Certificate{
		Subject:               subject,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLenZero:        true,
	}, CAValidity)
}

func (ca *Bundle) IssueServer(hosts []string) (*Bundle, error) {
	if len(hosts) == 0 {
		return nil, errors.New("no hosts for server certificate")
	}
	return issue(ca, &x509.Certificate{
		Subject:               pkix.Name{CommonName: hosts[0]},
		DNSNames:              hosts,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}, LeafValidity)
}

func (ca *Bundle) IssueClient(subject pkix.Name) (*Bundle, error) {
	return issue(ca, &x509.Certificate{
		Subject:               subject,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}, LeafValidity)
}

func issue(parent *Bundle, tmpl *x509.Certificate, validity time.Duration) (*Bundle, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate key: %w", err)
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, fmt.Errorf("generate serial: %w", err)
	}
	now := time.Now()
	tmpl.SerialNumber = serial
	tmpl.NotBefore = now.Add(-5 * time.Minute)
	tmpl.NotAfter = now.Add(validity)

	signerCert, signerKey := tmpl, key
	if parent != nil {
		signerCert, signerKey = parent.Cert, parent.Key
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, signerCert, key.Public(), signerKey)
	if err != nil {
		return nil, fmt.Errorf("sign certificate %q: %w", tmpl.Subject.CommonName, err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	return &Bundle{Cert: cert, Key: key}, nil
}

func (b *Bundle) Save(dir, name string) error {
	keyDER, err := x509.MarshalECPrivateKey(b.Key)
	if err != nil {
		return fmt.Errorf("marshal key: %w", err)
	}
	if err := writePEM(filepath.Join(dir, name+".key"), "EC PRIVATE KEY", keyDER, 0o600); err != nil {
		return err
	}
	return writePEM(filepath.Join(dir, name+".crt"), "CERTIFICATE", b.Cert.Raw, 0o644)
}

func Load(dir, name string) (*Bundle, error) {
	certPEM, err := os.ReadFile(filepath.Join(dir, name+".crt"))
	if err != nil {
		return nil, err
	}
	keyPEM, err := os.ReadFile(filepath.Join(dir, name+".key"))
	if err != nil {
		return nil, err
	}
	cb, _ := pem.Decode(certPEM)
	kb, _ := pem.Decode(keyPEM)
	if cb == nil || kb == nil {
		return nil, fmt.Errorf("%s: invalid PEM", name)
	}
	cert, err := x509.ParseCertificate(cb.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%s.crt: %w", name, err)
	}
	key, err := x509.ParseECPrivateKey(kb.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%s.key: %w", name, err)
	}
	return &Bundle{Cert: cert, Key: key}, nil
}

func (b *Bundle) Describe() string {
	sum := sha256.Sum256(b.Cert.Raw)
	var sb strings.Builder
	fmt.Fprintf(&sb, "  subject:  %s\n", b.Cert.Subject)
	fmt.Fprintf(&sb, "  issuer:   %s\n", b.Cert.Issuer)
	if len(b.Cert.DNSNames) > 0 {
		fmt.Fprintf(&sb, "  dns:      %s\n", strings.Join(b.Cert.DNSNames, ", "))
	}
	fmt.Fprintf(&sb, "  valid to: %s\n", b.Cert.NotAfter.Format(time.DateOnly))
	fmt.Fprintf(&sb, "  sha256:   %s\n", strings.ToUpper(hex.EncodeToString(sum[:])))
	return sb.String()
}

func writePEM(path, typ string, der []byte, perm os.FileMode) error {
	data := pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der})
	if err := os.WriteFile(path, data, perm); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
