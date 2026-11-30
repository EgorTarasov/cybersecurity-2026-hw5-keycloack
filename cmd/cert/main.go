package main

import (
	"crypto/x509/pkix"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"hw-5/internal/pki"
)

const (
	serverCAName = "server-ca"
	clientCAName = "client-ca"
	serverName   = "server"
	clientName   = "client"

	defaultHosts = "tainik.test,api.tainik.test,auth.tainik.test"
)

const usage = `cert — выпуск сертификатов для nginx с mTLS

  cert init    [--dir certs] [--hosts h1,h2] [--client-cn student] [--force]
               два CA (серверный и клиентский), сертификат nginx и клиентский сертификат;
               если файлы уже есть, ничего не делает
  cert client  --cn alice [--dir certs]
               ещё один клиентский сертификат от того же клиентского CA
  cert install [--dir certs] [--name client]
               macOS: добавить серверный CA в доверенные и импортировать клиентский ключ
               и сертификат в Связку ключей
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "init":
		err = runInit(os.Args[2:])
	case "client":
		err = runClient(os.Args[2:])
	case "install":
		err = runInstall(os.Args[2:])
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "неизвестная команда %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ошибка:", err)
		os.Exit(1)
	}
}

func runInit(args []string) error {
	f := flag.NewFlagSet("init", flag.ExitOnError)
	dir := f.String("dir", "certs", "каталог для сертификатов")
	hosts := f.String("hosts", defaultHosts, "DNS-имена сервера через запятую")
	clientCN := f.String("client-cn", "student", "CN клиентского сертификата")
	force := f.Bool("force", false, "перевыпустить, даже если файлы уже есть")
	_ = f.Parse(args)

	if !*force && allExist(*dir, serverCAName+".crt", clientCAName+".crt", serverName+".crt", serverName+".key", clientName+".crt", clientName+".key") {
		fmt.Printf("сертификаты уже есть в %s, пропускаю (--force — перевыпустить)\n", *dir)
		return nil
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		return err
	}

	serverCA, err := pki.NewCA(pkix.Name{Organization: []string{"Tainik"}, CommonName: "Tainik Server CA"})
	if err != nil {
		return err
	}
	clientCA, err := pki.NewCA(pkix.Name{Organization: []string{"Tainik"}, CommonName: "Tainik Client CA"})
	if err != nil {
		return err
	}
	server, err := serverCA.IssueServer(splitHosts(*hosts))
	if err != nil {
		return err
	}
	for name, b := range map[string]*pki.Bundle{serverCAName: serverCA, clientCAName: clientCA, serverName: server} {
		if err := b.Save(*dir, name); err != nil {
			return err
		}
	}

	fmt.Printf("серверный CA (%s.crt):\n%s", serverCAName, serverCA.Describe())
	fmt.Printf("клиентский CA (%s.crt):\n%s", clientCAName, clientCA.Describe())
	fmt.Printf("сертификат nginx (%s.crt):\n%s", serverName, server.Describe())
	return issueClient(*dir, clientCA, *clientCN, clientName)
}

func runClient(args []string) error {
	f := flag.NewFlagSet("client", flag.ExitOnError)
	dir := f.String("dir", "certs", "каталог с клиентским CA")
	cn := f.String("cn", "", "CN нового клиентского сертификата")
	_ = f.Parse(args)
	if *cn == "" {
		return errors.New("укажите --cn")
	}
	clientCA, err := pki.Load(*dir, clientCAName)
	if err != nil {
		return fmt.Errorf("клиентский CA не найден, сначала выполните `cert init`: %w", err)
	}
	return issueClient(*dir, clientCA, *cn, clientName+"-"+*cn)
}

func issueClient(dir string, ca *pki.Bundle, cn, name string) error {
	client, err := ca.IssueClient(pkix.Name{
		Country:            []string{"RU"},
		Organization:       []string{"Tainik"},
		OrganizationalUnit: []string{"Students"},
		CommonName:         cn,
	})
	if err != nil {
		return err
	}
	if err := client.Save(dir, name); err != nil {
		return err
	}
	fmt.Printf("клиентский сертификат (%s.crt, %s.key):\n%s", name, name, client.Describe())
	return nil
}

func allExist(dir string, names ...string) bool {
	for _, n := range names {
		if _, err := os.Stat(filepath.Join(dir, n)); errors.Is(err, fs.ErrNotExist) {
			return false
		}
	}
	return true
}

func splitHosts(s string) []string {
	var out []string
	for _, h := range strings.Split(s, ",") {
		if h = strings.TrimSpace(h); h != "" {
			out = append(out, h)
		}
	}
	return out
}
