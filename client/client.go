package client

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

type Client struct {
	conn      net.Conn
	Responses chan string
	mu        sync.Mutex
}

func (c *Client) Connect() error {
	var err error
	c.conn, err = net.Dial("tcp", "127.0.0.1:6600")
	if err != nil {
		return err
	}

	return nil
}

func (c *Client) Close() {
	c.conn.Close()
}

func (c *Client) Send(command string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err := fmt.Fprint(c.conn, fmt.Sprintln(command))
	if err != nil {
		return "", err
	}

	res := c.ReadResponses()
	fmt.Println(res)
	return res, nil
}

func (c *Client) Pause() {
	c.Send("pause")
}

func (c *Client) ReadResponses() string {
	c.Responses = make(chan string)
	r := bufio.NewReader(c.conn)

	newStr := strings.Builder{}

	for {
		line, err := r.ReadString('\n')
		if err != nil {
			fmt.Println("Error is", err)
			return ""
		}

		if strings.HasPrefix(line, "OK") {
			break
		}

		newStr.WriteString(line)
	}

	return newStr.String()
}

func (c *Client) GetPlaylist() {
	s, err := c.Send("playlistinfo")
	if err != nil {
		return
	}

	fmt.Println(s)
}

func (c *Client) GetStatus() (map[string]string, error) {
	res, err := c.Send("status")
	if err != nil {
		return nil, err
	}

	response := make(map[string]string)

	for _, line := range strings.Split(res, "\n") {
		splittedString := strings.Split(line, ": ")
		if len(splittedString) < 2 {
			continue
		}

		response[splittedString[0]] = splittedString[1]
	}

	return response, nil
}

func (c *Client) ToggleState(state string) error {
	status, err := c.GetStatus()
	if err != nil {
		return err
	}

	if status[state] == "0" {
		c.Send(state + " 1")
	} else {
		c.Send(state + " 0")
	}

	return nil
}

func (c *Client) ToggleSingle() error {
	return c.ToggleState("single")
}

func (c *Client) ToggleRepeat() error {
	return c.ToggleState("repeat")
}

func (c *Client) ToggleRandom() error {
	return c.ToggleState("random")
}
