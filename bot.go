package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
)

func mustCopy(dst io.Writer, src io.Reader) {
	if _, err := io.Copy(dst, src); err != nil {
		log.Fatal(err)
	}
}

func transform(original string) string {
	trimmed := strings.TrimSpace(original)
	return "[BOT] " + trimmed
}

func reverse(s string) string {
	stringArray := []rune(s)
	for i, j := 0, len(stringArray)-1; i < j; i, j = i+1, j-1 {
		stringArray[i], stringArray[j] = stringArray[j], stringArray[i]
	}
	return string(stringArray)
}

func main() {
	conn, err := net.Dial("tcp", "localhost:3000")
	fmt.Fprint(conn, "BOT")
	fmt.Println("Connected!")
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		message := scanner.Text()

		isBotMessage := strings.Contains(message, "[BOT]")
		isBotMessage2 := strings.Contains(message, "vc é ")
		if isBotMessage || isBotMessage2 {
			continue
		}

		parts := strings.Split(message, ":")
		messageGot := parts[len(parts)-1]

		fmt.Println("recebi:", messageGot)
		fmt.Println("resposta:", reverse(messageGot))

		// Caso necessario enviar a mensagem do bot ao servidor, descomente a linha abaixo
		// botMessage := transform(reverse(messageGot))
		// fmt.Println("enviando:", botMessage)
		// fmt.Fprintln(conn, botMessage)
	}

	done := make(chan struct{})
	go func() {
		io.Copy(os.Stdout, conn)
		log.Println("done")
		done <- struct{}{} // sinaliza para a gorrotina principal
	}()
	mustCopy(conn, os.Stdin)
	conn.Close()
	<-done // espera a gorrotina terminar
}
