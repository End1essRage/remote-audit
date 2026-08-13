// package sshclient — infra-слой: механика SSH/SFTP.
// Ничего не знает про домен (Node/Script), только "подключиться,
// проверить права, залить файл, выполнить команду".
package sshclient

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/end1essrage/remote-bash-svc/coordinator/internal/application"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

type Client struct {
	conn     *ssh.Client
	password string // нужен повторно для sudo -S в каждой новой сессии
}

type Dialer struct{}

// Dial подключается по паролю. Каждая SSH-команда в golang.org/x/crypto/ssh
// требует свою Session, поэтому храним *ssh.Client, а не одну сессию.
func (Dialer) Dial(addr, user, password string) (application.SSHClient, error) {
	cfg := &ssh.ClientConfig{
		User:            user,
		Auth:            []ssh.AuthMethod{ssh.Password(password)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // для тестового; в проде — known_hosts
		Timeout:         10 * time.Second,
	}
	conn, err := ssh.Dial("tcp", addr+":22", cfg)
	if err != nil {
		return nil, fmt.Errorf("ssh dial %s: %w", addr, err)
	}
	return &Client{conn: conn, password: password}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

// ---------- проверка прав ----------

// IsRoot проверяет euid текущей SSH-сессии.
func (c *Client) IsRoot() (bool, error) {
	out, err := c.Run("id -u")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) == "0", nil
}

// CanSudo проверяет, что sudo с паролем реально проходит без интерактивных
// сюрпризов (например NOPASSWD не настроен, но пароль подходит).
func (c *Client) CanSudo() (bool, error) {
	_, err := c.RunPrivileged("true")
	return err == nil, err
}

// EnsurePrivileged — единая точка входа: гарантирует, что дальше можно
// выполнять привилегированные операции, либо явно возвращает ошибку.
func (c *Client) EnsurePrivileged() error {
	root, err := c.IsRoot()
	if err != nil {
		return fmt.Errorf("check euid: %w", err)
	}
	if root {
		return nil
	}
	ok, err := c.CanSudo()
	if !ok {
		return fmt.Errorf("user has neither root nor working sudo access: %w", err)
	}
	return nil
}

// ---------- выполнение команд ----------

// Run выполняет команду от имени залогиненного юзера (без эскалации).
func (c *Client) Run(cmd string) (string, error) {
	session, err := c.conn.NewSession()
	if err != nil {
		return "", fmt.Errorf("new session: %w", err)
	}
	defer session.Close()

	var stdout, stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr

	if err := session.Run(cmd); err != nil {
		return stdout.String(), fmt.Errorf("run %q: %w, stderr: %s", cmd, err, stderr.String())
	}
	return stdout.String(), nil
}

// RunPrivileged выполняет команду с sudo, если юзер не root; если уже root —
// просто выполняет напрямую (root от sudo не выигрывает и не проигрывает).
func (c *Client) RunPrivileged(cmd string) (string, error) {
	root, err := c.IsRoot()
	if err != nil {
		return "", err
	}
	if root {
		return c.Run(cmd)
	}

	session, err := c.conn.NewSession()
	if err != nil {
		return "", fmt.Errorf("new session: %w", err)
	}
	defer session.Close()

	session.Stdin = strings.NewReader(c.password + "\n")
	var stdout, stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr

	full := fmt.Sprintf("sudo -S -p '' %s", cmd)
	if err := session.Run(full); err != nil {
		return stdout.String(), fmt.Errorf("sudo run %q: %w, stderr: %s", cmd, err, stderr.String())
	}
	return stdout.String(), nil
}

// ---------- файлы ----------

// UploadFile кладёт файл по SFTP и выставляет права. chmod для +x идёт
// отдельным шагом, потому что sftp.Chmod может не сработать для 0755
// в зависимости от umask/реализации sftp-сервера — надёжнее явный chmod.
func (c *Client) UploadFile(remotePath string, content []byte, perm os.FileMode) error {
	sftpClient, err := sftp.NewClient(c.conn)
	if err != nil {
		return fmt.Errorf("sftp client: %w", err)
	}
	defer sftpClient.Close()

	dst, err := sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("create remote file %s: %w", remotePath, err)
	}
	defer dst.Close()

	if _, err := dst.Write(content); err != nil {
		return fmt.Errorf("write remote file %s: %w", remotePath, err)
	}

	if err := sftpClient.Chmod(remotePath, perm); err != nil {
		return fmt.Errorf("chmod %s: %w", remotePath, err)
	}
	return nil
}

// EnsureDir создаёт директорию на хосте (mkdir -p), без привилегий —
// если целевой путь в домашней директории юзера, root не нужен.
func (c *Client) EnsureDir(path string) error {
	_, err := c.Run(fmt.Sprintf("mkdir -p %s", path))
	return err
}
