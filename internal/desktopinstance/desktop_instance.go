package desktopinstance

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"deskitty/internal/jsonfile"
)

type desktopEndpoint struct {
	Address string
	Token   string
}

// Hold 返回 nil 清理函数时，请求已经交给运行中的进程。
func Hold(dir, directory string, show func(string)) (func(), error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	lock, err := os.OpenFile(filepath.Join(dir, "desktop.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	endpointPath := filepath.Join(dir, "desktop-endpoint.json")
	deadline := time.Now().Add(4 * time.Second)
	for {
		owned, err := tryLockDesktop(lock)
		if err != nil {
			lock.Close()
			return nil, err
		}
		if owned {
			break
		}
		if signalDesktop(endpointPath, directory) {
			lock.Close()
			return nil, nil
		}
		if time.Now().After(deadline) {
			lock.Close()
			return nil, errors.New("running Deskitty instance did not respond")
		}
		time.Sleep(80 * time.Millisecond)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		lock.Close()
		return nil, err
	}
	var secret [32]byte
	rand.Read(secret[:])
	endpoint := desktopEndpoint{listener.Addr().String(), hex.EncodeToString(secret[:])}
	if err := jsonfile.Write(endpointPath, endpoint); err != nil {
		listener.Close()
		lock.Close()
		return nil, err
	}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			_ = conn.SetDeadline(time.Now().Add(time.Second))
			token := make([]byte, len(endpoint.Token))
			var directory string
			if _, err := io.ReadFull(conn, token); err == nil && subtle.ConstantTimeCompare(token, []byte(endpoint.Token)) == 1 &&
				json.NewDecoder(io.LimitReader(conn, 256<<10)).Decode(&directory) == nil {
				show(directory)
				_, _ = conn.Write([]byte{1})
			}
			_ = conn.Close()
		}
	}()
	return func() {
		listener.Close()
		_ = os.Remove(endpointPath)
		lock.Close()
	}, nil
}

func signalDesktop(path, directory string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var endpoint desktopEndpoint
	if json.Unmarshal(data, &endpoint) != nil || len(endpoint.Token) != 64 {
		return false
	}
	host, _, err := net.SplitHostPort(endpoint.Address)
	if err != nil || host != "127.0.0.1" {
		return false
	}
	conn, err := net.DialTimeout("tcp4", endpoint.Address, 200*time.Millisecond)
	if err != nil {
		return false
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(300 * time.Millisecond))
	if _, err := io.WriteString(conn, endpoint.Token); err != nil {
		return false
	}
	if err := json.NewEncoder(conn).Encode(directory); err != nil {
		return false
	}
	var reply [1]byte
	_, err = io.ReadFull(conn, reply[:])
	return err == nil && reply[0] == 1
}
