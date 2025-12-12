package main

import (
	"fmt"
	"log"

	"github.com/akosej/voice-agent/internal/commands"
)

// Ejemplo de cómo agregar comandos personalizados
func main() {
	cp := commands.NewCommandProcessor()

	// Agregar comandos personalizados
	cp.RegisterCommand(commands.Command{
		Keywords:    []string{"hola", "buenos días"},
		Description: "Saludo",
		Action: func() error {
			fmt.Println("¡Hola! ¿En qué puedo ayudarte?")
			return nil
		},
	})

	cp.RegisterCommand(commands.Command{
		Keywords:    []string{"reproducir música", "música"},
		Description: "Reproduce música",
		Action: func() error {
			fmt.Println("🎵 Reproduciendo música...")
			// Aquí puedes integrar con Spotify, VLC, etc.
			return nil
		},
	})

	cp.RegisterCommand(commands.Command{
		Keywords:    []string{"apagar", "shutdown"},
		Description: "Apaga el sistema",
		Action: func() error {
			fmt.Println("⚠️ Este comando requiere permisos de administrador")
			// Descomenta para habilitar:
			// cmd := exec.Command("shutdown", "/s", "/t", "0")
			// return cmd.Run()
			return nil
		},
	})

	log.Println("Comandos personalizados agregados")
	cp.ListCommands()
}
