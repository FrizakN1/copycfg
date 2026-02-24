package main

import (
	"bufio"
	"fmt"
	g "github.com/gosnmp/gosnmp"
	"github.com/joho/godotenv"
	"log"
	"os"
	"strings"
	"time"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalln(err)
		return
	}

	// Файлы
	inputFile := "ips.txt"
	outputFile := "result.txt"

	// Читаем IP-адреса из файла
	ips, err := readIPs(inputFile)
	if err != nil {
		fmt.Println("Ошибка чтения IP:", err)
		return
	}

	results := make([]string, 0, len(ips))

	for _, ip := range ips {
		fmt.Printf("Обработка %s...\n", ip)
		status := processSwitch(ip)
		results = append(results, fmt.Sprintf("%s %s", ip, status))
	}

	// Записываем результаты
	err = writeResults(outputFile, results)
	if err != nil {
		fmt.Println("Ошибка записи результата:", err)
		return
	}

	fmt.Println("Готово! Результаты сохранены в", outputFile)
}

func processSwitch(ip string) string {
	g.Default.Target = ip
	g.Default.Community = "1connemwrdat"
	g.Default.Timeout = 3 * time.Second
	g.Default.Retries = 1
	err := g.Default.Connect()
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		return "-"
	}
	defer g.Default.Conn.Close()

	param := []g.SnmpPDU{
		{Name: "1.3.6.1.4.1.89.87.2.1.3.1", Value: 1, Type: g.Integer},
		{Name: "1.3.6.1.4.1.89.87.2.1.7.1", Value: 3, Type: g.Integer},
		{Name: "1.3.6.1.4.1.89.87.2.1.8.1", Value: 3, Type: g.Integer},
		{Name: "1.3.6.1.4.1.89.87.2.1.9.1", Value: os.Getenv("TFTP_IP"), Type: g.IPAddress},
		{Name: "1.3.6.1.4.1.89.87.2.1.11.1", Value: fmt.Sprintf("%s_%s.cfg", ip, time.Now().Format("2006-01-02")), Type: g.OctetString},
		{Name: "1.3.6.1.4.1.89.87.2.1.17.1", Value: 4, Type: g.Integer},
	}

	_, err = g.Default.Set(param)
	if err != nil {
		fmt.Println("Ошибка SNMP SET:", err)
		return "-"
	}

	return "+"
}

// чтение IP из текстового файла
func readIPs(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var ips []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			ips = append(ips, line)
		}
	}

	return ips, scanner.Err()
}

// запись результатов в файл
func writeResults(filename string, results []string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, line := range results {
		_, err := file.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}
	return nil
}
