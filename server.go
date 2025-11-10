package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

type client chan<- string

type user struct {
	host          string
	nickname      string
	privatechanel chan string
}

var user_list []user

type Commands struct {
	CHANGE_NICKNAME string
	MESSAGE         string
	EXIT            string
}

var commands = Commands{
	CHANGE_NICKNAME: "/changenick",
	MESSAGE:         "/msg",
	EXIT:            "/exit",
}

var (
	entering        = make(chan client)
	leaving         = make(chan client)
	messages        = make(chan string)
	public_messages = make(chan string)
)

func broadcaster() {
	fmt.Println("Making channel ")
	clients := make(map[client]bool)
	for {
		select {
		case msg := <-messages:
			for cli := range clients {
				cli <- msg
			}
		case msg := <-public_messages:
			for cli := range clients {
				cli <- msg
			}
		case cli := <-entering:
			clients[cli] = true
		case cli := <-leaving:
			delete(clients, cli)
			close(cli)
		}
	}
}

func getPrivateChannelByNickname(nickname string) chan string {
	for _, user := range user_list {
		if user.nickname == nickname {
			return user.privatechanel
		}
	}
	return nil
}

func getNickName(host string) string {
	for _, user := range user_list {
		if user.host == host {
			return user.nickname
		}
	}
	return ""
}

func setNickName(host string, newNickName string) {
	for i, user := range user_list {
		if user.host == host {
			user_list[i].nickname = newNickName

		}
	}
}

func handleCommand(command string, conn net.Conn) {
	args := strings.Split(command, " ")
	host := conn.RemoteAddr().String()
	switch args[0] {
	case commands.EXIT:
		{
			fmt.Println("Recieved EXIT COMMAND")

			conn.Close()
		}
	case commands.CHANGE_NICKNAME:
		{
			fmt.Println("Recieved CHANGE_NICKNAME COMMAND")

			if len(args) != 2 {
				fmt.Println("WRONG PARAMETERS COUNT! Usage /changenick [@newnick (MUST NOT HAVE ANY SPACES)]")
			}

			newNickName := args[1]
			setNickName(host, newNickName)
			public_messages <- host + " agora é " + newNickName
		}
	case commands.MESSAGE:
		fmt.Println("Recieved MESSAGE COMMAND")

		if len(args) < 2 {
			fmt.Println("WRONG PARAMETERS COUNT! Usage /msg [@nick] [@message]")
		}

		nicknameToMessageTo := args[1]
		myNickName := getNickName(host)
		messageToSend := strings.Join(args[2:], " ")

		his_ch := getPrivateChannelByNickname(nicknameToMessageTo)
		my_ch := getPrivateChannelByNickname(myNickName)

		if his_ch == nil {
			fmt.Println("USER: " + nicknameToMessageTo + " NOT FOUND!")
			my_ch <- "USER: " + nicknameToMessageTo + " NOT FOUND!"

		} else {
			his_ch <- myNickName + " disse em privado :" + messageToSend
			my_ch <- "voce disse em privado para " + nicknameToMessageTo + ": " + messageToSend

		}

	default:
		fmt.Println("Unknown command!")
	}
}

func clientWriter(conn net.Conn, ch <-chan string) {
	for msg := range ch {
		fmt.Fprintln(conn, msg)
	}
}

func handleConn(conn net.Conn, isBot bool) {
	ch := make(chan string)
	fmt.Println("HANDLE CH:", ch, isBot)
	go clientWriter(conn, ch)

	host := conn.RemoteAddr().String()

	s := user{host: host, nickname: host, privatechanel: ch}
	user_list = append(user_list, s)

	ch <- "vc é " + host
	if isBot {
		messages <- "BOT " + host + " acabou de entrar!"
	} else {
		messages <- "Usuário " + host + " acabou de entrar!"
		entering <- ch
	}

	input := bufio.NewScanner(conn)
	for input.Scan() {

		// If the input is a command does not send the data in broadcast
		if input.Text()[0] == '/' {
			handleCommand(input.Text(), conn)
		} else {
			public_messages <- getNickName(host) + " disse " + input.Text()
		}
	}

	leaving <- ch
	messages <- host + " se foi "
	conn.Close()
}

func main() {
	fmt.Println("Iniciando servidor...")
	listener, err := net.Listen("tcp", "localhost:3000")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Iniciando broadcast")
	go broadcaster()
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		fmt.Println("Handle connection...")
		buf := make([]byte, 4)
		n, _ := conn.Read(buf)
		ident := strings.TrimSpace(string(buf[:n]))

		if ident == "BOT" {
			log.Println("Novo BOT conectado:", conn.RemoteAddr())
			go handleConn(conn, true)
		} else {
			log.Println("Novo CLIENTE conectado:", conn.RemoteAddr())
			go handleConn(conn, false)
		}
	}
}
