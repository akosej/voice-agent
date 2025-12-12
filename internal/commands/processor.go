package commands

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Command representa un comando de voz y su acción
type Command struct {
	Keywords    []string // palabras clave que activan el comando
	Action      func() error
	Description string
}

// CommandProcessor procesa comandos de voz
type CommandProcessor struct {
	commands map[string]Command
}

// NewCommandProcessor crea un nuevo procesador de comandos
func NewCommandProcessor() *CommandProcessor {
	cp := &CommandProcessor{
		commands: make(map[string]Command),
	}

	// Registrar comandos predeterminados
	cp.registerDefaultCommands()

	return cp
}

// registerDefaultCommands registra comandos básicos en español
func (cp *CommandProcessor) registerDefaultCommands() {
	// Comando: Abrir navegador
	cp.RegisterCommand(Command{
		Keywords:    []string{"abrir navegador", "abre navegador", "navegador"},
		Description: "Abre el navegador web predeterminado",
		Action: func() error {
			return openBrowser("https://www.google.com")
		},
	})

	// Comando: Abrir calculadora
	cp.RegisterCommand(Command{
		Keywords:    []string{"abrir calculadora", "abre calculadora", "calculadora"},
		Description: "Abre la calculadora del sistema",
		Action: func() error {
			return openCalculator()
		},
	})

	// Comando: Abrir bloc de notas
	cp.RegisterCommand(Command{
		Keywords:    []string{"abrir bloc de notas", "abre notepad", "bloc de notas"},
		Description: "Abre el bloc de notas",
		Action: func() error {
			return openNotepad()
		},
	})

	// Comando: Hora actual
	cp.RegisterCommand(Command{
		Keywords:    []string{"qué hora es", "hora actual", "dime la hora"},
		Description: "Muestra la hora actual",
		Action: func() error {
			fmt.Printf("🕐 Comando ejecutado: mostrar hora\n")
			return nil
		},
	})

	// Comando: Salir
	cp.RegisterCommand(Command{
		Keywords:    []string{"salir", "cerrar", "terminar", "adiós"},
		Description: "Cierra el agente de voz",
		Action: func() error {
			fmt.Println("👋 Cerrando agente...")
			os.Exit(0)
			return nil
		},
	})

	log.Printf("✅ Registrados %d comandos de voz\n", len(cp.commands))
}

// RegisterCommand registra un nuevo comando
func (cp *CommandProcessor) RegisterCommand(cmd Command) {
	for _, keyword := range cmd.Keywords {
		cp.commands[strings.ToLower(keyword)] = cmd
	}
}

// ProcessText procesa el texto reconocido y ejecuta comandos
func (cp *CommandProcessor) ProcessText(text string) {
	text = strings.ToLower(strings.TrimSpace(text))

	if text == "" {
		return
	}

	log.Printf("🔍 Buscando comando para: \"%s\"", text)

	// Buscar coincidencia exacta primero
	if cmd, found := cp.commands[text]; found {
		log.Printf("✨ Ejecutando comando: %s", cmd.Description)
		if err := cmd.Action(); err != nil {
			log.Printf("❌ Error ejecutando comando: %v", err)
		}
		return
	}

	// Buscar coincidencia parcial
	for keyword, cmd := range cp.commands {
		if strings.Contains(text, keyword) {
			log.Printf("✨ Ejecutando comando: %s", cmd.Description)
			if err := cmd.Action(); err != nil {
				log.Printf("❌ Error ejecutando comando: %v", err)
			}
			return
		}
	}

	log.Printf("⚠️  No se encontró comando para: \"%s\"", text)
}

// ListCommands imprime todos los comandos disponibles
func (cp *CommandProcessor) ListCommands() {
	fmt.Println("\n📋 Comandos disponibles:")
	seen := make(map[string]bool)

	for _, cmd := range cp.commands {
		if !seen[cmd.Description] {
			fmt.Printf("  • %s: %s\n", cmd.Keywords[0], cmd.Description)
			seen[cmd.Description] = true
		}
	}
	fmt.Println()
}

// Helper functions para ejecutar programas

func openBrowser(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default: // linux
		cmd = exec.Command("xdg-open", url)
	}

	return cmd.Start()
}

func openCalculator() error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("calc.exe")
	case "darwin":
		cmd = exec.Command("open", "-a", "Calculator")
	default: // linux
		cmd = exec.Command("gnome-calculator")
	}

	return cmd.Start()
}

func openNotepad() error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("notepad.exe")
	case "darwin":
		cmd = exec.Command("open", "-a", "TextEdit")
	default: // linux
		cmd = exec.Command("gedit")
	}

	return cmd.Start()
}
