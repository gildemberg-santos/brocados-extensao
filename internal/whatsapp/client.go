// Package whatsapp encapsula a conexão com o WhatsApp via whatsmeow.
package whatsapp

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"

	qrterminal "github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite" // driver puro-Go, não exige CGO/gcc
)

// ErrNotReady é retornado quando ainda não há conexão autenticada com o WhatsApp.
var ErrNotReady = errors.New("cliente WhatsApp não está conectado e autenticado")

// Config contém as opções do cliente WhatsApp.
type Config struct {
	DBPath   string
	LogLevel string
}

// Client é um wrapper do whatsmeow.Client com conexão, QR code e envio de texto.
type Client struct {
	client *whatsmeow.Client
	store  *sqlstore.Container
	log    *slog.Logger
}

// New abre (ou cria) a sessão SQLite e configura o cliente.
func New(ctx context.Context, cfg Config, log *slog.Logger) (*Client, error) {
	dsn := fmt.Sprintf("file:%s?_foreign_keys=on", cfg.DBPath)

	// modernc.org/sqlite registra o driver como "sqlite"; o dialeto do
	// whatsmeow é "sqlite3", por isso usamos NewWithDB em vez de New.
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("abrir banco de sessão: %w", err)
	}
	db.SetMaxOpenConns(1) // SQLite funciona melhor com uma conexão por processo.

	store := sqlstore.NewWithDB(db, "sqlite3", waLog.Stdout("Database", strings.ToUpper(cfg.LogLevel), false))
	if err := store.Upgrade(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("preparar banco de sessão: %w", err)
	}

	device, err := store.GetFirstDevice(ctx)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("carregar dispositivo: %w", err)
	}

	c := &Client{
		client: whatsmeow.NewClient(device, waLog.Stdout("Client", strings.ToUpper(cfg.LogLevel), false)),
		store:  store,
		log:    log,
	}
	c.client.AddEventHandler(c.handleEvent)
	return c, nil
}

// Connect inicia a conexão. Se ainda não houver sessão, um QR code é impresso
// no terminal para pareamento pelo celular.
func (c *Client) Connect(ctx context.Context) error {
	qrChan, err := c.client.GetQRChannel(ctx)
	if err != nil && !errors.Is(err, whatsmeow.ErrQRStoreContainsID) {
		return fmt.Errorf("iniciar canal de QR: %w", err)
	}
	if err == nil {
		go c.readQR(ctx, qrChan)
	}

	if err := c.client.Connect(); err != nil {
		return fmt.Errorf("conectar ao WhatsApp: %w", err)
	}
	return nil
}

func (c *Client) readQR(ctx context.Context, ch <-chan whatsmeow.QRChannelItem) {
	for {
		select {
		case <-ctx.Done():
			return
		case item, ok := <-ch:
			if !ok {
				return
			}
			switch item.Event {
			case "code":
				_, _ = fmt.Fprintln(os.Stdout, "\nEscaneie este QR code com o WhatsApp > Aparelhos conectados:")
				qrterminal.GenerateHalfBlock(item.Code, qrterminal.L, os.Stdout)
			case "success":
				c.log.Info("sessão pareada com sucesso")
			case "timeout":
				c.log.Warn("QR code expirou, gerando outro...")
			case "error":
				c.log.Error("falha no pareamento", "erro", item.Error)
			default:
				c.log.Debug("evento de pareamento", "evento", item.Event)
			}
		}
	}
}

func (c *Client) handleEvent(evt any) {
	switch v := evt.(type) {
	case *events.Connected:
		id := ""
		if c.client.Store.ID != nil {
			id = c.client.Store.ID.String()
		}
		c.log.Info("WhatsApp conectado", "id", id)
	case *events.Disconnected:
		c.log.Warn("WhatsApp desconectado; tentando reconectar")
	case *events.LoggedOut:
		c.log.Error("sessão despareada pelo celular; reinicie o programa e escanee o QR novamente")
	case *events.ConnectFailure:
		c.log.Error("falha ao conectar", "motivo", v.Reason.String())
	}
}

// Status informa se há conexão e sessão autenticada.
func (c *Client) Status() (connected, loggedIn bool) {
	return c.client.IsConnected(), c.client.IsLoggedIn()
}

// Send envia uma mensagem de texto para um número em formato internacional.
func (c *Client) Send(ctx context.Context, number, text string) (whatsmeow.SendResponse, error) {
	if !c.client.IsConnected() || !c.client.IsLoggedIn() {
		return whatsmeow.SendResponse{}, ErrNotReady
	}

	jid := types.NewJID(number, types.DefaultUserServer)
	return c.client.SendMessage(ctx, jid, &waE2E.Message{
		Conversation: proto.String(text),
	})
}

// Close encerra a conexão e libera o banco de sessão.
func (c *Client) Close() error {
	c.client.Disconnect()
	return c.store.Close()
}
