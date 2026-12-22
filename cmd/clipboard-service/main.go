package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"clipboard-manager-for-linux/internal/history"
	"github.com/godbus/dbus/v5"
)

const busName = "org.clipboardmanager.Service"
const interfaceName = "org.clipboardmanager.Service"
const objectPath = dbus.ObjectPath("/org/clipboardmanager/Service")

type service struct{ store *history.Store }

func (s *service) AddText(text string) *dbus.Error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return dbusError(s.store.Add(ctx, text))
}
func (s *service) Clear() *dbus.Error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return dbusError(s.store.Clear(ctx))
}
func (s *service) Ping() (string, *dbus.Error) { return "ready", nil }
func dbusError(err error) *dbus.Error {
	if err == nil {
		return nil
	}
	if errors.Is(err, history.ErrInvalidText) {
		return dbus.NewError("org.clipboardmanager.Error.InvalidText", []interface{}{err.Error()})
	}
	return dbus.NewError("org.clipboardmanager.Error.Storage", []interface{}{err.Error()})
}
func main() {
	syscall.Umask(0077)
	path, err := history.DefaultPath()
	if err != nil {
		log.Fatal(err)
	}
	store, err := history.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	// Register methods before owning the well-known name. D-Bus activation
	// delivers the first call as soon as the name appears.
	if err := conn.Export(&service{store}, objectPath, interfaceName); err != nil {
		log.Fatal(err)
	}
	reply, err := conn.RequestName(busName, dbus.NameFlagDoNotQueue)
	if err != nil {
		log.Fatal(err)
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		log.Fatal("service already running")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
}
