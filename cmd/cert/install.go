package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func runInstall(args []string) error {
	f := flag.NewFlagSet("install", flag.ExitOnError)
	dir := f.String("dir", "certs", "каталог с сертификатами")
	name := f.String("name", clientName, "имя клиентского сертификата (client, client-alice, …)")
	_ = f.Parse(args)

	abs := func(file string) (string, error) { return filepath.Abs(filepath.Join(*dir, file)) }
	caPath, err := abs(serverCAName + ".crt")
	if err != nil {
		return err
	}
	certPath, err := abs(*name + ".crt")
	if err != nil {
		return err
	}
	keyPath, err := abs(*name + ".key")
	if err != nil {
		return err
	}
	for _, p := range []string{caPath, certPath, keyPath} {
		if _, err := os.Stat(p); err != nil {
			return fmt.Errorf("%s не найден; если сертификаты выпущены в docker, скопируйте их: docker compose cp nginx:/etc/nginx/certs ./%s", p, *dir)
		}
	}

	if runtime.GOOS != "darwin" {
		printManual(caPath, certPath, keyPath)
		return nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	login := filepath.Join(home, "Library/Keychains/login.keychain-db")
	steps := [][]string{
		{"sudo", "security", "add-trusted-cert", "-d", "-r", "trustRoot", "-k", "/Library/Keychains/System.keychain", caPath},
		{"security", "import", certPath, "-k", login},
		{"security", "import", keyPath, "-k", login},
	}
	for _, s := range steps {
		fmt.Println("$", strings.Join(s, " "))
		cmd := exec.Command(s[0], s[1:]...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", strings.Join(s[:3], " "), err)
		}
	}
	fmt.Println(`
готово: перезапустите браузер. Chrome и Safari берут сертификаты из Связки ключей;
при первом заходе выберите клиентский сертификат и разрешите доступ к ключу («Всегда разрешать»).`)
	printFirefox(caPath, certPath, keyPath)
	return nil
}

func printManual(caPath, certPath, keyPath string) {
	fmt.Printf(`автоматическая установка сделана только для macOS. Вручную:
  доверие к CA (Debian/Ubuntu): sudo cp %s /usr/local/share/ca-certificates/tainik-server-ca.crt && sudo update-ca-certificates
  Chrome на Linux берёт сертификаты из NSS:
    certutil -d sql:$HOME/.pki/nssdb -A -t "C,," -n "Tainik Server CA" -i %s
`, caPath, caPath)
	printFirefox(caPath, certPath, keyPath)
	fmt.Printf("    pk12util -d sql:$HOME/.pki/nssdb -i client.p12   # клиентский сертификат для Chrome на Linux\n")
}

func printFirefox(caPath, certPath, keyPath string) {
	fmt.Printf(`  Firefox (и Chrome на Linux) импортирует клиентский сертификат только в .p12:
    openssl pkcs12 -export -in %s -inkey %s -out client.p12 -name tainik-client
  затем Настройки → Приватность и защита → Сертификаты → Просмотр сертификатов
    → Центры сертификации → Импортировать %s (доверять для сайтов)
    → Ваши сертификаты → Импортировать client.p12
`, certPath, keyPath, caPath)
}
